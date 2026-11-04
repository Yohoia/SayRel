package hub

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// Exercise the failure modes of the original port: horizontal card content,
// backgrounds painting over text, combined keycaps, and a scrolling footer.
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
			var opened, openedURL, openedApp string
			app.SetOnOpenUseCase(func(name, url, application string) { opened, openedURL, openedApp = name, url, application })
			updates := 0
			app.SetOnCheckUpdates(func() { updates++ })
			tester := ui.NewTester(app.View, windowWidth, windowHeight)
			tester.SetLocale("zh-CN")
			tester.SetDark(dark)
			tester.Advance(300 * time.Millisecond)
			for _, label := range []string{"说话，不要打字", "口述", "翻译", "问任何问题", "Left Shift", "Space", "热门使用案例"} {
				if !tester.HasText(label) {
					t.Errorf("missing %q", label)
				}
			}
			gmail, ok := tester.Find("Gmail")
			if !ok {
				t.Fatal("missing Gmail card")
			}
			desc, ok := tester.Find(homeUseCases[0].description)
			if !ok || desc.X < gmail.X || desc.X+desc.W > gmail.X+gmail.W+1 || desc.Y < gmail.Y+64 || desc.Y+desc.H > gmail.Y+gmail.H {
				t.Fatalf("card contents escaped vertical layout: card=%+v description=%+v", gmail, desc)
			}
			if gmail.H != 160 {
				t.Errorf("card height = %v, want 160", gmail.H)
			}
			// An image painted over the card used to wash out its surface.
			surface := paletteFor(dark).backgroundTopLayer
			pixel := tester.Image().RGBAAt(int(gmail.X+gmail.W/2), int(gmail.Y+4))
			if pixel.R != surface.R || pixel.G != surface.G || pixel.B != surface.B {
				t.Errorf("card surface = %+v, want %+v", pixel, surface)
			}
			if err := tester.Click("Slack"); err != nil {
				t.Fatal(err)
			}
			if opened != "Slack" || openedURL != "https://app.slack.com/" || openedApp != "Slack" {
				t.Errorf("use case callback = %q %q %q", opened, openedURL, openedApp)
			}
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
			if err := tester.Click("查看全部"); err != nil {
				t.Fatal(err)
			}
			urls := tester.OpenedURLs()
			if len(urls) != 1 || urls[0] != "https://typeless.com/use-cases" {
				t.Errorf("opened URLs = %v", urls)
			}
		})
	}
}
