package native

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

// KeyEvent is the JSON payload delivered by the Swift keyboard monitor.
type KeyEvent struct {
	Key                 string  `json:"key"`
	Pressed             bool    `json:"pressed"`
	Combination         string  `json:"combination"`
	Ts                  float64 `json:"ts"`
	SourceCode          int64   `json:"sourceCode,omitempty"`
	SourceType          uint32  `json:"sourceType,omitempty"`
	ReplacedCombination string  `json:"replacedCombination,omitempty"`
	Capture             bool    `json:"capture,omitempty"`
	Cancelled           bool    `json:"cancelled,omitempty"`
}

var keyboardOnce sync.Once
var keyboardErr error

var (
	kbStartMonitor          func(cb uintptr) int32
	kbStopMonitor           func() int32
	kbSetWatcherInterval    func(ms int32) int32
	kbUpdateTargetShortcuts func(json string) int32
	kbSetCaptureEnabled     func(enabled int32) int32
	kbResetPressing         func() int32
	kbProcessEvents         func() int32
	kbGetDeviceList         func() *byte
)

var (
	// stopMonitor emits a final cancelled gesture synchronously. It must
	// never run with kbMu held, since dispatchKeyEvent takes that lock.
	kbLifecycleMu sync.Mutex
	kbMu          sync.Mutex
	kbListeners   []func(KeyEvent)
	kbStarted     bool
	kbCallback    uintptr
)

func loadKeyboard() error {
	keyboardOnce.Do(func() {
		l, err := load("KeyboardHelper")
		if err != nil {
			keyboardErr = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"startMonitor", &kbStartMonitor},
			{"stopMonitor", &kbStopMonitor},
			{"setWatcherInterval", &kbSetWatcherInterval},
			{"updateTargetShortcuts", &kbUpdateTargetShortcuts},
			{"setShortcutCaptureEnabled", &kbSetCaptureEnabled},
			{"resetPressingKeycodes", &kbResetPressing},
			{"processEvents", &kbProcessEvents},
			{"getKeyboardDeviceList", &kbGetDeviceList},
		} {
			if err := l.sym(bind.fn, bind.name); err != nil {
				keyboardErr = err
				return
			}
		}
	})
	return keyboardErr
}

// KeyboardOnKey registers a key listener and returns an unsubscribe function.
func KeyboardOnKey(fn func(KeyEvent)) func() {
	kbMu.Lock()
	kbListeners = append(kbListeners, fn)
	idx := len(kbListeners) - 1
	kbMu.Unlock()
	return func() {
		kbMu.Lock()
		defer kbMu.Unlock()
		if idx < len(kbListeners) {
			kbListeners = append(kbListeners[:idx], kbListeners[idx+1:]...)
		}
	}
}

// KeyboardStart begins the global event tap, registering the persistent Go
// callback on first use.
func KeyboardStart() error {
	if err := loadKeyboard(); err != nil {
		return err
	}
	kbLifecycleMu.Lock()
	defer kbLifecycleMu.Unlock()
	if kbStarted {
		return nil
	}
	if kbCallback == 0 {
		kbCallback = purego.NewCallback(func(json *byte) {
			dispatchKeyEvent(goString(json))
		})
	}
	if ret := kbStartMonitor(kbCallback); ret != 0 {
		return fmt.Errorf("native: startMonitor failed (%d)", ret)
	}
	kbStarted = true
	return nil
}

// KeyboardStop tears down the global event tap.
func KeyboardStop() {
	if loadKeyboard() != nil {
		return
	}
	kbLifecycleMu.Lock()
	defer kbLifecycleMu.Unlock()
	if !kbStarted {
		return
	}
	_ = kbStopMonitor()
	kbStarted = false
}

// SetWatcherInterval sets the synthetic "is the monitor alive" poll interval.
func SetWatcherInterval(ms int32) int32 {
	if err := loadKeyboard(); err != nil {
		return -1
	}
	return kbSetWatcherInterval(ms)
}

// UpdateTargetShortcuts replaces the shortcut set the monitor reports on.
func UpdateTargetShortcuts(shortcuts []string) error {
	if err := loadKeyboard(); err != nil {
		return err
	}
	raw, err := json.Marshal(shortcuts)
	if err != nil {
		return err
	}
	if ret := kbUpdateTargetShortcuts(string(raw)); ret != 0 {
		return fmt.Errorf("native: updateTargetShortcuts failed (%d)", ret)
	}
	return nil
}

// SetShortcutCaptureEnabled toggles shortcut capture mode.
func SetShortcutCaptureEnabled(enabled bool) int32 {
	if err := loadKeyboard(); err != nil {
		return -1
	}
	return kbSetCaptureEnabled(boolInt32(enabled))
}

// ResetPressingKeycodes manually resets a gesture whose key-up was lost.
func ResetPressingKeycodes() int32 {
	if err := loadKeyboard(); err != nil {
		return -1
	}
	return kbResetPressing()
}

// ProcessEvents drains pending events on the caller's thread.
func ProcessEvents() int32 {
	if err := loadKeyboard(); err != nil {
		return -1
	}
	return kbProcessEvents()
}

// KeyboardDeviceList returns the IOKit keyboard devices as JSON.
func KeyboardDeviceList() (string, error) {
	if err := loadKeyboard(); err != nil {
		return "", err
	}
	return copyCString(kbGetDeviceList()), nil
}

func dispatchKeyEvent(raw string) {
	if raw == "" {
		return
	}
	var e KeyEvent
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		return
	}
	kbMu.Lock()
	listeners := make([]func(KeyEvent), len(kbListeners))
	copy(listeners, kbListeners)
	kbMu.Unlock()
	for _, l := range listeners {
		l(e)
	}
}
