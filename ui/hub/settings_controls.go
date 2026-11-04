package hub

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func typelessSwitch(c *ui.Context, p palette, key, label string, on *bool) ui.Element {
	b := ui.SwitchBase(c.Key(key), on).Size(30, 18).Radius(9).Label(localized(c, label))
	track := ui.RGBA(119, 119, 119, 0.3)
	if *on {
		track = accentLight
		if c.Theme().Dark {
			track = accentDark
		}
	}
	b.Background(track)
	position := b.AnimateTo("thumb", 12*boolOpacity(*on), ui.Animation{Duration: 300 * time.Millisecond})
	b.Children(func() {
		ui.Box(c).Absolute().Left(2+position).Top(2).Size(14, 14).Radius(7).Background(ui.Hex("#FFFFFF"))
	})
	return b
}

func (a *App) shortcutSetting(c *ui.Context, p palette, key, title, description, accelerator string) {
	row(c, p, title, description, func() {
		ui.Column(c).Width(200).AlignItems(ui.End).Gap(6).Children(func() {
			b := ui.ButtonBase(c.Key("shortcut-"+key)).MinHeight(40).Padding(6, 8).Gap(6).Radius(10).Background(p.fillContainerThin).Label("修改" + title + "快捷键")
			b.Children(func() {
				if a.shortcutCapturing && a.shortcutTarget == key {
					hubText(c, "按下快捷键…").FontSize(14).TextColor(p.textSecondary)
					return
				}
				for _, part := range strings.Split(accelerator, "+") {
					ui.Box(c).MinWidth(24).Height(24).Padding(0, 4).Radius(6).Border(1, ui.RGBA(119, 119, 119, 0.3)).Background(p.backgroundTopLayer).Center().Children(func() {
						hubText(c, homeKeyLabel(part)).FontSize(14).FixedLineHeight(22).FontWeight(600).TextColor(p.textPrimary)
					})
				}
			})
			if b.Clicked() {
				a.cancelShortcutCapture()
				a.shortcutTarget = key
				a.startShortcutCapture()
			}
			if a.shortcutCapturing && a.shortcutTarget == key {
				if pillButton(c, p, "cancel-shortcut-"+key, "取消", false).Clicked() {
					a.cancelShortcutCapture()
				}
			}
		})
	})
}

func (a *App) selectedMicLabel() string {
	if a.settings.MicDevice == "" {
		return autoMicLabel(a.settings)
	}
	for _, d := range a.settings.MicDevices {
		if d.ID == a.settings.MicDevice {
			return d.Label
		}
	}
	return autoMicLabel(a.settings)
}

func (a *App) microphoneDialog(c *ui.Context, p palette) {
	wasOpen := a.micDialog
	smallDialog(c, p, &a.micDialog, "麦克风", 560, func() {
		hubText(c, "选择能捕捉到您声音的麦克风。如果指示条没有移动，请尝试其他麦克风。").FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
		ui.Column(c).Gap(4).Children(func() {
			a.micOption(c, p, "", autoMicLabel(a.settings), "使用系统默认麦克风")
			for _, d := range a.settings.MicDevices {
				a.micOption(c, p, d.ID, d.Label, transportLabel(d.Transport))
			}
		})
		if a.micError != "" {
			hubText(c, a.micError).FontSize(14).FixedLineHeight(20).TextColor(c.Theme().Danger).Wrap()
		}
		ui.Meter(c, inputMeterLevel(a.micLevel), 0, 1, nil).Height(6)
		ui.Row(c).Justify(ui.End).Children(func() {
			if pillButton(c, p, "microphone-save", "保存", true).Clicked() {
				a.micDialog = false
			}
		})
	})
	if wasOpen && !a.micDialog && a.micTesting {
		a.toggleMicTest()
	}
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
	choices := []languageChoice{{Code: "en", Native: "English", English: "English", Chinese: "英语"}}
	for _, choice := range languageChoices {
		if choice.Code == "zh-CN" {
			choices = append(choices, choice)
		}
	}
	if code, changed, _ := languageDropdown(c, p, "interface-language", "界面语言", a.settings.Language, choices, 200, false, nil); changed {
		a.settings.Language = code
		_ = a.commitSettings()
	}
}

func (a *App) languagePicker(c *ui.Context, p palette) {
	open := a.languageDialog == "translation" || a.languageDialog == "variants"
	title, description := "翻译目标", "在翻译模式中最多选择3种目标语言进行听写。"
	if a.languageDialog == "variants" {
		title = "语言变体"
		description = "选择您在听写中使用的每种语言的首选变体（例如，美国英语或英国英语），以确保使用 SayRel 时获得最佳体验。"
	}
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Column().Width(448).MaxWidthPercent(90).MaxHeightPercent(90).Padding(24).Radius(12).Background(p.backgroundTopLayer).Gap(16)
		panel.Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				hubText(c, title).Grow(1).Basis(0).FontSize(18).FixedLineHeight(28).FontWeight(590).TextColor(p.textPrimary)
				if compactIcon(c, p, "close-language-settings", "关闭语言设置", "close").Size(26, 26).Clicked() {
					open = false
				}
			})
			hubText(c, description).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).Wrap()
			if a.languageDialog == "translation" {
				a.translationTargetPicker(c, p)
			} else {
				scroll(c.Key("variant-list")).Shrink(1).Children(func() { ui.Column(c).Gap(24).Children(func() { a.languageVariantsPicker(c, p) }) })
			}
			if a.settingsError != "" {
				hubText(c, a.settingsError).FontSize(13).TextColor(c.Theme().Danger).Wrap()
			}
		})
	})
	if !open {
		a.languageDialog = ""
		a.addingTranslationTarget = false
	}
}

type translationLanguageDrag struct{ Code string }

// Kt/pn: selected rows, removal/reordering, then a searchable add dropdown.
func (a *App) translationTargetPicker(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Radius(12).Border(1, p.borderThin).Children(func() {
		for i, code := range slices.Clone(a.settings.TranslationTargets) {
			row := ui.Row(c.Key("target-"+code)).Height(40).Padding(4, 4, 4, 16).Gap(8).AlignItems(ui.Center).Drag(translationLanguageDrag{code})
			if i > 0 {
				row.BorderWidth(1, 0, 0, 0).BorderColor(p.borderThin)
			}
			if row.Hovered() {
				row.Background(p.fillHover)
			}
			row.Children(func() {
				ui.Icon(c, languageDragIcon).Size(12, 12).TextColor(p.textTertiary)
				hubText(c, languageLabel(c, code)).Grow(1).Basis(0).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).SingleLine()
				if len(a.settings.TranslationTargets) > 1 {
					if compactIcon(c, p, "remove-target-"+code, "删除 "+languageLabel(c, code), "trash").Size(28, 28).Opacity(boolOpacity(row.Hovered())).Disabled(!row.Hovered()).Clicked() {
						a.removeTranslationTarget(code)
					}
				}
			})
			if item, ok := ui.Drop[translationLanguageDrag](row); ok {
				a.reorderTranslationTarget(item.Code, code)
			}
		}
		if !a.addingTranslationTarget {
			b := ui.ButtonBase(c.Key("add-translation-target")).FillWidth().MinHeight(40).Padding(8, 16).Justify(ui.Start).BorderWidth(1, 0, 0, 0).BorderColor(p.borderThin).Label(localized(c, "添加另一种语言"))
			b.Disabled(len(a.settings.TranslationTargets) >= 3)
			if b.Hovered() {
				b.Background(p.fillHover)
			}
			color := p.textPrimary
			if len(a.settings.TranslationTargets) >= 3 {
				color = p.textTertiary
			}
			b.Children(func() { hubText(c, "添加另一种语言").FontSize(14).FixedLineHeight(22).TextColor(color) })
			if b.Clicked() {
				a.addingTranslationTarget = true
			}
		}
	})
	if a.addingTranslationTarget && len(a.settings.TranslationTargets) < 3 {
		if code, changed, open := languageDropdown(c, p, "translation-target-search", "翻译目标", "", languageChoices, 400, true, a.settings.TranslationTargets); changed {
			if slices.Contains(a.settings.TranslationTargets, code) {
				a.removeTranslationTarget(code)
			} else {
				a.settings.TranslationTargets = append(a.settings.TranslationTargets, code)
				_ = a.commitSettings()
			}
			a.addingTranslationTarget = false
		} else if !open {
			a.addingTranslationTarget = false
		}
	}
}

func (a *App) removeTranslationTarget(code string) {
	if len(a.settings.TranslationTargets) <= 1 {
		return
	}
	a.settings.TranslationTargets = slices.DeleteFunc(slices.Clone(a.settings.TranslationTargets), func(value string) bool { return value == code })
	_ = a.commitSettings()
}
func (a *App) reorderTranslationTarget(from, to string) {
	values := slices.Clone(a.settings.TranslationTargets)
	i, j := slices.Index(values, from), slices.Index(values, to)
	if i < 0 || j < 0 || i == j {
		return
	}
	values = slices.Delete(values, i, i+1)
	values = slices.Insert(values, j, from)
	a.settings.TranslationTargets = values
	_ = a.commitSettings()
}

// Kx1/O6: the variants modal contains five inline dropdowns.
func (a *App) languageVariantsPicker(c *ui.Context, p palette) {
	for _, group := range []struct{ name, base string }{{"英语", "en"}, {"中文", "zh"}, {"西班牙语", "es"}, {"法语", "fr"}, {"葡萄牙语", "pt"}} {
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
		ui.Row(c).Padding(12, 16).Radius(8).Border(1, p.borderThin).Gap(16).AlignItems(ui.Center).Children(func() {
			hubText(c, group.name).Grow(1).Basis(0).FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary)
			if code, changed := settingDropdown(c, p, "variant-"+group.base, group.name, value, options); changed {
				values := slices.DeleteFunc(slices.Clone(a.settings.PreferredLanguages), func(value string) bool { return strings.Split(value, "-")[0] == group.base })
				a.settings.PreferredLanguages = append(values, code)
				_ = a.commitSettings()
			}
		})
	}
}
