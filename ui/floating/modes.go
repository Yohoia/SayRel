package floating

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Extracted from Typeless's client catalogs; names reflect this application.
//
//go:embed locales.json
var catalogJSON []byte
var catalogs = func() map[string]map[string]string {
	var v map[string]map[string]string
	if err := json.Unmarshal(catalogJSON, &v); err != nil {
		panic(err)
	}
	return v
}()

func ft(c *ui.Context, key string) string {
	lang := "en"
	if strings.HasPrefix(c.Locale(), "zh") {
		lang = "zh-CN"
	}
	return catalogs[lang][key]
}

type Language struct{ Code, Label string }

func (b *Bar) SetLanguages(languages []Language, selected string, choose func(string) error, add func()) {
	b.Languages, b.SelectedLanguage, b.onLanguage, b.onAddLanguage = languages, selected, choose, add
	b.preferLanguage(selected)
	b.languageOpen = false
}

// Rs keeps the saved preferred language first, then renders the menu in
// reverse order so the current target stays closest to its trigger.
func (b *Bar) preferLanguage(code string) {
	ordered := make([]Language, 0, len(b.Languages))
	for _, l := range b.Languages {
		if l.Code == code {
			ordered = append(ordered, l)
		}
	}
	for _, l := range b.Languages {
		if l.Code != code {
			ordered = append(ordered, l)
		}
	}
	b.Languages = ordered
}

func (b *Bar) recordingModeVisible() bool {
	return (b.Mode == "translation" || b.Mode == "ask_anything" || b.Mode == "voice_command") &&
		(b.Status == StatusRecording || b.Status == StatusHandsFree || b.Status == StatusStartingMicrophone)
}

// DOsqn1Op.js Xn/Rs/So: translation target and ask indicators above the bar.
func (b *Bar) modeIndicator(c *ui.Context) {
	container := ui.Column(c).Gap(5).Margin(0, 0, 14, 0).AlignItems(ui.Center)
	container.Children(func() {
		if b.Mode == "translation" {
			if len(b.Languages) == 0 {
				return
			}
			label := b.Languages[0].Label
			for _, l := range b.Languages {
				if l.Code == b.SelectedLanguage {
					label = l.Label
				}
			}
			// The original opens this popover on hover and closes on leaving
			// the trigger/popover union; all hit regions remain click-through outside.
			if b.languageOpen {
				ui.Column(c).MinWidth(180).Padding(4).Gap(4).Radius(12).Border(1, ui.RGBA(119, 119, 119, .25)).Background(ui.Hex("#272525")).Children(func() {
					if len(b.Languages) < 3 && b.onAddLanguage != nil {
						if b.languageOption(c, ft(c, "hub__settings__language__set_translation_mode__target_language__add_another_language"), false).Clicked() {
							b.languageOpen = false
							b.onAddLanguage()
						}
						ui.Box(c).FillWidth().Height(1).Background(ui.RGBA(119, 119, 119, .25))
					}
					for i := len(b.Languages) - 1; i >= 0; i-- {
						l := b.Languages[i]
						if b.languageOption(c, l.Label, l.Code == b.SelectedLanguage).Clicked() {
							if b.onLanguage == nil || b.onLanguage(l.Code) == nil {
								b.SelectedLanguage = l.Code
								b.preferLanguage(l.Code)
								b.languageOpen = false
								b.ActionError = ""
							} else {
								b.ActionError = fl(c, "Could not change the translation language. Please try again.")
							}
						}
					}
				})
			}
			ui.Row(c).Padding(4, 4, 4, 8).Gap(8).AlignItems(ui.Center).Radius(8).Border(1, alertBorder).Background(alertBackground).Draw(func(p *ui.Painter, r ui.Rect) { drawModeGlow(p, r, b.Mode, b.Volume, true) }).Children(func() {
				ui.Text(c, ft(c, "floating_bar__alert__translation_mode__translating_to")).FontSize(14).FixedLineHeight(16).TextColor(ui.Hex("#e3e3e3"))
				button := ui.ButtonBase(c).Padding(6, 8).Radius(6).Border(1, ui.RGBA(119, 119, 119, .25)).Background(ui.RGBA(119, 119, 119, .4)).Gap(8)
				button.Children(func() {
					ui.Text(c, label).FontSize(14).FixedLineHeight(16).TextColor(longPressForeground)
					ui.Text(c, "⌃\n⌄").FontSize(10).FixedLineHeight(7).TextColor(longPressForeground.Alpha(.7))
				})
				if button.Hovered() || button.Clicked() {
					b.languageOpen = true
				}
			})
		} else {
			ui.Row(c).Padding(8).Radius(8).Border(1, ui.RGBA(255, 255, 255, .12)).Background(alertBackground).Draw(func(p *ui.Painter, r ui.Rect) { drawModeGlow(p, r, b.Mode, b.Volume, true) }).Children(func() {
				ui.Text(c, ft(c, "floating_bar__alert__ask_anything__title")).FontSize(14).FixedLineHeight(16).TextColor(longPressForeground)
			})
		}
		if b.ActionError != "" {
			ui.Text(c, b.ActionError).FontSize(12).TextColor(longPressForeground)
		}
	})
	if b.languageOpen && !container.Hovered() {
		b.languageOpen = false
	}
	b.rememberAlert(container, c)
}

func (b *Bar) languageOption(c *ui.Context, label string, selected bool) ui.Element {
	btn := ui.ButtonBase(c).FillWidth().Justify(ui.Start).Padding(6, 8).Radius(8).Border(1, ui.Transparent)
	if selected {
		btn.Background(ui.RGBA(119, 119, 119, .4)).BorderColor(ui.RGBA(119, 119, 119, .25))
	} else if btn.Hovered() {
		btn.Background(ui.RGBA(119, 119, 119, .3))
	}
	btn.Children(func() { ui.Text(c, label).FontSize(14).FixedLineHeight(16).TextColor(longPressForeground) })
	return btn
}

func (b *Bar) rememberAlert(element ui.Element, c *ui.Context) {
	if r := element.Bounds(); r.W > 0 && r.H > 0 {
		b.setAlertRect(r)
	} else {
		c.AnimationFrame()
	}
}

func shortcutCaps(c *ui.Context, shortcut string) {
	if shortcut == "" {
		return
	}
	ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
		for _, key := range strings.Split(shortcut, "+") {
			ui.Box(c).MinWidth(24).Height(24).PaddingX(6).Radius(4).Border(1, ui.RGBA(119, 119, 119, .3)).Background(ui.RGBA(119, 119, 119, .15)).Center().Children(func() { ui.Text(c, key).FontSize(13).TextColor(longPressForeground) })
		}
	})
}

// Original h_ normal mark from CoYl-_RP.js.
//
//go:embed typeless-mark.svg
var markSVG []byte
var markIcon = ui.MustParseSVG(markSVG)

func floatingLogo(c *ui.Context) { ui.Icon(c, markIcon).Size(16, 16).TextColor(longPressForeground) }

func LanguageLabel(locale, code string) string {
	lang := "en"
	if strings.HasPrefix(locale, "zh") {
		lang = "zh-CN"
	}
	key := "language_selector__option__" + strings.ReplaceAll(strings.ToLower(code), "-", "_")
	if label := catalogs[lang][key]; label != "" {
		return label
	}
	return code
}

func fl(c *ui.Context, value string) string {
	if strings.HasPrefix(c.Locale(), "zh") {
		if s := catalogs["zh-CN"][value]; s != "" {
			return s
		}
	}
	return value
}
