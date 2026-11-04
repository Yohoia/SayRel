package floating

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTypelessFloatingStates(t *testing.T) {
	for _, status := range []Status{StatusIdleHidden, StatusHover, StatusStartingMicrophone, StatusRecording, StatusHandsFree, StatusRecordingDictating, StatusHandsFreeDictating, StatusLongPressing, StatusError} {
		b := &Bar{Status: status, Partial: "This extra transcript must stay hidden", Progress: 80, ShowHoverTip: true, Shortcuts: [3]string{"Fn", "Fn+Shift", "Fn+Space"}, Issue: &Issue{Kind: IssueProviderSetup}}
		tt := ui.NewTester(b.View, 750, 500)
		tt.SetLocale("zh-CN")
		tt.Advance(time.Second)
		tt.Frame()
		if tt.HasText(b.Partial) {
			t.Fatal("SayRel-only transcript visible")
		}
		if status == StatusLongPressing && (!tt.HasText("Fn") || !tt.HasText("翻译") || !tt.HasText("问任何问题")) {
			t.Fatal("shortcut rows missing")
		}
		if (status == StatusError || status == StatusLongPressing) && b.AlertRect().H > 400 {
			t.Fatalf("alert expands beyond content: %v", b.AlertRect())
		}
		floatingShot(t, tt, string(status))
	}
	for _, mode := range []string{"translation", "ask_anything"} {
		b := &Bar{Status: StatusHandsFree, Mode: mode, Volume: .7}
		b.SetLanguages([]Language{{"en", "英语"}, {"ja", "日语"}}, "en", func(code string) error { return nil }, func() {})
		tt := ui.NewTester(b.View, 750, 500)
		tt.SetLocale("zh-CN")
		tt.Advance(time.Second)
		tt.Frame()
		if mode == "translation" {
			if !tt.HasText("翻译为") {
				t.Fatal("translation indicator missing")
			}
			r, ok := tt.Find("英语")
			if !ok {
				t.Fatal("translation target missing")
			}
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Frame()
			tt.Frame()
		}
		floatingShot(t, tt, mode)
	}
}

func floatingShot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("SAYREL_FLOAT_SHOTS")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
