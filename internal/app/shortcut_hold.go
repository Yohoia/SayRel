package app

import (
	"sync"
	"time"
)

const shortcutLongHold = 600 * time.Millisecond // Typeless LONG_PRESS_MS; SayRel hotkeys.ts.

// shortcutHold owns one physical gesture's timer. Like the original
// hotkeys.ts gesture ID, its generation invalidates even a callback that
// has already been posted when the key is released or a new gesture starts.
type shortcutHold struct {
	mu         sync.Mutex
	generation uint64
	stop       func()
	after      func(time.Duration, func()) func()
}

func (h *shortcutHold) arm(delay time.Duration, post func(func()), fire func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.generation++
	gen := h.generation
	if h.stop != nil {
		h.stop()
	}
	after := h.after
	if after == nil {
		after = func(d time.Duration, fn func()) func() {
			timer := time.AfterFunc(d, fn)
			return func() { timer.Stop() }
		}
	}
	h.stop = after(max(0, delay), func() {
		post(func() {
			h.mu.Lock()
			valid := h.generation == gen
			if valid {
				h.stop = nil
			}
			h.mu.Unlock()
			if valid {
				fire()
			}
		})
	})
}

func (h *shortcutHold) cancel() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.generation++
	if h.stop != nil {
		h.stop()
		h.stop = nil
	}
}
