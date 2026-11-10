package learning

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

func modelTestStore(t *testing.T) *history.Store {
	t.Helper()
	db, err := history.Open(context.Background(), filepath.Join(t.TempDir(), "words.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func advanceModelClock(f *compositionTracker, elapsed time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(elapsed)
	f.mu.Unlock()
}

func awaitLearned(t *testing.T, ch <-chan []LearnedWord) []LearnedWord {
	t.Helper()
	select {
	case words := <-ch:
		return words
	case <-time.After(2 * time.Second):
		t.Fatal("model result did not reach durable learning")
		return nil
	}
}

func TestLiquidTypeSinglePassAutomaticallyPersistsAndUndoRejects(t *testing.T) {
	db := modelTestStore(t)
	learned := make(chan []LearnedWord, 1)
	var calls atomic.Int32
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.OnLearned = func(words []LearnedWord) { learned <- words }
		opts.ModelConfig = func() ModelConfig {
			return ModelConfig{Enabled: true, Key: "test", Analyze: func(ctx context.Context, before, after string) ([]string, error) {
				calls.Add(1)
				if before != compositionOriginal || after != compositionFinal {
					t.Error("wrong source passage", before, after)
				}
				return []string{"青煵书店", "不存在的名称", "项目记录"}, nil
			}}
		}
	})
	f.step(t, compositionFinal, false, time.Second)
	f.manager.FinishTracking()
	words := awaitLearned(t, learned)
	if len(words) != 1 || words[0].Word != "青煵书店" || calls.Load() != 1 {
		t.Fatal(words, calls.Load())
	}
	stored, _ := db.ListDictionary(context.Background())
	if len(stored) != 1 || stored[0].Source != "auto" {
		t.Fatal(stored)
	}
	advanceModelClock(f, time.Minute) // no independent five-second undo token
	if err := f.manager.UndoLearnedWord(words[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, created, err := db.AddLearnedDictionary(context.Background(), "青煵书店"); err != nil || created {
		t.Fatal("undo did not persist rejection", created, err)
	}
}

func TestComposingPassageIsNotAnalyzedAtFinish(t *testing.T) {
	db := modelTestStore(t)
	var calls atomic.Int32
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.ModelConfig = func() ModelConfig {
			return ModelConfig{Enabled: true, Key: "test", Analyze: func(context.Context, string, string) ([]string, error) { calls.Add(1); return []string{"青nan"}, nil }}
		}
	})
	f.step(t, "今天下午我准备去青nan书店买几本书，然后回家整理项目记录。", true, time.Second)
	f.manager.FinishTracking()
	if calls.Load() != 0 {
		t.Fatal("composition triggered analysis")
	}
}

func TestCaretLeavingPassageEndsObservationWithoutIdleWait(t *testing.T) {
	db := modelTestStore(t)
	learned := make(chan []LearnedWord, 1)
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.OnLearned = func(w []LearnedWord) { learned <- w }
		opts.ModelConfig = func() ModelConfig {
			return ModelConfig{Enabled: true, Key: "test", Analyze: func(context.Context, string, string) ([]string, error) { return []string{"青煵书店"}, nil }}
		}
	})
	f.step(t, compositionFinal+"下一句", false, time.Second)
	f.mu.Lock()
	f.snap.CaretLocation = len(units(f.snap.Value))
	f.version++
	f.mu.Unlock()
	words := awaitLearned(t, learned)
	if len(words) != 1 {
		t.Fatal(words)
	}
}

func TestNewDictationDoesNotCancelSealedAnalysis(t *testing.T) {
	db := modelTestStore(t)
	started, release := make(chan struct{}), make(chan struct{})
	learned := make(chan []LearnedWord, 1)
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.OnLearned = func(w []LearnedWord) { learned <- w }
		opts.ModelConfig = func() ModelConfig {
			return ModelConfig{Enabled: true, Key: "test", Analyze: func(context.Context, string, string) ([]string, error) {
				close(started)
				<-release
				return []string{"青煵书店"}, nil
			}}
		}
	})
	f.step(t, compositionFinal, false, time.Second)
	f.manager.FinishTracking()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("sealed passage not analyzed")
	}
	f.manager.TrackInsertedDictation(TrackInput{RequestID: "next", Before: insertion.InputSnapshot{TargetID: "editor"}, Inserted: compositionFinal})
	close(release)
	if len(awaitLearned(t, learned)) != 1 {
		t.Fatal("next recording discarded finished passage")
	}
}

func TestStoppedDisabledOrReconfiguredAnalysisCannotSave(t *testing.T) {
	for _, action := range []string{"stop", "disable", "provider"} {
		t.Run(action, func(t *testing.T) {
			db := modelTestStore(t)
			started, release, returned := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var enabled atomic.Bool
			enabled.Store(true)
			var key atomic.Value
			key.Store("first")
			f := newCompositionTrackerWithOptions(t, func(opts *Options) {
				opts.Dictionary = db
				opts.ModelConfig = func() ModelConfig {
					return ModelConfig{Enabled: enabled.Load(), Key: key.Load().(string), Analyze: func(context.Context, string, string) ([]string, error) {
						close(started)
						<-release
						close(returned)
						return []string{"青煵书店"}, nil
					}}
				}
			})
			f.step(t, compositionFinal, false, time.Second)
			f.manager.FinishTracking()
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("analysis not started")
			}
			switch action {
			case "stop":
				f.manager.StopTracking()
			case "disable":
				enabled.Store(false)
			case "provider":
				key.Store("second")
			}
			close(release)
			<-returned
			f.manager.mu.Lock()
			f.manager.mu.Unlock() // final writes share this lock
			// Wait until the analyzer has completed its publication/cleanup path.
			deadline := time.Now().Add(time.Second)
			for {
				f.manager.mu.Lock()
				n := len(f.manager.jobs)
				f.manager.mu.Unlock()
				if n == 0 {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("analysis did not finish")
				}
				time.Sleep(time.Millisecond)
			}
			words, _ := db.ListDictionary(context.Background())
			if len(words) != 0 {
				t.Fatal("invalidated result saved", words)
			}
		})
	}
}

func TestMissingModelNeverUsesRemovedRuleFallback(t *testing.T) {
	db := modelTestStore(t)
	failed := make(chan error, 1)
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.OnError = func(e error) { failed <- e }
		opts.ModelConfig = func() ModelConfig { return ModelConfig{Enabled: true, Key: "missing"} }
	})
	f.step(t, compositionFinal, false, time.Second)
	f.manager.FinishTracking()
	select {
	case <-failed:
	case <-time.After(time.Second):
		t.Fatal("missing model not reported")
	}
	words, _ := db.ListDictionary(context.Background())
	if len(words) != 0 {
		t.Fatal("removed rules still learned", words)
	}
}

func TestLastEditIsReadFromOriginalFieldAfterFocusSwitch(t *testing.T) {
	db := modelTestStore(t)
	learned := make(chan []LearnedWord, 1)
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.OnLearned = func(w []LearnedWord) { learned <- w }
		opts.ModelConfig = func() ModelConfig {
			return ModelConfig{Enabled: true, Key: "test", Analyze: func(_ context.Context, before, after string) ([]string, error) {
				if after != compositionFinal {
					t.Errorf("final edit lost on focus switch: %q", after)
				}
				return []string{"青煵书店"}, nil
			}}
		}
	})
	// The retained element changed just before focus left; it has not yet been
	// observed. A focused-field reader would return a different field or nil.
	f.mu.Lock()
	f.snap.Value = compositionFinal
	f.snap.HasFocus = false
	f.version++
	f.mu.Unlock()
	if len(awaitLearned(t, learned)) != 1 {
		t.Fatal("final edit was not learned")
	}
}

func TestRetainedInputWithoutCaretUsesSixSecondFallback(t *testing.T) {
	db := modelTestStore(t)
	learned := make(chan []LearnedWord, 1)
	f := newCompositionTrackerWithOptions(t, func(opts *Options) {
		opts.Dictionary = db
		opts.OnLearned = func(w []LearnedWord) { learned <- w }
		opts.ModelConfig = func() ModelConfig {
			return ModelConfig{Enabled: true, Key: "test", Analyze: func(context.Context, string, string) ([]string, error) { return []string{"青煵书店"}, nil }}
		}
	})
	// Start a watch whose caret was never available.
	f.manager.StopTracking()
	f.mu.Lock()
	f.snap.Value = compositionOriginal
	f.snap.CaretUnavailable = true
	f.version++
	v := f.version
	f.mu.Unlock()
	f.manager.TrackInsertedDictation(TrackInput{Before: insertion.InputSnapshot{TargetID: "editor"}, Inserted: compositionOriginal})
	f.wait(t, v)
	f.mu.Lock()
	f.snap.Value = compositionFinal
	f.now = f.now.Add(time.Second)
	f.version++
	v = f.version
	f.mu.Unlock()
	f.wait(t, v)
	advanceModelClock(f, 6*time.Second)
	if len(awaitLearned(t, learned)) != 1 {
		t.Fatal("no-caret field did not settle")
	}
}

func TestRetainedHandleIsUsedAndReleasedOnStopAndCaptureDiscard(t *testing.T) {
	var releases atomic.Int32
	reads := make(chan struct{}, 8)
	m := NewManager(Options{
		InitialDelay: time.Millisecond, PollInterval: time.Millisecond,
		ModelConfig: func() ModelConfig { return ModelConfig{Enabled: true} },
		CaptureInput: func(int32) *insertion.InputSnapshot {
			return &insertion.InputSnapshot{TrackingHandle: 17, TargetID: "retained", Value: compositionOriginal}
		},
		ReadTrackedInput: func(handle uint64, _ int32, _ string) *insertion.InputSnapshot {
			if handle != 17 {
				t.Error("wrong handle", handle)
			}
			select {
			case reads <- struct{}{}:
			default:
			}
			return &insertion.InputSnapshot{TrackingHandle: 17, TargetID: "retained", Value: compositionOriginal, HasFocus: true}
		},
		ReadInput: func(int32) *insertion.InputSnapshot {
			t.Error("read current focused field instead of retained input")
			return nil
		},
		ReleaseInput: func(h uint64) {
			if h != 17 {
				t.Error(h)
			}
			releases.Add(1)
		},
	})
	defer m.Clear()
	s := m.CaptureSnapshot()
	m.DiscardSnapshot(s)
	if releases.Load() != 1 {
		t.Fatal("discard leaked capture")
	}
	s = m.CaptureSnapshot()
	m.TrackInsertedDictation(TrackInput{Before: *s, Inserted: compositionOriginal})
	select {
	case <-reads:
	case <-time.After(time.Second):
		t.Fatal("retained input not read")
	}
	m.StopTracking()
	deadline := time.Now().Add(time.Second)
	for releases.Load() != 2 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if releases.Load() != 2 {
		t.Fatal("stopped observation leaked handle", releases.Load())
	}
}
