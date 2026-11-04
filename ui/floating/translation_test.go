package floating

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestTranslationLabelsUseNamesForLegacyLanguageCodes(t *testing.T) {
	for _, tc := range []struct{ locale, code, want string }{
		{"zh-CN", "zh", "中文"}, {"zh-CN", "en", "英语"},
		{"en", "zh", "Chinese"}, {"en", "en", "English"},
		{"zh-CN", "pt", "葡萄牙语"}, {"en", "pt", "Portuguese"},
		{"zh-CN", "zh-CN", "简体中文（中国大陆）"},
		{"en", "zh-TW", "Traditional Chinese (Taiwan)"},
	} {
		if got := LanguageLabel(tc.locale, tc.code); got != tc.want {
			t.Errorf("LanguageLabel(%q,%q)=%q,want %q", tc.locale, tc.code, got, tc.want)
		}
	}
}

func TestTranslationPopoverMatchesTriggerAndKeepsSaveFailure(t *testing.T) {
	b := &Bar{Status: StatusHandsFree, Mode: "translation", Volume: .7}
	fail := true
	b.SetLanguages([]Language{{"en", "英语"}, {"ja", "日语"}}, "en", func(code string) error {
		if fail {
			return errors.New("save failed")
		}
		return nil
	}, func() {})
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale("zh-CN")
	tt.Advance(time.Second)
	r, _ := tt.Find("英语")
	if r.W <= 0 {
		t.Fatal("target missing")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	tt.Frame()
	if !b.languageOpen || !tt.HasText("日语") {
		t.Fatal("hover must open languages")
	}
	// The 126px menu extends to the right of the 134px indicator;
	// their interactive union is 180px in the original Chinese renderer.
	if b.AlertRect().W > 182 {
		t.Fatalf("popover is oversized: %+v", b.AlertRect())
	}
	floatingShot(t, tt, "translation-open")
	if err := tt.Click("日语"); err != nil {
		t.Fatal(err)
	}
	if b.SelectedLanguage != "en" || b.ActionError == "" {
		t.Fatal("failed save changed the selected language")
	}
	fail = false
	if err := tt.Click("日语"); err != nil {
		t.Fatal(err)
	}
	if b.SelectedLanguage != "ja" || b.Languages[0].Code != "ja" || b.ActionError != "" {
		t.Fatal("selection not applied")
	}
	tt.Move(10, 10)
	tt.Frame()
	tt.Frame()
	if b.languageOpen {
		t.Fatal("leaving trigger and popover must close it")
	}
}

func TestModeGlowUsesRectangleLocalCoordinates(t *testing.T) {
	for _, mode := range []string{"translation", "ask_anything"} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Absolute().Left(200).Top(350).Size(134, 40).Background(alertBackground).Draw(func(p *ui.Painter, r ui.Rect) { drawModeGlow(p, r, mode, .7, true) })
		}, 750, 500)
		im := tt.Image()
		colored := 0
		for y := 350; y < 390; y++ {
			for x := 200; x < 334; x++ {
				p := im.RGBAAt(x, y)
				if mode == "translation" && int(p.B) > int(p.R)+30 {
					colored++
				}
				if mode == "ask_anything" && int(p.G) > int(p.R)+30 {
					colored++
				}
			}
		}
		if colored < 100 {
			t.Fatalf("%s glow was drawn outside its rectangle: %d colored pixels", mode, colored)
		}
	}
}
