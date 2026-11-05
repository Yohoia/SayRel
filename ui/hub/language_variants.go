package hub

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
)

// languageVariantsButton is Qx1 (DgIickWL.mjs:160528): an outlined 32px
// pill on border.alert.
func (a *App) languageVariantsButton(c *ui.Context, p palette) {
	b := ui.ButtonBase(c.Key("language-variants")).Height(32).Padding(5, 15).Radius(999).Border(1, p.borderAlert).
		Background(ui.Transparent).Label(localized(c, "选择语言变体"))
	if b.Hovered() {
		b.Background(p.fillHover)
	}
	b.Children(func() {
		hubText(c, "选择语言变体").FontSize(14).FixedLineHeight(20).TextColor(p.textPrimary).SingleLine()
	})
	if b.Clicked() {
		a.languageDialog = "variants"
	}
}

// variantGroups are Kx1's five rows in order.
var variantGroups = []struct{ name, base string }{{"英语", "en"}, {"中文", "zh"}, {"西班牙语", "es"}, {"法语", "fr"}, {"葡萄牙语", "pt"}}

// languageVariantsDialog is Kx1 (DgIickWL.mjs:160300-160520) over dn: 448
// wide, at most the window less 88, the header ruled off below with its
// description clamped to four lines, then one bordered row a language and
// "What about other languages?".
func (a *App) languageVariantsDialog(c *ui.Context, p palette) {
	wasOpen := a.languageDialog == "variants"
	open := wasOpen
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .5))
		_, height := c.Size()
		panel.Column().Width(448).MaxWidthPercent(90).MaxHeight(min(height-88, height*.95)).Radius(16).Clip().Background(p.backgroundTopLayer).
			Shadow(0, 11, 15, -7, ui.RGBA(0, 0, 0, .2)).Shadow(0, 24, 38, 3, ui.RGBA(0, 0, 0, .14)).Shadow(0, 9, 46, 8, ui.RGBA(0, 0, 0, .12))
		panel.Children(func() {
			ui.Column(c).Shrink(0).Padding(24, 24, 16, 24).Gap(4).BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin).Children(func() {
				hubText(c, "语言变体").Padding(0, 24, 0, 0).FontSize(18).FixedLineHeight(28).FontWeight(590).TextColor(p.textPrimary)
				hubText(c, "选择您在听写中使用的每种语言的首选变体（例如，美国英语或英国英语），以确保使用 SayRel 时获得最佳体验。").
					FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).MaxLines(4)
			})
			scroll(c.Key("variant-list")).Shrink(1).Children(func() {
				ui.Column(c).Padding(16, 24, 24, 24).Gap(24).Children(func() {
					a.languageVariantsPicker(c, p)
					a.otherLanguagesNote(c, p)
					if a.settingsError != "" {
						hubText(c, a.settingsError).FontSize(13).TextColor(p.errorMain).Wrap()
					}
				})
			})
			close := ui.ButtonBase(c.Key("close-language-settings")).Absolute().Top(8).Right(8).Size(26, 26).Radius(13).Center().
				Label(localized(c, "关闭语言设置"))
			if close.Hovered() {
				close.Background(p.fillHover)
			}
			close.Children(func() { ui.Icon(c, referenceIcons["shortcut-clear"]).Size(16, 16).TextColor(p.textSecondary) })
			if close.Clicked() {
				open = false
			}
		})
	})
	if wasOpen && !open {
		a.languageDialog = ""
	}
}

// languageVariantsPicker lists Kx1's rows: px 16 py 12, thin border,
// radius 8, the language 14/16 tertiary and its variant dropdown.
func (a *App) languageVariantsPicker(c *ui.Context, p palette) {
	for _, group := range variantGroups {
		var options []languageOption
		for _, choice := range rawLanguageChoices {
			if choice.Base == group.base {
				options = append(options, languageOption{choice.Code, languageLabel(c, choice.Code)})
			}
		}
		if len(options) == 0 {
			continue
		}
		value := options[0].code
		for _, code := range a.settings.PreferredLanguages {
			if strings.Split(code, "-")[0] == group.base {
				value = code
			}
		}
		ui.Row(c.Key("variant-row-"+group.base)).Padding(12, 16).Radius(8).Border(1, p.borderThin).Gap(16).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			hubText(c, group.name).FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary)
			if code, changed := variantDropdown(c, p, "variant-"+group.base, localized(c, group.name), value, options); changed {
				values := slices.DeleteFunc(slices.Clone(a.settings.PreferredLanguages), func(value string) bool { return strings.Split(value, "-")[0] == group.base })
				a.settings.PreferredLanguages = append(values, code)
				_ = a.commitSettings()
			}
		})
	}
}

// otherLanguagesNote is Kx1's last row: 12/14 tertiary over a 2-on, 4-off
// dashed underline, with the explanation as its tooltip.
func (a *App) otherLanguagesNote(c *ui.Context, p palette) {
	dash := ui.RGBA(17, 17, 17, .25)
	if c.Theme().Dark {
		dash = ui.RGBA(242, 241, 240, .35)
	}
	ui.Column(c.Key("other-languages")).AlignSelf(ui.Start).Tooltip(localized(c, "仅提供英语、中文、西班牙语、法语和葡萄牙语变体。所有其他语言使用标准变体。")).
		Children(func() {
			hubText(c, "其他语言怎么办？").FontSize(12).FixedLineHeight(14).TextColor(p.textTertiary)
			ui.Box(c).FillWidth().Height(1).Draw(func(pt *ui.Painter, r ui.Rect) {
				for x := float32(0); x < r.W; x += 6 {
					pt.Fill(ui.Rect{X: r.X + x, Y: r.Y, W: min(2, r.W-x), H: 1}, dash, 0)
				}
			})
		})
}
