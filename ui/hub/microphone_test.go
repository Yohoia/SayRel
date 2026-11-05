package hub

import (
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMicrophoneDescriptionsFollowTypeless(t *testing.T) {
	for _, tc := range []struct {
		device      MicDevice
		hint        string
		recommended bool
	}{
		{MicDevice{Label: "MacBook Pro Microphone", Transport: "builtin"}, "推荐", true},
		{MicDevice{Label: "Line In", Transport: "builtin"}, "外部麦克风", false},
		{MicDevice{Label: "AirPods Pro", Transport: "usb"}, "蓝牙麦克风", false},
		{MicDevice{Label: "Jabra", Transport: "bluetooth"}, "蓝牙麦克风", false},
		{MicDevice{Label: "Yeti", Transport: "usb"}, "外部麦克风", false},
	} {
		if hint, rec := microphoneDescription(tc.device); hint != tc.hint || rec != tc.recommended {
			t.Errorf("%s = %q/%v, want %q/%v", tc.device.Label, hint, rec, tc.hint, tc.recommended)
		}
	}
	got := microphoneDevices([]MicDevice{{ID: "u", Label: "Yeti", Transport: "usb"}, {ID: "v", Label: "Teams", Transport: "virtual"}, {ID: "b", Label: "MacBook Pro Microphone", Transport: "builtin"}})
	if len(got) != 2 || got[0].ID != "b" {
		t.Fatalf("devices = %+v, want recommended first and virtual dropped", got)
	}
}

func TestMicrophoneDialogSelectsImmediately(t *testing.T) {
	for _, dark := range []bool{false, true} {
		a := NewApp()
		a.SetSettings(SettingsView{Language: "zh-CN", TranslationTargets: []string{"en"}, MicDefaultLabel: "MacBook Pro Microphone",
			MicDevices: []MicDevice{{ID: "b", Label: "MacBook Pro Microphone", Transport: "builtin", Default: true}, {ID: "u", Label: "Yeti Stereo", Transport: "usb"}}})
		var saved []SettingsView
		a.SetOnChange(func(v SettingsView) error { saved = append(saved, v); return nil })
		refreshed := 0
		a.SetOnRefreshMicDevices(func() { refreshed++ })
		a.SetOnMicTestToggle(func(bool, string) error { return nil })
		a.SetMicLevelFn(func() float32 { return .05 })
		a.OpenMenu(MenuSettings)
		tt := ui.NewTester(a.View, 1080, 750)
		tt.SetLocale("zh-CN")
		tt.SetDark(dark)
		tt.Frame()
		tt.Scroll(600, 400, 0, 400)
		tt.Frame()
		if err := tt.Click("选择麦克风"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !a.micDialog || refreshed != 1 || !a.micTesting {
			t.Fatalf("picker did not refresh, open and test: %v %d %v", a.micDialog, refreshed, a.micTesting)
		}
		if _, ok := tt.Find("保存"); ok {
			t.Fatal("Typeless hides the Save button")
		}
		if err := tt.Click("Yeti Stereo"); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 6; i++ {
			tt.Frame()
		}
		if a.settings.MicDevice != "u" || len(saved) != 1 {
			t.Fatalf("choosing a device must save it: %q %d", a.settings.MicDevice, len(saved))
		}
		name := "microphone-light"
		if dark {
			name = "microphone-dark"
		}
		save(t, os.Getenv("SAYREL_SHOTS"), name, tt)
		if err := tt.Click("关闭"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if a.micDialog || a.micTesting {
			t.Fatal("closing must stop the test stream")
		}
	}
}
