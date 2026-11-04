package hub

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestRenderShots renders the hub at the Typeless window size, light and
// dark, on the home page and with the settings modal open. Set
// SAYREL_SHOTS to a directory to also write the PNGs for side-by-side
// comparison with Typeless.
func TestRenderShots(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	out := os.Getenv("SAYREL_SHOTS")
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		app := NewApp()
		app.SetSettings(SettingsView{
			Appearance:          AppearanceSystem,
			DictationShortcut:   "Fn",
			TranslationShortcut: "Fn+Shift",
			AskAnythingShortcut: "Fn+Space",
			MicDevices:          []MicDevice{{ID: "builtin", Label: "MacBook Pro Microphone", Transport: "builtin"}},
			PushToTalk:          true,
			MicPermission:       true,
		})
		app.SetVersion("0.1.0")
		tester := ui.NewTester(app.View, windowWidth, windowHeight)
		tester.SetLocale("zh-CN")
		tester.SetDark(dark)
		tester.Frame()
		tester.Advance(300 * time.Millisecond)
		for _, want := range []string{"首页", "历史记录", "词典"} {
			if _, ok := tester.Find(want); !ok {
				t.Errorf("%s: sidebar item %q missing", mode, want)
			}
		}
		save(t, out, "home-"+mode, tester)

		if err := tester.Click("设置"); err != nil {
			t.Fatalf("%s: open settings: %v", mode, err)
		}
		tester.Frame()
		if !app.modalOpen || app.menu != MenuSettings {
			t.Fatalf("%s: settings modal not open (open=%v menu=%q)", mode, app.modalOpen, app.menu)
		}
		for _, want := range []string{"服务商", "快捷键", "翻译", "随便问", "语言"} {
			if _, ok := tester.Find(want); !ok {
				t.Errorf("%s: settings modal is missing %q", mode, want)
			}
		}
		save(t, out, "settings-"+mode, tester)

		if err := tester.Click("关闭"); err != nil {
			t.Fatalf("%s: close modal: %v", mode, err)
		}
		tester.Frame()
		if app.modalOpen {
			t.Errorf("%s: modal still open after close", mode)
		}
	}
}

func save(t *testing.T, dir, name string, tester *ui.Tester) {
	t.Helper()
	if dir == "" {
		return
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tester.Image()); err != nil {
		t.Fatal(err)
	}
}
