package hub

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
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
			app.statistics.value = &history.HomeStatistics{Activity: history.ActivityStatistics{Today: "2026-11-05"}}
			updates := 0
			app.SetOnCheckUpdates(func() { updates++ })
			tester := ui.NewTester(app.View, windowWidth, windowHeight)
			tester.SetLocale("zh-CN")
			tester.SetDark(dark)
			tester.Advance(300 * time.Millisecond)
			for _, label := range []string{"说话，不要打字", "口述", "翻译", "问任何问题", "Left Shift", "Space", "活跃天数", "当前连续天数", "最长连续天数", "更少", "更多", "六月", "十月"} {
				if !tester.HasText(label) {
					t.Errorf("missing %q", label)
				}
			}
			for _, label := range []string{"热门使用案例", "Gmail", "查看全部", "个性化", "洞察"} {
				if tester.HasText(label) {
					t.Errorf("home must not show %q", label)
				}
			}
			// Typeless has_more_before is false with no history: Earlier
			// disabled, and Later disabled at the latest page.
			for _, label := range []string{"更早的活动", "较近的活动"} {
				if _, ok := tester.Find(label); !ok {
					t.Errorf("missing %q", label)
				}
			}
			save(t, os.Getenv("SAYREL_SHOTS"), "home-empty-heatmap-"+mode, tester)
			if err := tester.Click("检查更新"); err != nil {
				t.Fatal(err)
			}
			if updates != 1 {
				t.Errorf("updates = %d", updates)
			}
			footer, _ := tester.Find("v0.1.0")
			tester.Scroll(600, 500, 0, 500)
			tester.Advance(300 * time.Millisecond)
			after, _ := tester.Find("v0.1.0")
			if after != footer {
				t.Errorf("footer moved on scroll: %+v -> %+v", footer, after)
			}

		})
	}
}
