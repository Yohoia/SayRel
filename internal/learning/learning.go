package learning

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

// Suggestion mirrors WordSuggestion.
type Suggestion struct {
	ID        string
	RequestID string
	Word      string
	CreatedAt int64
}

// AcceptResult mirrors the return value of acceptWordSuggestion.
type AcceptResult struct {
	Entry   history.DictionaryEntry
	CanUndo bool
}

// KeyEvent is the subset of keyboard events the tracker consumes.
type KeyEvent struct {
	Key     string
	Pressed bool
}

// DictionaryStore is the dictionary subset the manager depends on.
type DictionaryStore interface {
	ListDictionary(ctx context.Context) ([]history.DictionaryEntry, error)
	AddDictionary(ctx context.Context, word, source string, language *string) (history.DictionaryEntry, error)
	RemoveDictionary(ctx context.Context, id string) error
}

// HistoryStore is the history subset the manager uses to persist the final
// edited text into a recording's modeMeta.
type HistoryStore interface {
	Get(ctx context.Context, id string) (*history.Record, error)
	Upsert(ctx context.Context, in history.UpsertInput) error
}

// Options injects app dependencies and live settings into a Manager.
type Options struct {
	Enabled        func() bool
	HistoryEnabled func() bool
	ReadInput      func(timeoutMs int32) *insertion.InputSnapshot
	KeySource      func(func(KeyEvent)) func()
	Dictionary     DictionaryStore
	History        HistoryStore
	OnChanged      func()
	Now            func() time.Time
	InitialDelay   time.Duration
	PollInterval   time.Duration
}

type undoEntry struct {
	word      string
	expiresAt time.Time
}

// Manager owns the in-memory word suggestions and the short-lived input
// tracker for one dictation at a time.
type Manager struct {
	enabled        func() bool
	historyEnabled func() bool
	readInput      func(timeoutMs int32) *insertion.InputSnapshot
	keySource      func(func(KeyEvent)) func()
	dictionary     DictionaryStore
	history        HistoryStore
	onChanged      func()
	now            func() time.Time
	initialDelay   time.Duration
	pollInterval   time.Duration

	mu              sync.Mutex
	suggestions     map[string]Suggestion
	suggestionOrder []string
	undoable        map[string]undoEntry
	processed       map[string]struct{}
	processedOrder  []string
	dismissed       map[string]map[string]struct{}

	stopMu sync.Mutex
	stopFn func()
}

// NewManager builds a Manager. Zero-valued Options produce a disabled manager
// that never tracks and always reports empty suggestions.
func NewManager(opts Options) *Manager {
	m := &Manager{
		enabled:        opts.Enabled,
		historyEnabled: opts.HistoryEnabled,
		readInput:      opts.ReadInput,
		keySource:      opts.KeySource,
		dictionary:     opts.Dictionary,
		history:        opts.History,
		onChanged:      opts.OnChanged,
		now:            opts.Now,
		initialDelay:   opts.InitialDelay,
		pollInterval:   opts.PollInterval,
		suggestions:    map[string]Suggestion{},
		undoable:       map[string]undoEntry{},
		processed:      map[string]struct{}{},
		dismissed:      map[string]map[string]struct{}{},
	}
	if m.now == nil {
		m.now = time.Now
	}
	if m.initialDelay <= 0 {
		m.initialDelay = 250 * time.Millisecond
	}
	if m.pollInterval <= 0 {
		m.pollInterval = time.Second
	}
	if m.enabled == nil {
		m.enabled = func() bool { return false }
	}
	if m.historyEnabled == nil {
		m.historyEnabled = func() bool { return false }
	}
	return m
}

// CaptureSnapshot reads and validates the current input snapshot, mirroring
// captureLearningSnapshot.
func (m *Manager) CaptureSnapshot() *insertion.InputSnapshot {
	if !m.enabled() || m.readInput == nil {
		return nil
	}
	snapshot := m.readInput(100)
	if snapshot == nil || snapshot.HasMarkedText || snapshot.SecureInput {
		return nil
	}
	return snapshot
}

// TrackInput mirrors the trackInsertedDictation argument.
type TrackInput struct {
	RequestID string
	HistoryID *string
	Before    insertion.InputSnapshot
	Inserted  string
}

type trackState struct {
	initialInsertionSeen bool
	previousEdit         string
	publishedEdit        string
	stableSince          time.Time
	lastActivityAt       time.Time
	lastObserved         *insertion.InputSnapshot
}

// TrackInsertedDictation observes the field until 15 seconds of inactivity.
// Editing renews the window, as Typeless's onPressKeyboardKeys resets its
// maxTrackTime timer. Candidates and composition safeguards are local policy.
func (m *Manager) TrackInsertedDictation(input TrackInput) {
	m.stopTracking()
	if !m.enabled() || m.isProcessed(input.RequestID) || textutil.UTF16Len(input.Inserted) > 1000 {
		return
	}
	if m.keySource == nil || m.readInput == nil {
		return
	}

	insertedTrim := strings.TrimSpace(input.Inserted)
	ctx, cancel := context.WithCancel(context.Background())
	m.setStop(cancel)

	st := &trackState{lastActivityAt: m.now()}
	keyCh := make(chan KeyEvent, 1)
	unsub := m.keySource(func(e KeyEvent) {
		if e.Pressed {
			select {
			case keyCh <- e:
			default:
			}
		}
	})

	publish := func(edited string) {
		if ctx.Err() != nil || !m.enabled() {
			return
		}
		m.markProcessed(input.RequestID)
		m.complete(ctx, input, edited)
		st.publishedEdit = edited
	}

	withdraw := func() {
		st.previousEdit, st.publishedEdit = "", ""
		m.withdrawSuggestions(ctx, input.RequestID)
	}

	check := func(send, typing bool) bool {
		if ctx.Err() != nil || !m.enabled() {
			cancel()
			return true
		}
		snapshot := m.readInput(100)
		if ctx.Err() != nil {
			cancel()
			return true
		}
		if snapshot == nil {
			// A transient AX read failure (including composition in an editor
			// that hides marked text) must not finish or learn an old snapshot.
			st.previousEdit = ""
			if m.now().Sub(st.lastActivityAt) > 15*time.Second {
				cancel()
				return true
			}
			return false
		}
		if snapshot.TargetID != input.Before.TargetID || snapshot.SecureInput {
			cancel()
			return true
		}
		previous := st.lastObserved
		if typing || previous == nil || snapshot.Value != previous.Value ||
			snapshot.HasMarkedText != previous.HasMarkedText ||
			snapshot.CaretLocation != previous.CaretLocation || snapshot.SelectionLength != previous.SelectionLength {
			st.lastActivityAt = m.now()
			copy := *snapshot
			st.lastObserved = &copy
		}
		if m.now().Sub(st.lastActivityAt) > 15*time.Second {
			cancel()
			return true
		}
		if snapshot.HasMarkedText {
			withdraw()
			return false
		}
		if typing {
			withdraw()
		}
		region := DictatedRegion(input.Before, *snapshot)
		if region == nil {
			withdraw()
			return false
		}
		if !st.initialInsertionSeen {
			st.initialInsertionSeen = *region == insertedTrim
			return false
		}
		if *region == insertedTrim {
			withdraw()
			return false
		}
		if st.previousEdit != *region {
			withdraw()
			st.previousEdit = *region
			st.stableSince = m.now()
		}
		if (send || m.now().Sub(st.stableSince) >= 1500*time.Millisecond) && st.publishedEdit != *region {
			// Suggestions remain revisable during the observation window.
			// A typing pause is not evidence that the user finished a word.
			publish(*region)
		}
		return false
	}

	run := func() {
		defer unsub()
		ticker := time.NewTicker(m.pollInterval)
		defer ticker.Stop()
		initial := time.NewTimer(m.initialDelay)
		defer initial.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-initial.C:
				if check(false, false) {
					return
				}
			case <-ticker.C:
				if check(false, false) {
					return
				}
			case key := <-keyCh:
				if check(key.Key == "Enter" || key.Key == "Return", true) {
					return
				}
			}
		}
	}
	go run()
}

// withdrawSuggestions only removes unconfirmed suggestions from this
// dictation. Confirmed dictionary entries and other sessions are preserved.
func (m *Manager) withdrawSuggestions(ctx context.Context, requestID string) {
	m.mu.Lock()
	changed := false
	if ctx.Err() == nil {
		for id, suggestion := range m.suggestions {
			if suggestion.RequestID == requestID {
				delete(m.suggestions, id)
				m.removeOrderLocked(id)
				changed = true
			}
		}
	}
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

func (m *Manager) complete(ctx context.Context, input TrackInput, edited string) {
	existing := map[string]struct{}{}
	if m.dictionary != nil {
		if entries, err := m.dictionary.ListDictionary(ctx); err == nil {
			for _, e := range entries {
				existing[strings.ToLower(e.Word)] = struct{}{}
			}
		}
	}

	m.mu.Lock()
	if ctx.Err() != nil || !m.enabled() {
		m.mu.Unlock()
		return
	}
	for _, s := range m.suggestions {
		existing[strings.ToLower(s.Word)] = struct{}{}
	}
	for word := range m.dismissed[input.RequestID] {
		existing[word] = struct{}{}
	}
	for _, word := range CorrectedWords(input.Inserted, edited) {
		lower := strings.ToLower(word)
		if _, ok := existing[lower]; ok {
			continue
		}
		id := newID()
		m.suggestions[id] = Suggestion{ID: id, RequestID: input.RequestID, Word: word, CreatedAt: m.now().UnixMilli()}
		m.suggestionOrder = append(m.suggestionOrder, id)
		existing[lower] = struct{}{}
	}
	m.mu.Unlock()

	if ctx.Err() == nil && input.HistoryID != nil && m.historyEnabled() && m.history != nil {
		if row, err := m.history.Get(ctx, *input.HistoryID); err == nil && row != nil && len(row.ModeMeta) > 0 {
			var meta map[string]any
			if json.Unmarshal(row.ModeMeta, &meta) == nil {
				meta["finalEditedText"] = edited
				if raw, err := json.Marshal(meta); err == nil {
					in := history.UpsertInput{ID: *input.HistoryID, ModeMeta: raw}
					if writer, ok := m.history.(interface {
						UpdateExisting(context.Context, history.UpsertInput) error
					}); ok {
						_ = writer.UpdateExisting(ctx, in)
					} else {
						_ = m.history.Upsert(ctx, in)
					}
				}
			}
		}
	}

	m.ListSuggestions()
	m.notify()
}

// ListSuggestions returns current suggestions after expiring stale ones,
// mirroring listWordSuggestions.
func (m *Manager) ListSuggestions() []Suggestion {
	if !m.enabled() {
		m.Clear()
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.expireLocked()
	out := make([]Suggestion, 0, len(m.suggestions))
	for _, id := range m.suggestionOrder {
		if s, ok := m.suggestions[id]; ok {
			out = append(out, s)
		}
	}
	return out
}

// AcceptSuggestion adds a suggestion to the dictionary (source "auto") or
// returns the already-present entry.
func (m *Manager) AcceptSuggestion(id string) (AcceptResult, error) {
	var sugg *Suggestion
	suggestions := m.ListSuggestions()
	for i := range suggestions {
		if suggestions[i].ID == id {
			s := suggestions[i]
			sugg = &s
			break
		}
	}
	if sugg == nil {
		return AcceptResult{}, errors.New("This word suggestion has expired")
	}

	ctx := context.Background()
	var entry history.DictionaryEntry
	found := false
	if m.dictionary != nil {
		entries, err := m.dictionary.ListDictionary(ctx)
		if err != nil {
			return AcceptResult{}, err
		}
		for i := range entries {
			if strings.ToLower(entries[i].Word) == strings.ToLower(sugg.Word) {
				entry = entries[i]
				found = true
				break
			}
		}
	}
	canUndo := false
	if !found {
		if m.dictionary == nil {
			return AcceptResult{}, errors.New("dictionary is unavailable")
		}
		e, err := m.dictionary.AddDictionary(ctx, sugg.Word, "auto", nil)
		if err != nil {
			return AcceptResult{}, err
		}
		entry = e
		canUndo = true
	}

	m.mu.Lock()
	delete(m.suggestions, id)
	m.removeOrderLocked(id)
	if canUndo {
		m.undoable[entry.ID] = undoEntry{word: entry.Word, expiresAt: m.now().Add(5 * time.Second)}
	}
	m.mu.Unlock()
	m.notify()
	return AcceptResult{Entry: entry, CanUndo: canUndo}, nil
}

// DismissSuggestion removes a suggestion without adding it.
func (m *Manager) DismissSuggestion(id string) {
	m.mu.Lock()
	if suggestion, ok := m.suggestions[id]; ok {
		if m.dismissed[suggestion.RequestID] == nil {
			m.dismissed[suggestion.RequestID] = map[string]struct{}{}
		}
		m.dismissed[suggestion.RequestID][strings.ToLower(suggestion.Word)] = struct{}{}
	}
	delete(m.suggestions, id)
	m.removeOrderLocked(id)
	m.mu.Unlock()
	m.notify()
}

// UndoLearnedWord removes an auto-learned dictionary entry while its undo
// window is still open.
func (m *Manager) UndoLearnedWord(id string) error {
	m.mu.Lock()
	pending, ok := m.undoable[id]
	delete(m.undoable, id)
	m.mu.Unlock()
	if !ok || pending.expiresAt.Before(m.now()) {
		return errors.New("The undo window has expired")
	}
	if m.dictionary != nil {
		entries, err := m.dictionary.ListDictionary(context.Background())
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.ID == id && e.Source == "auto" && e.Word == pending.word {
				if err := m.dictionary.RemoveDictionary(context.Background(), id); err != nil {
					return err
				}
				break
			}
		}
	}
	m.notify()
	return nil
}

// StopTracking stops any active input tracker.
func (m *Manager) StopTracking() { m.stopTracking() }

// Clear stops tracking and drops all suggestions and undo entries.
func (m *Manager) Clear() {
	m.stopTracking()
	m.mu.Lock()
	m.suggestions = map[string]Suggestion{}
	m.suggestionOrder = nil
	m.undoable = map[string]undoEntry{}
	m.dismissed = map[string]map[string]struct{}{}
	m.mu.Unlock()
}

func (m *Manager) expireLocked() {
	now := m.now()
	for id, u := range m.undoable {
		if u.expiresAt.Before(now) {
			delete(m.undoable, id)
		}
	}
	keep := make([]string, 0, len(m.suggestionOrder))
	for _, id := range m.suggestionOrder {
		s, ok := m.suggestions[id]
		if !ok {
			continue
		}
		if now.Sub(time.UnixMilli(s.CreatedAt)) > 10*time.Minute {
			delete(m.suggestions, id)
			continue
		}
		keep = append(keep, id)
	}
	m.suggestionOrder = keep
	for len(m.suggestionOrder) > 50 {
		delete(m.suggestions, m.suggestionOrder[0])
		m.suggestionOrder = m.suggestionOrder[1:]
	}
}

func (m *Manager) removeOrderLocked(id string) {
	for i, v := range m.suggestionOrder {
		if v == id {
			m.suggestionOrder = append(m.suggestionOrder[:i], m.suggestionOrder[i+1:]...)
			return
		}
	}
}

func (m *Manager) isProcessed(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.processed[id]
	return ok
}

func (m *Manager) markProcessed(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.processed[id]; ok {
		return
	}
	m.processed[id] = struct{}{}
	m.processedOrder = append(m.processedOrder, id)
	for len(m.processedOrder) > 100 {
		delete(m.dismissed, m.processedOrder[0])
		delete(m.processed, m.processedOrder[0])
		m.processedOrder = m.processedOrder[1:]
	}
}

func (m *Manager) stopTracking() {
	m.stopMu.Lock()
	cancel := m.stopFn
	m.stopFn = nil
	m.stopMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (m *Manager) setStop(cancel context.CancelFunc) {
	m.stopMu.Lock()
	m.stopFn = cancel
	m.stopMu.Unlock()
}

func (m *Manager) notify() {
	if m.onChanged != nil {
		m.onChanged()
	}
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
