package hub

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// Typeless sy1 uses filter:blur inside an overflow:hidden keycap, rather
// than an outer box-shadow. Check the rendered pixels on both key widths.
func TestHomeShortcutAccentStaysInsideKeycap(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, accent := range []string{"translate", "askAnything"} {
			t.Run(fmt.Sprintf("dark=%v/%s", dark, accent), func(t *testing.T) {
				render := func(accent string) *ui.Tester {
					a := NewApp()
					tt := ui.NewTester(func(c *ui.Context) {
						p := paletteFor(c.Theme().Dark)
						ui.Column(c).Fill().Padding(20).Background(p.backgroundTopLayer).Children(func() {
							a.homeShortcutRow(c, p, shortcutCard{label: "Shortcut", accelerator: "Fn+LeftShift", accent: accent}, true, 680)
						})
					}, 720, 110)
					tt.SetDark(dark)
					tt.Frame()
					return tt
				}
				plain, tinted := render(""), render(accent)
				baseline, actual := plain.Image(), tinted.Image()
				for _, key := range []string{"Fn", "Left Shift"} {
					r, ok := tinted.Find(key)
					if !ok {
						t.Fatalf("missing key %q", key)
					}
					x := int(r.X + r.W/2)
					bottom := int(r.Y + r.H + (shortcutPillSize-r.H)/2)
					for y := bottom + 1; y <= bottom+10; y++ {
						if actual.RGBAAt(x, y) != baseline.RGBAAt(x, y) {
							t.Errorf("%s accent leaks below keycap at (%d,%d)", key, x, y)
							break
						}
					}
					if actual.RGBAAt(x, bottom-3) == baseline.RGBAAt(x, bottom-3) {
						t.Errorf("%s missing blurred color inside bottom edge", key)
					}
				}
			})
		}
	}
}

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
