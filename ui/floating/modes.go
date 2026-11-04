package floating

import (
	_ "embed"
	"encoding/json"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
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
	b.translationWidth, b.translationOffset = 0, 0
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
	container := ui.Column(c).Key("mode-indicator").Margin(0, 0, 14, 0).AlignItems(ui.Center)
	var menu ui.Element
	var trigger ui.Element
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
			prefix := strings.TrimSpace(strings.ReplaceAll(ft(c, "floating_bar__alert__translation_mode__translating_to"), "{{LABEL}}", ""))
			labelWidth, _ := c.MeasureText(0, ui.Span{Text: label, Size: 14})
			prefixWidth, _ := c.MeasureText(0, ui.Span{Text: prefix, Size: 14})
			// Rs adds 2px to the measured indicator width before displaying
			// Xn; its flexing trigger receives those two pixels.
			triggerWidth := float32(math.Ceil(float64(labelWidth))) + 42
			triggerLeft := float32(math.Ceil(float64(prefixWidth))) + 17
			width := float32(math.Ceil(float64(prefixWidth))) + triggerWidth + 22
			if b.translationWidth > 0 && b.translationWidth != width {
				b.translationOffset += (b.translationWidth - width) / 2
			}
			b.translationWidth = width
			container.Translate(b.translationOffset, 0).Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(.42, 0, .58, 1)})
			ui.Row(c).Width(width).Height(40).Padding(4, 4, 4, 8).Gap(8).AlignItems(ui.Center).Radius(8).Border(1, alertBorder).Background(alertBackground).
				Shadow(0, 25, 30, 0, ui.RGBA(0, 0, 0, .25)).Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, .15)).
				Draw(func(p *ui.Painter, r ui.Rect) { drawModeGlow(p, r, b.Mode, b.Volume, true) }).Children(func() {
				ui.Text(c, prefix).FontSize(14).FixedLineHeight(16).TextColor(ui.Hex("#e3e3e3"))
				trigger = ui.ButtonBase(c.Key("translation-target")).Width(triggerWidth).Height(30).Padding(6, 8).Radius(6).Border(1, ui.RGBA(119, 119, 119, .25)).Background(ui.RGBA(119, 119, 119, .4)).Gap(8).Label(label)
				trigger.Children(func() {
					ui.Text(c, label).FontSize(14).FixedLineHeight(16).TextColor(longPressForeground)
					ui.Icon(c, languageArrows).Size(14, 14).Shrink(0).TextColor(longPressForeground.Alpha(.7))
				})
				if trigger.Hovered() || trigger.Clicked() {
					b.languageOpen = true
				}
			})
			// Rs anchors the popover to the trigger's bottom + 5px, with
			// left -5px. It overlays the target button; opening never moves it.
			if b.languageOpen {
				menuWidth := triggerWidth + 10
				for _, l := range b.Languages {
					w, _ := c.MeasureText(0, ui.Span{Text: l.Label, Size: 14})
					menuWidth = max(menuWidth, float32(math.Ceil(float64(w)))+28)
				}
				addLabel := ft(c, "hub__settings__language__set_translation_mode__target_language__add_another_language")
				if len(b.Languages) < 3 && b.onAddLanguage != nil {
					w, _ := c.MeasureText(0, ui.Span{Text: addLabel, Size: 14})
					menuWidth = max(menuWidth, float32(math.Ceil(float64(w)))+28)
				}
				menu = ui.Column(c.Key("translation-menu")).Absolute().Left(triggerLeft-5).Bottom(0).Width(menuWidth).Padding(4).Gap(4).Radius(12).Border(1, ui.RGBA(119, 119, 119, .25)).Background(ui.Hex("#272525")).
					Shadow(0, 3, 8, -2, ui.RGBA(17, 17, 17, .06)).Shadow(0, 14, 14, 0, ui.RGBA(17, 17, 17, .03)).Shadow(0, 31, 18, 0, ui.RGBA(17, 17, 17, .02)).Shadow(0, 55, 22, 0, ui.RGBA(0, 0, 0, .01))
				menu.Children(func() {
					if len(b.Languages) < 3 && b.onAddLanguage != nil {
						if b.languageOption(c, addLabel, false).Clicked() {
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
		} else {
			ui.Row(c).Padding(8).Radius(8).Border(1, ui.RGBA(255, 255, 255, .12)).Background(alertBackground).
				Shadow(0, 4, 6, -2, ui.RGBA(17, 17, 17, .03)).Shadow(0, 12, 16, -4, ui.RGBA(17, 17, 17, .10)).Shadow(0, 0, 1, 0, ui.RGBA(17, 17, 17, .5)).
				Draw(func(p *ui.Painter, r ui.Rect) { drawModeGlow(p, r, b.Mode, b.Volume, true) }).Children(func() {
				ui.Text(c, ft(c, "floating_bar__alert__ask_anything__title")).FontSize(14).FixedLineHeight(16).TextColor(longPressForeground)
			})
		}
		if b.ActionError != "" {
			ui.Text(c, b.ActionError).FontSize(12).TextColor(longPressForeground)
		}
	})
	if b.languageOpen && !trigger.Hovered() && !menu.Hovered() {
		b.languageOpen = false
	}
	b.rememberAlert(container, c)
	if b.languageOpen && menu.Bounds().W > 0 {
		b.setAlertRect(unionRect(b.AlertRect(), menu.Bounds()))
	}
}

func unionRect(a, b ui.Rect) ui.Rect {
	x, y := min(a.X, b.X), min(a.Y, b.Y)
	return ui.Rect{X: x, Y: y, W: max(a.X+a.W, b.X+b.W) - x, H: max(a.Y+a.H, b.Y+b.H) - y}
}

// Cs in DOsqn1Op.js, copied rather than approximated with font glyphs.
//
//go:embed language-arrows.svg
var languageArrowSVG []byte
var languageArrows = ui.MustParseSVG(languageArrowSVG)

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
	// SayRel ModeIndicator.tsx falls back to Intl.DisplayNames for base
	// codes saved before the Typeless catalog (e.g. zh, rather than zh-CN).
	// Use CLDR names for that display fallback; keep the saved code intact.
	if tag, err := language.Parse(code); err == nil {
		names := display.English.Languages()
		if lang == "zh-CN" {
			names = display.Chinese.Languages()
		}
		if label := names.Name(tag); label != "" {
			return label
		}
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
