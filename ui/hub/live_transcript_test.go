package hub

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSettingsDoNotExposeUnapprovedWritingControls(t *testing.T) {
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN"})
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	for i := 0; i < 6; i++ {
		for _, label := range []string{"写作风格", "润写程度", "自定义润写指令"} {
			if _, ok := tt.Find(label); ok {
				t.Fatalf("non-Typeless setting remains: %s", label)
			}
		}
		tt.Scroll(800, 500, 0, 180)
		tt.Frame()
	}
}

func TestLiveTranscriptSettingPersistsAndRollsBackOnFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := settings.NewStore(path)
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN", ShowLiveTranscript: true})
	fail := false
	a.SetOnChange(func(v SettingsView) error {
		if fail {
			return errors.New("could not save preview preference")
		}
		next := store.Get()
		next.ShowLiveTranscript = v.ShowLiveTranscript
		return store.Save(next)
	})
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	for i := 0; i < 8; i++ {
		if r, ok := tt.Find("显示实时转写开关"); ok && r.Y > 80 && r.Y+r.H < 650 {
			break
		}
		tt.Scroll(800, 500, 0, 160)
		tt.Frame()
	}
	if err := tt.Click("显示实时转写开关"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.settings.ShowLiveTranscript || settings.NewStore(path).Get().ShowLiveTranscript {
		t.Fatal("preview switch did not persist disabled state")
	}
	if err := tt.Click("显示实时转写开关"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !settings.NewStore(path).Get().ShowLiveTranscript {
		t.Fatal("preview switch did not persist enabled state")
	}
	tt.Advance(600 * time.Millisecond)
	save(t, os.Getenv("SAYREL_SHOTS"), "live-transcript-settings", tt)
	fail = true
	if err := tt.Click("显示实时转写开关"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.settings.ShowLiveTranscript || !tt.HasText("could not save preview preference") || !settings.NewStore(path).Get().ShowLiveTranscript {
		t.Fatal("save failure did not restore saved switch and report error")
	}
}
