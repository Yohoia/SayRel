package learning

import (
	"context"
	"errors"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"strings"
	"time"
)

type ModelConfig struct {
	Enabled bool
	Key     string
	Analyze func(context.Context, string, string) ([]string, error)
}
type LearnedWord struct{ ID, Word string }
type modelResult struct {
	before, after string
	terms         []string
}

// trackModel ports the v0.2.0 begin → poll → stop → evaluate lifecycle.
// Native secure-input/IME validation and invalidation on disable are retained
// as explicit platform safeguards, not a second learning strategy.
func (m *Manager) trackModel(input TrackInput, config ModelConfig) {
	ctx, cancel := context.WithCancel(context.Background())
	finish, done := make(chan struct{}, 1), make(chan struct{})
	m.stopMu.Lock()
	m.stopFn = cancel
	m.finishFn = func() {
		select {
		case finish <- struct{}{}:
		default:
		}
		select {
		case <-done:
		case <-ctx.Done():
		}
	}
	m.stopMu.Unlock()
	go func() {
		if input.Before.TrackingHandle != 0 && m.releaseInput != nil {
			defer m.releaseInput(input.Before.TrackingHandle)
		}
		read := func(holding string) *insertion.InputSnapshot {
			if input.Before.TrackingHandle != 0 && m.readTrackedInput != nil {
				return m.readTrackedInput(input.Before.TrackingHandle, 300, holding)
			}
			return m.readInput(300)
		}
		defer close(done)
		defer cancel()
		active := func() bool {
			current := m.config()
			return ctx.Err() == nil && current.Enabled && current.Key == config.Key
		}
		wait := func(delay time.Duration) bool {
			timer := time.NewTimer(delay)
			defer timer.Stop()
			select {
			case <-timer.C:
				return active()
			case <-ctx.Done():
				return false
			case <-finish:
				return false
			}
		}
		if !wait(m.initialDelay) {
			return
		}
		var w *passageWatch
		for attempt := 0; attempt < 5; attempt++ {
			if !active() {
				return
			}
			snapshot := read("")
			if !active() {
				return
			}
			if snapshot != nil && snapshot.SecureInput {
				return
			}
			if snapshot != nil && snapshot.TargetID == input.Before.TargetID && !snapshot.HasMarkedText {
				w = beginPassage(input.Inserted, *snapshot)
				if w != nil {
					break
				}
			}
			if attempt == 4 || !wait(m.pollInterval) {
				return
			}
		}
		began, lastEdit := m.now(), m.now()
		composing := false
		evaluate := func() {
			if active() && !composing {
				m.analyzePassage(ctx, input, config, w.core)
			}
		}
		ticker := time.NewTicker(m.pollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-finish:
				evaluate()
				return
			case <-ticker.C:
				if !active() {
					return
				}
				now := m.now()
				if now.Sub(began) > 45*time.Second {
					evaluate()
					return
				}
				snapshot := read(w.latest)
				if !active() {
					return
				}
				if snapshot == nil {
					evaluate()
					return
				}
				if snapshot.SecureInput {
					return
				}
				// A different handle is never a continuation of this observation.
				if snapshot.TargetID != input.Before.TargetID {
					evaluate()
					return
				}
				if snapshot.HasMarkedText {
					composing = true
					continue
				}
				composing = false
				if len(units(snapshot.Value)) > 20000 {
					evaluate()
					return
				}
				start, passage, ok := locatePassage(snapshot.Value, w.before, w.after, w.start, w.start+len(units(w.latest)))
				if !ok || strings.TrimSpace(passage) == "" {
					evaluate()
					return
				}
				if !textEqual(passage, w.latest) && w.before == "" && w.after == "" && characterCount(w.inserted) >= 12 && kept(w.inserted, passage) < .3 {
					evaluate()
					return
				}
				if characterCount(passage) > characterCount(w.inserted)*3+200 {
					evaluate()
					return
				}
				stable := textEqual(passage, w.latest)
				if !stable {
					w.changes++
					lastEdit = now
				}
				span := dictatedSpan(w.inserted, passage)
				w.start, w.latest, w.core = start, passage, unitString(units(passage)[span.start:span.end])
				away := false
				if !snapshot.CaretUnavailable {
					selection := textRange{snapshot.CaretLocation, snapshot.CaretLocation + snapshot.SelectionLength}
					sel := textRange{selection.start - start, selection.end - start}
					caretMoved := stable && w.lastSelection != nil && selection != *w.lastSelection
					away = caretIsAway(sel, span) || w.changes > 0 && caretMoved && sel.start == sel.end && sel.start == span.end && endsWithPunctuation(w.core)
					copy := selection
					w.lastSelection = &copy
					if !away {
						w.caretWasInside = true
					}
				} else {
					w.lastSelection = nil
				}
				// Read and update the original field before applying the source's
				// stable + frontmost/focus/caret stop rule. A last edit on switch
				// must survive even when the frontmost field is now unrelated.
				if stable && (!snapshot.HasFocus || away && w.caretWasInside) {
					evaluate()
					return
				}
				idleLimit := 6 * time.Second
				if w.caretWasInside {
					idleLimit = 15 * time.Second
				}
				if now.Sub(lastEdit) >= idleLimit {
					evaluate()
					return
				}
			}
		}
	}()
}

func (m *Manager) analyzePassage(observation context.Context, input TrackInput, config ModelConfig, final string) {
	evaluation := learningText("evaluate", input.Inserted, final, nil)
	if !evaluation.OK || !evaluation.Value {
		return
	}
	before, after := evaluation.Before, evaluation.After
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	m.mu.Lock()
	current := m.config()
	if observation.Err() != nil || !current.Enabled || current.Key != config.Key {
		m.mu.Unlock()
		cancel()
		return
	}
	m.nextJob++
	id := m.nextJob
	m.jobs[id] = cancel
	m.mu.Unlock()
	go func() {
		defer cancel()
		defer func() { m.mu.Lock(); delete(m.jobs, id); m.mu.Unlock() }()
		if config.Analyze == nil {
			if m.onError != nil {
				m.onError(errors.New("Select a writing model in Providers to learn hotwords"))
			}
			return
		}
		terms, err := config.Analyze(ctx, before, after)
		current := m.config()
		if ctx.Err() != nil || !current.Enabled || current.Key != config.Key {
			return
		}
		if err != nil {
			if m.onError != nil {
				m.onError(err)
			}
			return
		}
		m.applyModelResult(ctx, input, config.Key, modelResult{before: before, after: after, terms: terms})
	}()
}

func (m *Manager) applyModelResult(ctx context.Context, input TrackInput, key string, result modelResult) {
	if m.dictionary == nil {
		if m.onError != nil {
			m.onError(errors.New("Persistent hotword learning is unavailable"))
		}
		return
	}
	terms := ValidModelTerms(result.before, result.after, result.terms)
	var learned []LearnedWord
	var saveErr error
	m.mu.Lock()
	current := m.config()
	if ctx.Err() != nil || !current.Enabled || current.Key != key {
		m.mu.Unlock()
		return
	}
	for _, term := range terms {
		entry, created, err := m.dictionary.AddLearnedDictionary(ctx, term)
		if err != nil {
			saveErr = err
			break
		}
		if created {
			m.undoable[entry.ID] = undoEntry{word: entry.Word}
			learned = append(learned, LearnedWord{ID: entry.ID, Word: entry.Word})
		}
	}
	m.mu.Unlock()
	m.persistEditedText(ctx, input, result.after)
	if len(learned) > 0 {
		m.notify()
		if m.onLearned != nil {
			m.onLearned(learned)
		}
	}
	if saveErr != nil && m.onError != nil {
		m.onError(errors.New("Could not save learned words. Please try again."))
	}
}
