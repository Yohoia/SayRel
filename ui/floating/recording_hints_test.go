package floating

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMicrophoneDeviceNoticeExpiresAndKeepsTranscriptPosition(t *testing.T) {
	b := &Bar{Status: StatusHandsFree, ShowLiveTranscript: true, Partial: "实时字幕保持在悬浮条上方。"}
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale("zh-CN")
	tt.Frame()
	pill := b.PillRect()
	transcript, _ := tt.Find(b.Partial)
	b.ShowMicrophoneNotice("MacBook Pro 麦克风", tt.Now())
	tt.Frame()
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("使用中MacBook Pro 麦克风") {
		t.Fatal("device label not shown after successful recording start")
	}
	if got, _ := tt.Find(b.Partial); got != transcript || b.PillRect() != pill {
		t.Fatal("microphone notice moved existing transcript or capsule")
	}
	floatingShot(t, tt, "microphone-device-with-transcript")
	tt.Advance(1749 * time.Millisecond)
	if !tt.HasText("使用中MacBook Pro 麦克风") {
		t.Fatal("device notice disappeared before 2000ms")
	}
	tt.Advance(time.Millisecond)
	if tt.HasText("使用中MacBook Pro 麦克风") {
		t.Fatal("device notice did not expire automatically at 2000ms")
	}
	if got, _ := tt.Find(b.Partial); got != transcript || b.PillRect() != pill {
		t.Fatal("expiry moved transcript or capsule")
	}
	for _, status := range []Status{StatusLongPressing, StatusError, StatusIdleHidden, StatusRecordingDictating} {
		b.ShowMicrophoneNotice("USB", tt.Now())
		b.Status = status
		tt.Frame()
		if tt.HasText("使用中USB") {
			t.Fatalf("device notice obscures higher priority state %s", status)
		}
	}
}

func TestLongHoldShortcutCardUsesCurrentBindings(t *testing.T) {
	b := &Bar{Status: StatusLongPressing, Shortcuts: [3]string{"Fn", "Fn+Left Shift", "Fn+Space"}}
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if !tt.HasText("SayRel 快捷键") || !tt.HasText("问任何问题") || !tt.HasText("翻译") || !tt.HasText("Fn") {
		t.Fatalf("shortcut reference missing: %v", tt.Texts())
	}
	if r := b.AlertRect(); r.W < 360 || r.W > 440 || r.Y < 0 {
		t.Fatalf("shortcut card outside Typeless size limits: %+v", r)
	}
	floatingShot(t, tt, "long-hold-shortcut-reference")
	b.Shortcuts = [3]string{"Ctrl+Space", "", "Ctrl+Shift+Space"}
	tt.Frame()
	if tt.HasText("翻译") || tt.HasText("Fn") {
		t.Fatal("disabled or previous shortcuts remain in hint")
	}
	if !strings.Contains(strings.Join(tt.Texts(), " "), "Ctrl") {
		t.Fatal("custom shortcut not rendered")
	}
	b.Status = StatusIdleHidden // Key release.
	tt.Frame()
	if tt.HasText("SayRel 快捷键") || b.AlertRect().W != 0 {
		t.Fatal("shortcut hint survived key release")
	}
}
