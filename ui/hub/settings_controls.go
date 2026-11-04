package hub

import (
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

func (a *App) languagePicker(c *ui.Context, p palette) {
	open := a.languageDialog != ""
	title := "界面语言"
	if a.languageDialog == "translation" {
		title = "翻译目标"
	}
	if a.languageDialog == "variants" {
		title = "语言变体"
	}
	smallDialog(c, p, &open, title, 480, func() {
		switch a.languageDialog {
		case "interface":
			for _, l := range []languageOption{{"zh-CN", "简体中文"}, {"en", "English"}} {
				if pillButton(c, p, "interface-"+l.code, l.label, a.settings.Language == l.code).Clicked() {
					a.settings.Language = l.code
					if a.onChange != nil {
						_ = a.commitSettings()
					}
					a.languageDialog = ""
				}
			}
		case "translation":
			hubText(c, "在翻译模式中最多选择3种目标语言进行听写。").FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
			ui.Grid(c).Columns(3).Gap(8).Children(func() {
				for _, l := range translationLanguages {
					selected := false
					for _, v := range a.settings.TranslationTargets {
						selected = selected || v == l.code
					}
					if pillButton(c, p, "target-"+l.code, l.label, selected).Disabled(!selected && len(a.settings.TranslationTargets) >= 3).Clicked() {
						if selected {
							if len(a.settings.TranslationTargets) > 1 {
								values := []string{}
								for _, v := range a.settings.TranslationTargets {
									if v != l.code {
										values = append(values, v)
									}
								}
								a.settings.TranslationTargets = values
							}
						} else {
							a.settings.TranslationTargets = append(a.settings.TranslationTargets, l.code)
						}
						if a.onChange != nil {
							_ = a.commitSettings()
						}
					}
				}
			})
		case "variants":
			for _, group := range []struct {
				name  string
				codes []string
			}{{"English", []string{"en-US", "en-GB", "en-AU", "en-CA"}}, {"中文", []string{"zh-CN", "zh-HK", "zh-TW"}}, {"Español", []string{"es-MX", "es-ES", "es-US"}}, {"Français", []string{"fr-FR", "fr-CA"}}, {"Português", []string{"pt-PT", "pt-BR"}}} {
				row(c, p, group.name, "", func() {
					value := group.codes[0]
					for _, v := range a.settings.PreferredLanguages {
						for _, code := range group.codes {
							if v == code {
								value = v
							}
						}
					}
					pillButton(c, p, "variant-"+group.name, value, false).Menu(func(m *ui.Menu) {
						for _, code := range group.codes {
							if m.Item(localized(c, code)).Checked(value == code).Chosen() {
								values := []string{}
								for _, v := range a.settings.PreferredLanguages {
									if !strings.HasPrefix(v, strings.Split(code, "-")[0]) {
										values = append(values, v)
									}
								}
								a.settings.PreferredLanguages = append(values, code)
								if a.onChange != nil {
									_ = a.commitSettings()
								}
							}
						}
					})
				})
			}
		}
		ui.Row(c).Justify(ui.End).Children(func() {
			if pillButton(c, p, "language-done", "完成", true).Clicked() {
				a.languageDialog = ""
			}
		})
	})
	if !open {
		a.languageDialog = ""
	}
}
