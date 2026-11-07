package hub

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/locale"
)

// typelessSwitch is Px1 (DgIickWL.mjs:159460-159504): 30×18, a 14px
// thumb that moves 12 in 300ms, the track accent when on and
// fill.action.hover (dark rgba(82,82,82)) when off, fading in 500ms.
func typelessSwitch(c *ui.Context, p palette, key, label string, on *bool) ui.Element {
	b := ui.SwitchBase(c.Key(key), on).Size(30, 18).Radius(9).Label(localized(c, label)).FocusRing(false).
		Transition(ui.ElementTransition{Duration: 500 * time.Millisecond, Colors: true, Ease: ui.CubicBezier(.4, 0, .2, 1)})
	track := ui.RGBA(119, 119, 119, .2)
	if c.Theme().Dark {
		track = ui.RGBA(82, 82, 82, 1)
	}
	if *on {
		track = p.accent
	}
	b.Background(track)
	position := b.AnimateTo("thumb", 12*boolOpacity(*on), ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.CubicBezier(.4, 0, .2, 1)})
	// The unchecked thumb is MUI's default: white, grey[300] in dark mode.
	thumb := ui.Hex("#FFFFFF")
	if c.Theme().Dark && !*on {
		thumb = ui.Hex("#E0E0E0")
	}
	focus := b.FocusVisible()
	b.Children(func() {
		t := ui.Box(c).Absolute().Left(2+position).Top(2).Size(14, 14).Radius(7).Background(thumb).
			Shadow(0, 2, 1, -1, ui.RGBA(0, 0, 0, .2)).Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, .14)).Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, .12))
		// .Mui-focusVisible: an accent thumb in a 6px white border.
		if focus {
			t.Background(p.accent).Border(6, ui.Hex("#FFFFFF"))
		}
	})
	return b
}

type languageOption struct{ code, label string }

var translationLanguages = []languageOption{{"en", "英语"}, {"zh", "中文"}, {"ja", "日语"}, {"ko", "韩语"}, {"es", "西班牙语"}, {"fr", "法语"}, {"de", "德语"}, {"pt", "葡萄牙语"}, {"it", "意大利语"}, {"ru", "俄语"}, {"ar", "阿拉伯语"}, {"hi", "印地语"}}

func translationTargetsLabel(codes []string) string {
	if len(codes) == 0 {
		return "英语"
	}
	names := make([]string, 0, len(codes))
	for _, code := range codes {
		label := code
		for _, l := range translationLanguages {
			if l.code == code {
				label = l.label
			}
		}
		names = append(names, label)
	}
	return strings.Join(names, ", ")
}

func (a *App) interfaceLanguage(c *ui.Context, p palette) {
	choices := interfaceLanguages()
	if code, changed, _ := languageDropdown(c, p, "interface-language", "界面语言", a.settings.Language, choices, languageDropdownOptions{width: 200, history: a.settings.InterfaceLanguageHistory}); changed {
		a.settings.InterfaceLanguageHistory = append([]string{code}, slices.DeleteFunc(slices.Clone(a.settings.InterfaceLanguageHistory), func(v string) bool { return v == code })...)
		a.settings.Language = code
		_ = a.commitSettings()
	}
}

func interfaceLanguages() []languageChoice {
	choices := make([]languageChoice, 0, 58)
	for _, code := range locale.Supported() {
		choice := languageChoice{Code: code, Native: code, English: code, Chinese: code}
		for _, candidate := range rawLanguageChoices {
			if candidate.Code == code {
				choice = candidate
				break
			}
		}
		switch code {
		case "en":
			choice = languageChoice{Code: code, Native: "English", English: "English", Chinese: "英语"}
		case "es":
			choice = languageChoice{Code: code, Native: "Español", English: "Spanish", Chinese: "西班牙语"}
		case "fr":
			choice = languageChoice{Code: code, Native: "Français", English: "French", Chinese: "法语"}
		}
		choices = append(choices, choice)
	}
	return choices
}
