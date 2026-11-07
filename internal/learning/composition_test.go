package learning

import (
	"sync"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

const compositionOriginal = "今天下午我准备去商店买几本书，然后回家整理项目记录。"
const compositionFinal = "今天下午我准备去青煵书店买几本书，然后回家整理项目记录。"

// Drive the real tracker with snapshots and a clock, without typing into
// the user's editor or waiting for the production stability interval.
type compositionTracker struct {
	manager *Manager
	key     func(KeyEvent)
	mu      sync.Mutex
	snap    *insertion.InputSnapshot
	now     time.Time
	version int
	reads   chan int
	stopped chan struct{}
}

func newCompositionTracker(t *testing.T) *compositionTracker {
	t.Helper()
	f := &compositionTracker{now: time.Now(), reads: make(chan int, 32), stopped: make(chan struct{})}
	f.snap = &insertion.InputSnapshot{TargetID: "editor", HasFocus: true, Value: compositionOriginal}
	f.manager = NewManager(Options{
		Enabled:      func() bool { return true },
		InitialDelay: time.Millisecond, PollInterval: 2 * time.Millisecond,
		Now:       func() time.Time { f.mu.Lock(); defer f.mu.Unlock(); return f.now },
		KeySource: func(fn func(KeyEvent)) func() { f.key = fn; return func() { close(f.stopped) } },
		ReadInput: func(int32) *insertion.InputSnapshot {
			f.mu.Lock()
			var snap *insertion.InputSnapshot
			if f.snap != nil {
				copy := *f.snap
				snap = &copy
			}
			version := f.version
			f.mu.Unlock()
			select {
			case f.reads <- version:
			default:
			}
			return snap
		},
	})
	t.Cleanup(f.manager.Clear)
	f.manager.TrackInsertedDictation(TrackInput{RequestID: "composition", Before: insertion.InputSnapshot{TargetID: "editor"}, Inserted: compositionOriginal})
	f.wait(t, 0)
	return f
}

func (f *compositionTracker) wait(t *testing.T, version int) {
	t.Helper()
	deadline := time.After(time.Second)
	// A second read means the preceding read has finished being processed.
	for count := 0; count < 2; {
		select {
		case got := <-f.reads:
			if got == version {
				count++
			}
		case <-deadline:
			t.Fatalf("tracker stopped before snapshot %d; suggestions=%+v", version, f.manager.ListSuggestions())
		}
	}
}

func (f *compositionTracker) step(t *testing.T, value string, marked bool, elapsed time.Duration) {
	t.Helper()
	f.mu.Lock()
	f.now = f.now.Add(elapsed)
	f.snap = &insertion.InputSnapshot{TargetID: "editor", HasFocus: true, Value: value, HasMarkedText: marked}
	f.version++
	version := f.version
	f.mu.Unlock()
	f.wait(t, version)
}

func TestChineseCompositionDoesNotLearnPinyinAndKeepsTracking(t *testing.T) {
	f := newCompositionTracker(t)
	partial := "今天下午我准备去青nan买几本书，然后回家整理项目记录。"
	f.step(t, partial, false, time.Second)
	f.step(t, partial, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 0 {
		t.Fatalf("unfinished pinyin became a suggestion: %+v", got)
	}
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("final committed correction = %+v, want 青煵书店", got)
	}
}

func TestContinuedCompositionWithdrawsEarlierSuggestion(t *testing.T) {
	f := newCompositionTracker(t)
	partial := "今天下午我准备去青煵买几本书，然后回家整理项目记录。"
	f.step(t, partial, false, time.Second)
	f.step(t, partial, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 {
		t.Fatalf("stable correction missing: %+v", got)
	}
	f.step(t, partial, true, time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 0 {
		t.Fatalf("suggestion survived active composition: %+v", got)
	}
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("stale partial correction: %+v", got)
	}
}

func TestCompositionEnterDoesNotUsePreviousSnapshot(t *testing.T) {
	f := newCompositionTracker(t)
	partial := "今天下午我准备去青煵买几本书，然后回家整理项目记录。"
	f.step(t, partial, false, time.Second)
	f.step(t, partial, true, 100*time.Millisecond)
	f.key(KeyEvent{Key: "Enter", Pressed: true})
	f.step(t, partial, true, 100*time.Millisecond)
	if got := f.manager.ListSuggestions(); len(got) != 0 {
		t.Fatalf("IME Enter published the previous partial snapshot: %+v", got)
	}
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("final correction missing: %+v", got)
	}
}

func TestDismissedCorrectionDoesNotReturnDuringContinuedTracking(t *testing.T) {
	f := newCompositionTracker(t)
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	got := f.manager.ListSuggestions()
	if len(got) != 1 {
		t.Fatalf("missing correction: %+v", got)
	}
	f.manager.DismissSuggestion(got[0].ID)
	f.step(t, compositionFinal, true, time.Second)
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 0 {
		t.Fatalf("dismissed correction reappeared: %+v", got)
	}
}

func TestTypingWithdrawsSuggestionBeforeSnapshotChanges(t *testing.T) {
	f := newCompositionTracker(t)
	partial := "今天下午我准备去青煵买几本书，然后回家整理项目记录。"
	f.step(t, partial, false, time.Second)
	f.step(t, partial, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 {
		t.Fatalf("missing initial correction: %+v", got)
	}
	f.key(KeyEvent{Key: "S", Pressed: true})
	f.step(t, partial, false, 100*time.Millisecond)
	if got := f.manager.ListSuggestions(); len(got) != 0 {
		t.Fatalf("typing retained a provisional suggestion: %+v", got)
	}
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("final correction missing: %+v", got)
	}
}

func TestTypingInAnotherTargetKeepsPreviousValidSuggestion(t *testing.T) {
	f := newCompositionTracker(t)
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	f.mu.Lock()
	f.snap = &insertion.InputSnapshot{TargetID: "another-editor", HasFocus: true, Value: "search"}
	f.mu.Unlock()
	f.key(KeyEvent{Key: "S", Pressed: true})
	select {
	case <-f.stopped:
	case <-time.After(time.Second):
		t.Fatal("focus switch did not stop tracking")
	}
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("other target removed a valid suggestion: %+v", got)
	}
}

func TestActiveCompositionCanFinishAfterInitialFifteenSeconds(t *testing.T) {
	f := newCompositionTracker(t)
	partial := "今天下午我准备去青nan买几本书，然后回家整理项目记录。"
	f.step(t, partial, true, 10*time.Second)
	f.key(KeyEvent{Key: "N", Pressed: true})
	f.step(t, partial, true, 10*time.Second)
	f.key(KeyEvent{Key: "Space", Pressed: true})
	f.step(t, compositionFinal, false, 10*time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("ongoing edit expired before final commit: %+v", got)
	}
}

func TestInactiveTrackingStillExpiresAndKeepsValidSuggestion(t *testing.T) {
	f := newCompositionTracker(t)
	f.step(t, compositionFinal, false, time.Second)
	f.step(t, compositionFinal, false, 2*time.Second)
	f.mu.Lock()
	f.now = f.now.Add(16 * time.Second)
	f.mu.Unlock()
	select {
	case <-f.stopped:
	case <-time.After(time.Second):
		t.Fatal("idle tracker did not expire")
	}
	if got := f.manager.ListSuggestions(); len(got) != 1 || got[0].Word != "青煵书店" {
		t.Fatalf("idle expiry removed valid suggestion: %+v", got)
	}
}
