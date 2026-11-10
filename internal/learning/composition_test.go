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
	mu      sync.Mutex
	snap    *insertion.InputSnapshot
	now     time.Time
	version int
	reads   chan int
}

func newCompositionTrackerWithOptions(t *testing.T, configure func(*Options)) *compositionTracker {
	t.Helper()
	f := &compositionTracker{now: time.Now(), reads: make(chan int, 32)}
	f.snap = &insertion.InputSnapshot{TargetID: "editor", HasFocus: true, Value: compositionOriginal}
	opts := Options{
		InitialDelay: time.Millisecond, PollInterval: 2 * time.Millisecond,
		Now: func() time.Time { f.mu.Lock(); defer f.mu.Unlock(); return f.now },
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
	}
	if configure != nil {
		configure(&opts)
	}
	f.manager = NewManager(opts)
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
			t.Fatalf("tracker stopped before snapshot %d", version)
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
