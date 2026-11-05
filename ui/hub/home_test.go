package hub

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Keep the shortcuts and sidebar while showing an empty activity calendar.
func TestHomeLayoutAndActions(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		t.Run(mode, func(t *testing.T) {
			app := NewApp()
			app.SetSettings(SettingsView{DictationShortcut: "Fn", TranslationShortcut: "Fn+LeftShift", AskAnythingShortcut: "Fn+Space"})
			app.SetVersion("0.1.0")
			updates := 0
			app.SetOnCheckUpdates(func() { updates++ })
			tester := ui.NewTester(app.View, windowWidth, windowHeight)
			tester.SetLocale("zh-CN")
			tester.SetDark(dark)
			tester.Advance(300 * time.Millisecond)
			for _, label := range []string{"说话，不要打字", "口述", "翻译", "问任何问题", "Left Shift", "Space", "热力图", "更少", "更多"} {
				if !tester.HasText(label) {
					t.Errorf("missing %q", label)
				}
			}
			if tester.HasText("热门使用案例") || tester.HasText("Gmail") || tester.HasText("查看全部") {
				t.Fatal("use-case grid was not replaced by the empty heatmap")
			}
			if app.statistics.heatmapWeeks != 34 {
				t.Fatal("empty history did not render the calendar")
			}
			save(t, os.Getenv("SAYREL_SHOTS"), "home-empty-heatmap-"+mode, tester)
			if err := tester.Click("检查更新"); err != nil {
				t.Fatal(err)
			}
			if updates != 1 {
				t.Errorf("updates = %d", updates)
			}
			footer, _ := tester.Find("版本 v0.1.0")
			tester.Scroll(600, 500, 0, 500)
			tester.Advance(300 * time.Millisecond)
			after, _ := tester.Find("版本 v0.1.0")
			if after != footer {
				t.Errorf("footer moved on scroll: %+v -> %+v", footer, after)
			}

		})
	}
}
