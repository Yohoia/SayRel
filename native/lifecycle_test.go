package native

import (
	"testing"
	"time"
)

// Native startup/stop may wait for a callback that is already in flight.
// These shims model that handshake without opening the mic or event tap.
func callbackDrained(run func()) (bool, <-chan struct{}) {
	done := make(chan struct{})
	go func() { defer close(done); run() }()
	select {
	case <-done:
		return true, done
	case <-time.After(100 * time.Millisecond):
		return false, done
	}
}

func waitCallback(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("callback remained blocked after native call returned")
	}
}

func TestAudioStartAllowsNativeCallback(t *testing.T) {
	if err := loadAudio(); err != nil {
		t.Fatal(err)
	}
	original := audioStartC
	defer func() { audioStartC = original; audioStarted = false; audioOnPCM = nil }()
	var drained bool
	var done <-chan struct{}
	value := int16(1)
	audioStartC = func(string, uintptr) int32 {
		drained, done = callbackDrained(func() { dispatchAudio(&value, 1, .1) })
		return 0
	}
	if err := AudioStart("", func([]int16, float32) {}); err != nil {
		t.Fatal(err)
	}
	waitCallback(t, done)
	if !drained {
		t.Fatal("audio startup held the lock needed by its PCM callback")
	}
}

func TestAudioStopDrainsNativeCallback(t *testing.T) {
	if err := loadAudio(); err != nil {
		t.Fatal(err)
	}
	original := audioStopC
	defer func() { audioStopC = original; audioStarted = false; audioOnPCM = nil }()
	audioStarted = true
	received := make(chan struct{}, 1)
	audioOnPCM = func([]int16, float32) { received <- struct{}{} }
	var drained bool
	var done <-chan struct{}
	value := int16(1)
	audioStopC = func() int32 {
		drained, done = callbackDrained(func() { dispatchAudio(&value, 1, .1) })
		return 0
	}
	AudioStop()
	waitCallback(t, done)
	if !drained {
		t.Fatal("audio stop waited on a PCM callback blocked by audioMu")
	}
	select {
	case <-received:
	default:
		t.Fatal("last PCM callback was discarded during stop")
	}
}

func TestKeyboardStopDrainsCancelledKey(t *testing.T) {
	if err := loadKeyboard(); err != nil {
		t.Fatal(err)
	}
	original := kbStopMonitor
	defer func() { kbStopMonitor = original; kbStarted = false }()
	kbStarted = true
	var drained bool
	var done <-chan struct{}
	kbStopMonitor = func() int32 {
		drained, done = callbackDrained(func() { dispatchKeyEvent(`{"combination":"Fn","pressed":false,"cancelled":true}`) })
		return 0
	}
	KeyboardStop()
	waitCallback(t, done)
	if !drained {
		t.Fatal("keyboard stop waited on a final key callback blocked by kbMu")
	}
}
