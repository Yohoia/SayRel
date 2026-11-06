package app

import (
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

func TestShortcutHoldReleaseInvalidatesQueuedHint(t *testing.T) {
	var timer func()
	var queue []func()
	var delay time.Duration
	h := shortcutHold{after: func(d time.Duration, fn func()) func() {
		delay, timer = d, fn
		return func() {}
	}}
	post := func(fn func()) { queue = append(queue, fn) }
	fired := 0
	h.arm(shortcutLongHold, post, func() { fired++ })
	if delay != 600*time.Millisecond {
		t.Fatalf("hold threshold = %v", delay)
	}
	timer()    // Timer expired, but its UI callback has not run yet.
	h.cancel() // A release must win over the queued old gesture.
	queue[0]()
	if fired != 0 {
		t.Fatal("released shortcut showed long-hold hint")
	}
	h.arm(shortcutLongHold, post, func() { fired++ })
	old := timer
	h.cancel()
	h.arm(shortcutLongHold, post, func() { fired++ })
	old() // Deliberately deliver a stopped timer to simulate an expiry race.
	queue[len(queue)-1]()
	if fired != 0 {
		t.Fatal("old gesture cancelled a newer recording")
	}
	timer()
	queue[len(queue)-1]()
	if fired != 1 {
		t.Fatal("held gesture did not show exactly one hint")
	}
}

func TestMicrophoneNoticeFirstAndChangedDevice(t *testing.T) {
	devices := []hub.MicDevice{{ID: "built-in", Label: "MacBook 麦克风", Default: true}, {ID: "usb", Label: "USB Microphone"}}
	m := microphoneNotice{}
	for _, tc := range []struct{ selected, want string }{
		{"", "MacBook 麦克风"}, // First successful recording.
		{"", ""},            // Same default on the next recording stays quiet.
		{"built-in", ""},    // Auto -> explicit same physical device stays quiet.
		{"usb", "USB Microphone"},
		{"usb", ""},
		{"disconnected-device", "MacBook 麦克风"}, // Native falls back to the default.
	} {
		if got := m.started(tc.selected, devices); got != tc.want {
			t.Fatalf("started(%q) = %q, want %q", tc.selected, got, tc.want)
		}
	}
	if got := m.started("", nil); got != "" {
		t.Fatal("missing device list produced an invented device")
	}
	devices[0].Default, devices[1].Default = false, true
	if got := m.started("", devices); got != "USB Microphone" {
		t.Fatal("changed system default did not produce a notice")
	}
}

func TestFloatingShortcutHintsUseEnabledBindings(t *testing.T) {
	s := settings.Defaults()
	s.SetAccelerators("shortcut", []string{"Ctrl+Space", "F6"})
	s.SetAccelerators("translationShortcut", nil)
	s.SetAccelerators("askAnythingShortcut", []string{"Ctrl+Shift+Space"})
	got := floatingShortcuts(s)
	if got != [3]string{"Ctrl+Space", "", "Ctrl+Shift+Space"} {
		t.Fatalf("hint contains stale or disabled shortcut: %v", got)
	}
}
