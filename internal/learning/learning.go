// Package learning implements LiquidType v0.2.0's hotword-learning pipeline
// with SayRel's native input reader, selected providers and SQLite persistence.
package learning

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

type DictionaryStore interface {
	AddLearnedDictionary(context.Context, string) (history.DictionaryEntry, bool, error)
	RejectLearnedDictionary(context.Context, string, string) error
}

type HistoryStore interface {
	Get(context.Context, string) (*history.Record, error)
	Upsert(context.Context, history.UpsertInput) error
}

type Options struct {
	HistoryEnabled   func() bool
	ReadInput        func(int32) *insertion.InputSnapshot
	CaptureInput     func(int32) *insertion.InputSnapshot
	ReadTrackedInput func(uint64, int32, string) *insertion.InputSnapshot
	ReleaseInput     func(uint64)
	Dictionary       DictionaryStore
	History          HistoryStore
	OnChanged        func()
	Now              func() time.Time
	InitialDelay     time.Duration
	PollInterval     time.Duration
	ModelConfig      func() ModelConfig
	OnLearned        func([]LearnedWord)
	OnError          func(error)
}

type undoEntry struct{ word string }

type Manager struct {
	historyEnabled             func() bool
	readInput                  func(int32) *insertion.InputSnapshot
	captureInput               func(int32) *insertion.InputSnapshot
	readTrackedInput           func(uint64, int32, string) *insertion.InputSnapshot
	releaseInput               func(uint64)
	pendingHandle              uint64
	dictionary                 DictionaryStore
	history                    HistoryStore
	onChanged                  func()
	now                        func() time.Time
	initialDelay, pollInterval time.Duration
	modelConfig                func() ModelConfig
	onLearned                  func([]LearnedWord)
	onError                    func(error)
	mu                         sync.Mutex
	undoable                   map[string]undoEntry
	jobs                       map[uint64]context.CancelFunc
	nextJob                    uint64
	stopMu                     sync.Mutex
	stopFn, finishFn           func()
}

func NewManager(opts Options) *Manager {
	m := &Manager{captureInput: opts.CaptureInput, readTrackedInput: opts.ReadTrackedInput, releaseInput: opts.ReleaseInput, historyEnabled: opts.HistoryEnabled, readInput: opts.ReadInput, dictionary: opts.Dictionary, history: opts.History, onChanged: opts.OnChanged, now: opts.Now, initialDelay: opts.InitialDelay, pollInterval: opts.PollInterval, modelConfig: opts.ModelConfig, onLearned: opts.OnLearned, onError: opts.OnError, undoable: map[string]undoEntry{}, jobs: map[uint64]context.CancelFunc{}}
	if m.now == nil {
		m.now = time.Now
	}
	if m.historyEnabled == nil {
		m.historyEnabled = func() bool { return false }
	}
	if m.initialDelay <= 0 {
		m.initialDelay = 350 * time.Millisecond
	}
	if m.pollInterval <= 0 {
		m.pollInterval = 500 * time.Millisecond
	}
	return m
}

func (m *Manager) config() ModelConfig {
	if m.modelConfig == nil {
		return ModelConfig{}
	}
	return m.modelConfig()
}

func (m *Manager) CaptureSnapshot() *insertion.InputSnapshot {
	if !m.config().Enabled || m.readInput == nil && m.captureInput == nil {
		return nil
	}
	var snapshot *insertion.InputSnapshot
	if m.captureInput != nil {
		snapshot = m.captureInput(300)
	} else {
		snapshot = m.readInput(300)
	}
	if snapshot == nil {
		return nil
	}
	if snapshot.HasMarkedText || snapshot.SecureInput {
		m.DiscardSnapshot(snapshot)
		return nil
	}
	m.mu.Lock()
	old := m.pendingHandle
	m.pendingHandle = snapshot.TrackingHandle
	m.mu.Unlock()
	if old != 0 && m.releaseInput != nil {
		m.releaseInput(old)
	}
	return snapshot
}

type TrackInput struct {
	RequestID string
	HistoryID *string
	Before    insertion.InputSnapshot
	Inserted  string
}

func (m *Manager) TrackInsertedDictation(input TrackInput) {
	m.FinishTracking()
	config := m.config()
	if !config.Enabled || m.readInput == nil && m.readTrackedInput == nil {
		m.DiscardSnapshot(&input.Before)
		return
	}
	m.mu.Lock()
	if m.pendingHandle == input.Before.TrackingHandle {
		m.pendingHandle = 0
	}
	m.mu.Unlock()
	m.trackModel(input, config)
}

// FinishTracking seals the previous passage at a new dictation, as in
// HotwordLearner.stop. A sealed analysis may finish while the next recording runs.
func (m *Manager) FinishTracking() {
	m.stopMu.Lock()
	finish := m.finishFn
	m.stopMu.Unlock()
	if finish != nil {
		finish()
	}
}

// DiscardSnapshot releases a captured field when insertion did not start a watch.
func (m *Manager) DiscardSnapshot(snapshot *insertion.InputSnapshot) {
	if snapshot == nil || snapshot.TrackingHandle == 0 {
		return
	}
	m.mu.Lock()
	if m.pendingHandle == snapshot.TrackingHandle {
		m.pendingHandle = 0
	}
	m.mu.Unlock()
	if m.releaseInput != nil {
		m.releaseInput(snapshot.TrackingHandle)
	}
}

// StopTracking discards observation and in-flight work for cancellation/disable.
func (m *Manager) StopTracking() {
	m.stopMu.Lock()
	cancel := m.stopFn
	m.stopFn, m.finishFn = nil, nil
	m.stopMu.Unlock()
	if cancel != nil {
		cancel()
	}
	m.mu.Lock()
	pending := m.pendingHandle
	m.pendingHandle = 0
	for id, cancel := range m.jobs {
		cancel()
		delete(m.jobs, id)
	}
	m.mu.Unlock()
	if pending != 0 && m.releaseInput != nil {
		m.releaseInput(pending)
	}
}

func (m *Manager) Clear() {
	m.StopTracking()
	m.mu.Lock()
	m.undoable = map[string]undoEntry{}
	m.mu.Unlock()
}

// Undo is gated by the visible notice, as in LiquidType, rather than a second
// independent five-second token that could expire while a notice is queued.
func (m *Manager) UndoLearnedWord(id string) error {
	m.mu.Lock()
	pending, ok := m.undoable[id]
	m.mu.Unlock()
	if !ok {
		return errors.New("This learned word is no longer available to undo")
	}
	if m.dictionary == nil {
		return errors.New("The dictionary is unavailable")
	}
	if err := m.dictionary.RejectLearnedDictionary(context.Background(), id, pending.word); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.undoable, id)
	m.mu.Unlock()
	m.notify()
	return nil
}

func (m *Manager) persistEditedText(ctx context.Context, input TrackInput, edited string) {
	if ctx.Err() != nil || input.HistoryID == nil || !m.historyEnabled() || m.history == nil {
		return
	}
	row, err := m.history.Get(ctx, *input.HistoryID)
	if err != nil || row == nil || len(row.ModeMeta) == 0 {
		return
	}
	var meta map[string]any
	if json.Unmarshal(row.ModeMeta, &meta) != nil {
		return
	}
	meta["finalEditedText"] = edited
	raw, err := json.Marshal(meta)
	if err != nil {
		return
	}
	update := history.UpsertInput{ID: *input.HistoryID, ModeMeta: raw}
	if writer, ok := m.history.(interface {
		UpdateExisting(context.Context, history.UpsertInput) error
	}); ok {
		_ = writer.UpdateExisting(ctx, update)
	} else {
		_ = m.history.Upsert(ctx, update)
	}
}

func (m *Manager) notify() {
	if m.onChanged != nil {
		m.onChanged()
	}
}
