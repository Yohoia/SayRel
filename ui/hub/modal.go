package hub

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

type menuEntry struct {
	menu  Menu
	label string
	icon  string
}

// modalMenu is lf1's list in Typeless order, with SayRel's Providers
// placed after Settings.
var modalMenu = []menuEntry{
	{MenuSettings, "设置", "settings"},
	{MenuProviders, "服务商", "sparkle"},
	{MenuPersonal, "个性化", "personal"},
	{MenuAbout, "关于", "shield"},
	{MenuHelp, "帮助", "help"},
}

// settingsModal is vf1: a 940×652 paper with radius 12 over the scrim,
// the 202-wide menu on fill.container.thin, the section on
// background.topLayer, and a 24×24 close button 12 from the corner.
func (a *App) settingsModal(c *ui.Context, p palette) {
	width, height := c.Size()
	wasOpen := a.modalOpen
	ui.DialogBase(c, &a.modalOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Width(min(modalWidth, width-80)).Height(min(modalHeight, height-80)).MaxWidthPercent(100).MaxHeightPercent(100).
			Radius(modalRadius).Clip().Background(p.backgroundTopLayer)
		panel.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
				a.modalMenu(c, p)
				ui.Scroll(c.Key("modal-body-" + a.menu)).TrackScroll(&a.modalScroll).Grow(1).Children(func() {
					ui.Column(c).Padding(modalBodyPadY, modalBodyPadX).Children(func() {
						a.modalSection(c, p)
					})
				})
			})
			closeBtn := ui.ButtonBase(c.Key("modal-close")).Absolute().Top(modalCloseInset).Right(modalCloseInset).
				Size(modalCloseSize, modalCloseSize).Radius(iconButtonRadius).Center().Label(localized(c, "关闭"))
			if closeBtn.Hovered() {
				closeBtn.Background(p.fillHover)
			}
			closeBtn.Children(func() {
				ui.Icon(c, referenceIcons["close"]).Size(iconSize, iconSize).TextColor(p.textSecondary)
			})
			if closeBtn.Clicked() {
				a.modalOpen = false
			}
		})
	})
	if wasOpen && !a.modalOpen {
		a.closeModal()
	}
}

// closeModal stops anything a section started while it was showing.
func (a *App) closeModal() {
	a.micDialog = false
	a.languageDialog = ""
	if a.micTesting {
		a.toggleMicTest()
	}
	if a.shortcutCapturing {
		a.cancelShortcutCapture()
	}
}

func (a *App) modalMenu(c *ui.Context, p palette) {
	ui.Column(c).Width(modalMenuWidth).Shrink(0).Background(p.fillContainerThin).
		Padding(modalMenuPadY, sidebarPadX).Gap(navListGap).Children(func() {
		for _, e := range modalMenu {
			selected := a.menu == e.menu
			row := ui.ButtonBase(c.Key("menu-" + e.menu)).Radius(navRadius).Padding(navPad).Gap(navGap).AlignItems(ui.Center).Justify(ui.Start)
			row.Label(localized(c, e.label)).Selected(selected)
			color := p.textSecondary
			switch {
			case selected:
				row.Background(p.fillSelected)
				color = p.textPrimary
			case row.Hovered():
				row.Background(p.fillHover)
			}
			row.Children(func() {
				ui.Icon(c, referenceIcons[e.icon]).Size(iconSize, iconSize).TextColor(color)
				hubText(c, e.label).FontSize(navFont).FixedLineHeight(16).TextColor(color).MaxLines(1)
			})
			if row.Clicked() && !selected {
				a.closeModal()
				a.menu = e.menu
				a.modalScroll = ui.ScrollState{}
			}
		}
	})
}

func (a *App) modalSection(c *ui.Context, p palette) {
	switch a.menu {
	case MenuSettings:
		a.settingsSection(c, p)
	case MenuProviders:
		a.providersSection(c, p)
	case MenuAbout:
		a.aboutSection(c, p)
	case MenuAccount:
		a.settingsSection(c, p)
	case MenuPersonal:
		a.personalSection(c, p)
	case MenuHelp:
		a.helpSection(c, p)
	}
}

// sectionPage lays out a modal section like sf1: the 24/32 weight-500
// title, then groups 40 apart (the title's -12 margin leaves 28 below it).
func (a *App) sectionPage(c *ui.Context, p palette, title string, body func()) {
	ui.Column(c).Gap(sectionGap).Children(func() {
		hubText(c, title).FontSize(modalTitleSize).FixedLineHeight(modalTitleLine).FontWeight(500).
			TextColor(p.textPrimary).Margin(0, 0, -12, 0)
		body()
	})
}

// group is one Na header followed by its rows.
func group(c *ui.Context, p palette, icon, title string, rows func()) {
	ui.Column(c).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(0, 0, sectionHeaderPadB, 0).Margin(0, 0, sectionHeaderMarB, 0).
			BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin).Children(func() {
			if svg := referenceIcons[icon]; svg != nil {
				ui.Icon(c, svg).Size(18, 18).TextColor(p.textTertiary)
			}
			hubText(c, title).FontSize(sectionHeaderSize).FixedLineHeight(24).FontWeight(500).TextColor(p.textTertiary)
		})
		rows()
	})
}

// row is P5: py 9, gap 8; a title (14/20 weight 500 primary) over an
// optional description (14/20 weight 400 tertiary), the control on the
// right.
func row(c *ui.Context, p palette, title, description string, control func()) {
	ui.Row(c).Padding(rowPadY, 0).Gap(rowGap).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Basis(0).Gap(rowTextGap).Children(func() {
			hubText(c, title).FontSize(rowTextSize).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
			if description != "" {
				hubText(c, description).FontSize(rowTextSize).FixedLineHeight(20).FontWeight(400).TextColor(p.textTertiary).Wrap()
			}
		})
		if control != nil {
			ui.Row(c).Shrink(0).Children(control)
		}
	})
}

// switchRow is a row whose control is a switch bound to *on.
func (a *App) switchRow(c *ui.Context, p palette, key, title, description string, on *bool, changed *bool) {
	row(c, p, title, description, func() {
		if typelessSwitch(c, p, "sw-"+key, title, on).Changed() {
			*changed = true
		}
	})
}

func (a *App) settingsSection(c *ui.Context, p palette) {
	if a.settingsError != "" {
		hubText(c, a.settingsError).FontSize(14).TextColor(c.Theme().Danger).Wrap()
	}
	changed := false
	a.sectionPage(c, p, "设置", func() {
		group(c, p, "hotkeys", "快捷键", func() {
			a.shortcutSetting(c, p, "dictate", "语音输入", "按下开始和停止语音输入。", a.settings.DictationShortcut)
			a.shortcutSetting(c, p, "translate", "翻译", "按下开始和停止翻译。", a.settings.TranslationShortcut)
			a.shortcutSetting(c, p, "ask", "随便问", "按下开始和停止随便提问。", a.settings.AskAnythingShortcut)
		})
		group(c, p, "language", "语言", func() {
			row(c, p, "界面语言", "选择用户界面使用的语言。", func() {
				label := "简体中文"
				if a.settings.Language == "en" {
					label = "English"
				}
				if pillButton(c, p, "interface-language", label, false).Clicked() {
					a.languageDialog = "interface"
				}
			})
			row(c, p, "翻译目标", "在翻译模式中最多选择3种目标语言进行听写。", func() {
				label := translationTargetsLabel(a.settings.TranslationTargets)
				if pillButton(c, p, "translation-targets", label, false).Clicked() {
					a.languageDialog = "translation"
				}
			})
			row(c, p, "语言变体", "选择您首选的语言变体，以获得最佳体验。", func() {
				if pillButton(c, p, "language-variants", "选择语言变体", false).Clicked() {
					a.languageDialog = "variants"
				}
			})
		})
		group(c, p, "mic", "音频", func() {
			row(c, p, "麦克风", "选择您首选的麦克风，以便SayRel捕捉您的声音。", func() {
				b := ui.ButtonBase(c.Key("microphone-picker")).Width(198).Height(40).Padding(4, 8).Gap(4).Radius(10).Border(1, ui.RGBA(119, 119, 119, 0.3)).Label(localized(c, "选择麦克风"))
				b.Children(func() {
					hubText(c, a.selectedMicLabel()).Grow(1).Basis(0).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary).MaxLines(1)
					ui.Icon(c, referenceIcons["chevron-down"]).Size(16, 16).TextColor(p.textSecondary)
				})
				if b.Clicked() {
					a.micDialog = true
					if !a.micTesting {
						a.toggleMicTest()
					}
				}
			})
			a.switchRow(c, p, "sound", "交互声音", "为开始/停止等关键操作播放声音。", &a.settings.PlaySoundOnRecord, &changed)
			a.switchRow(c, p, "mute", "语音输入时静音", "在语音输入时自动静音其他活动音频。", &a.settings.MuteWhileDictating, &changed)
		})
		group(c, p, "system", "常规", func() {
			row(c, p, "外观", "选择明亮模式或黑暗模式。", func() {
				values := []string{AppearanceSystem, AppearanceLight, AppearanceDark}
				labels := []string{"系统", "明亮", "黑暗"}
				index := 0
				for i, v := range values {
					if a.settings.Appearance == v {
						index = i
					}
				}
				pillButton(c, p, "appearance-picker", labels[index], false).Width(160).Menu(func(m *ui.Menu) {
					for i, label := range labels {
						if m.Item(localized(c, label)).Checked(i == index).Chosen() {
							a.settings.Appearance = values[i]
							if a.onChange != nil {
								_ = a.commitSettings()
							}
						}
					}
				})
			})
			a.switchRow(c, p, "login", "登录时启动应用", "当您的计算机启动时自动打开SayRel。", &a.settings.LaunchAtLogin, &changed)
			a.switchRow(c, p, "dock", "在Dock中显示应用", "在您的Mac Dock中显示SayRel以便快速访问。", &a.settings.ShowInDock, &changed)
		})

	})
	if changed && a.onChange != nil {
		_ = a.commitSettings()
	}
}

func (a *App) accessibilityRow(c *ui.Context, p palette) {
	row(c, p, "辅助功能权限", "", func() {
		if a.settings.Accessibility || a.onGrantAccessibility == nil {
			hubText(c, permissionLabel(a.settings.Accessibility)).FontSize(rowTextSize).TextColor(p.textTertiary)
			return
		}
		if ui.Button(c.Key("grant-ax"), "打开系统设置授权").Clicked() {
			a.onGrantAccessibility()
		}
	})
}

// shortcutRow shows the dictation shortcut with a record action.
func (a *App) shortcutRow(c *ui.Context, p palette) {
	value := a.settings.DictationShortcut
	if a.shortcutCapturing {
		value = "按下快捷键…"
	}
	row(c, p, "语音听写", value, func() {
		if a.shortcutCapturing {
			if ui.Button(c.Key("shortcut-cancel"), "取消").Clicked() {
				a.cancelShortcutCapture()
			}
		} else if ui.Button(c.Key("shortcut-record"), "录制").Clicked() {
			a.startShortcutCapture()
		}
	})
}

// micTestRow shows a live input-level meter while the user tests the
// selected microphone.
func (a *App) micTestRow(c *ui.Context, p palette) {
	row(c, p, "输入电平", "", func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			if a.micTesting {
				ui.Meter(c, inputMeterLevel(a.micLevel), 0, 1, nil).Width(160)
			}
			label := "测试麦克风"
			if a.micTesting {
				label = "停止测试"
			}
			if ui.Button(c.Key("mic-test"), label).Clicked() {
				a.toggleMicTest()
			}
		})
	})
}

// micOption renders one selectable microphone row.
func (a *App) micOption(c *ui.Context, p palette, id, label, hint string) {
	selected := a.settings.MicDevice == id
	b := ui.ButtonBase(c.Key("mic-"+id)).Radius(navRadius).Padding(rowPadY, 10).AlignItems(ui.Center).Gap(rowGap)
	b.Label(localized(c, label)).Selected(selected)
	switch {
	case selected:
		b.Background(p.fillSelected)
	case b.Hovered():
		b.Background(p.fillHover)
	}
	b.Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			hubText(c, label).FontSize(rowTextSize).FixedLineHeight(20).TextColor(p.textPrimary)
			if hint != "" {
				hubText(c, hint).FontSize(12).TextColor(p.textTertiary)
			}
		})
		if selected {
			ui.Icon(c, referenceIcons["check"]).Size(iconSize, iconSize).TextColor(p.textPrimary)
		}
	})
	if b.Clicked() && !selected {
		a.settings.MicDevice = id
		if err := a.commitSettings(); err == nil && a.micTesting && a.onMicTestToggle != nil {
			a.toggleMicTest()
			a.toggleMicTest()
		}
	}
}

// inputMeterLevel maps the native RMS level (0..1) to a dB-normalized value
// that makes quiet input and speech visible on the meter.
func inputMeterLevel(level float32) float64 {
	if level <= 0 {
		return 0
	}
	db := 20 * math.Log10(float64(level))
	const floor = -60.0
	normalized := (db - floor) / -floor
	return math.Max(0, math.Min(1, normalized))
}

func (a *App) startShortcutCapture() {
	a.shortcutCapturing = true
	if a.onStartShortcutCapture != nil {
		a.onStartShortcutCapture()
	}
}

func (a *App) cancelShortcutCapture() {
	a.shortcutCapturing = false
	if a.onCancelShortcutCapture != nil {
		a.onCancelShortcutCapture()
	}
}

func (a *App) toggleMicTest() {
	enable := !a.micTesting
	if a.onMicTestToggle != nil {
		if err := a.onMicTestToggle(enable, a.settings.MicDevice); err != nil {
			a.micTesting = false
			a.micError = "无法启动麦克风，请检查系统权限和设备连接。"
			a.stopMicTicker()
			return
		}
	}
	a.micError = ""
	a.micTesting = enable
	if enable {
		a.startMicTicker()
	} else {
		a.stopMicTicker()
	}
}
func (a *App) startMicTicker() {
	a.stopMicTicker()
	ticker := time.NewTicker(60 * time.Millisecond)
	done := make(chan struct{})
	a.micTicker = ticker
	a.micTickerDone = done
	go func() {
		for {
			select {
			case <-ticker.C:
				if a.win != nil {
					a.win.Invalidate()
				}
			case <-done:
				return
			}
		}
	}()
}
func (a *App) stopMicTicker() {
	if a.micTicker != nil {
		a.micTicker.Stop()
		a.micTicker = nil
	}
	if a.micTickerDone != nil {
		close(a.micTickerDone)
		a.micTickerDone = nil
	}
	a.micLevel = 0
}

func permissionLabel(v bool) string {
	if v {
		return "已授权"
	}
	return "未授权"
}

// appearanceIndex maps an appearance mode to its segmented-control slot.
func appearanceIndex(mode string) int {
	switch mode {
	case AppearanceLight:
		return 0
	case AppearanceDark:
		return 1
	default:
		return 2
	}
}

// appearanceFromIndex maps the segmented control's selection back to a mode.
func appearanceFromIndex(i int) string {
	switch i {
	case 0:
		return AppearanceLight
	case 1:
		return AppearanceDark
	default:
		return AppearanceSystem
	}
}

// autoMicLabel mirrors the original "Auto-detect (default name)" label.
func autoMicLabel(s SettingsView) string {
	if s.MicDefaultLabel != "" {
		return "自动检测 (" + s.MicDefaultLabel + ")"
	}
	return "自动检测"
}

func transportLabel(transport string) string {
	switch transport {
	case "builtin":
		return "推荐 · 内置麦克风"
	case "bluetooth":
		return "蓝牙麦克风"
	case "usb", "aggregate", "virtual", "other":
		return "外置麦克风"
	default:
		return ""
	}
}
