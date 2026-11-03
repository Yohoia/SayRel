package native

import (
	"errors"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

// ErrTimeout reports an async native call that never delivered a result.
var ErrTimeout = errors.New("native: request timed out")

// stringRequestHub lets one persistent C callback serve many one-shot async
// calls. Swift invokes the callback with (requestId, json); the hub routes the
// json to the waiter registered for that id. This avoids creating a fresh
// purego callback per call, whose memory could never be reclaimed.
type stringRequestHub struct {
	mu      sync.Mutex
	next    int32
	pending map[int32]chan string
	cb      uintptr
}

func newStringRequestHub() *stringRequestHub {
	h := &stringRequestHub{pending: make(map[int32]chan string)}
	h.cb = purego.NewCallback(func(id int32, json *byte) {
		h.deliver(id, goString(json))
	})
	return h
}

func (h *stringRequestHub) deliver(id int32, json string) {
	h.mu.Lock()
	ch := h.pending[id]
	delete(h.pending, id)
	h.mu.Unlock()
	if ch != nil {
		ch <- json
	}
}

// call invokes fn with a fresh request id and the shared callback, waiting up
// to timeout for the result.
func (h *stringRequestHub) call(fn func(id int32, cb uintptr), timeout time.Duration) (string, error) {
	h.mu.Lock()
	id := h.next
	h.next++
	ch := make(chan string, 1)
	h.pending[id] = ch
	h.mu.Unlock()

	fn(id, h.cb)

	select {
	case json := <-ch:
		return json, nil
	case <-time.After(timeout):
		h.mu.Lock()
		delete(h.pending, id)
		h.mu.Unlock()
		return "", ErrTimeout
	}
}
