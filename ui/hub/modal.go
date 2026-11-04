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
	{MenuAccount, "账户", "user"},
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
	wasOpen := a.modalOpen
	ui.DialogBase(c, &a.modalOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Width(modalWidth).Height(modalHeight).MaxWidthPercent(100).MaxHeightPercent(100).
			Radius(modalRadius).Clip().Background(p.backgroundTopLayer).Margin(40)
		panel.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
				a.modalMenu(c, p)
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Padding(modalBodyPadY, modalBodyPadX).Children(func() {
						a.modalSection(c, p)
					})
				})
			})
			closeBtn := ui.ButtonBase(c.Key("modal-close")).Absolute().Top(modalCloseInset).Right(modalCloseInset).
				Size(modalCloseSize, modalCloseSize).Radius(iconButtonRadius).Center().Label("关闭")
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
			row.Label(e.label).Selected(selected)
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
				ui.Text(c, e.label).FontSize(navFont).FixedLineHeight(16).TextColor(color).MaxLines(1)
			})
			if row.Clicked() && !selected {
				a.closeModal()
				a.menu = e.menu
			}
		}
	})
}

func (a *App) modalSection(c *ui.Context, p palette) {
	switch a.menu {
	case MenuSettings:
		a.settingsSection(c, p)
	case MenuProviders:
		a.sectionPage(c, p, "服务商", func() { placeholder(c, p, "服务商管理待接入。") })
	case MenuAbout:
		a.aboutSection(c, p)
	case MenuAccount:
		a.sectionPage(c, p, "账户", func() { placeholder(c, p, "SayRel 不需要登录账户。") })
	case MenuPersonal:
		a.sectionPage(c, p, "个性化", func() { placeholder(c, p, "个性化待接入。") })
	case MenuHelp:
		a.sectionPage(c, p, "帮助", func() { placeholder(c, p, "帮助待接入。") })
	}
}

// sectionPage lays out a modal section like sf1: the 24/32 weight-500
// title, then groups 40 apart (the title's -12 margin leaves 28 below it).
func (a *App) sectionPage(c *ui.Context, p palette, title string, body func()) {
	ui.Column(c).Gap(sectionGap).Children(func() {
		ui.Text(c, title).FontSize(modalTitleSize).FixedLineHeight(modalTitleLine).FontWeight(500).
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
				ui.Icon(c, svg).Size(iconSize, iconSize).TextColor(p.textTertiary)
			}
			ui.Text(c, title).FontSize(sectionHeaderSize).FixedLineHeight(24).FontWeight(500).TextColor(p.textTertiary)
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
			ui.Text(c, title).FontSize(rowTextSize).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
			if description != "" {
				ui.Text(c, description).FontSize(rowTextSize).FixedLineHeight(20).FontWeight(400).TextColor(p.textTertiary).Wrap()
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
		if ui.Switch(c.Key("sw-"+key), on).Label(title).Changed() {
			*changed = true
		}
	})
}

func (a *App) settingsSection(c *ui.Context, p palette) {
	changed := false
	a.sectionPage(c, p, "设置", func() {
		group(c, p, "bolt", "快捷键", func() {
			a.shortcutRow(c, p)
		})
		group(c, p, "settings", "常规", func() {
			row(c, p, "外观", "", func() {
				appearance := appearanceIndex(a.settings.Appearance)
				if ui.Segmented(c, &appearance, "浅色", "深色", "跟随系统").Changed() {
					a.settings.Appearance = appearanceFromIndex(appearance)
					changed = true
				}
			})
			a.switchRow(c, p, "login", "开机启动", "", &a.settings.LaunchAtLogin, &changed)
		})
		group(c, p, "mic", "音频", func() {
			a.micOption(c, p, "", autoMicLabel(a.settings), "使用系统默认麦克风")
			for _, d := range a.settings.MicDevices {
				a.micOption(c, p, d.ID, d.Label, transportLabel(d.Transport))
			}
			a.micTestRow(c, p)
			a.switchRow(c, p, "mute", "听写时静音", "", &a.settings.MuteWhileDictating, &changed)
		})
		group(c, p, "sparkle", "听写", func() {
			a.switchRow(c, p, "ptt", "按住说话", "", &a.settings.PushToTalk, &changed)
			a.switchRow(c, p, "live", "实时转写", "", &a.settings.ShowLiveTranscript, &changed)
			a.switchRow(c, p, "punct", "自动标点", "", &a.settings.AutoPunctuation, &changed)
			a.switchRow(c, p, "space", "插入后加空格", "", &a.settings.AddTrailingSpace, &changed)
		})
		group(c, p, "shield", "隐私与存储", func() {
			a.switchRow(c, p, "history", "保存历史记录", "", &a.settings.HistoryEnabled, &changed)
			a.switchRow(c, p, "context", "发送前台应用上下文", "", &a.settings.SendFocusedAppContext, &changed)
			a.switchRow(c, p, "learn", "词典学习", "", &a.settings.DictionaryLearning, &changed)
			a.switchRow(c, p, "audio", "保存音频", "", &a.settings.SaveAudio, &changed)
		})
		group(c, p, "shield", "权限", func() {
			row(c, p, "麦克风权限", "", func() {
				ui.Text(c, permissionLabel(a.settings.MicPermission)).FontSize(rowTextSize).TextColor(p.textTertiary)
			})
			a.accessibilityRow(c, p)
		})
	})
	if changed && a.onChange != nil {
		a.onChange(a.settings)
	}
}

func (a *App) accessibilityRow(c *ui.Context, p palette) {
	row(c, p, "辅助功能权限", "", func() {
		if a.settings.Accessibility || a.onGrantAccessibility == nil {
			ui.Text(c, permissionLabel(a.settings.Accessibility)).FontSize(rowTextSize).TextColor(p.textTertiary)
			return
		}
		if ui.Button(c.Key("grant-ax"), "打开系统设置授权").Clicked() {
			a.onGrantAccessibility()
		}
	})
}

func (a *App) aboutSection(c *ui.Context, p palette) {
	a.sectionPage(c, p, "关于", func() {
		ui.Column(c).Children(func() {
			row(c, p, "SayRel", "Go + mygo 重写版，功能对齐原版 SayRel，样式对齐 Typeless。", nil)
			a.accessibilityRow(c, p)
			if a.onQuit != nil {
				row(c, p, "退出 SayRel", "", func() {
					if ui.Button(c.Key("quit"), "退出").Clicked() {
						a.onQuit()
					}
				})
			}
		})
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
	b.Label(label).Selected(selected)
	switch {
	case selected:
		b.Background(p.fillSelected)
	case b.Hovered():
		b.Background(p.fillHover)
	}
	b.Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, label).FontSize(rowTextSize).FixedLineHeight(20).TextColor(p.textPrimary)
			if hint != "" {
				ui.Text(c, hint).FontSize(12).TextColor(p.textTertiary)
			}
		})
		if selected {
			ui.Icon(c, referenceIcons["check"]).Size(iconSize, iconSize).TextColor(p.textPrimary)
		}
	})
	if b.Clicked() && !selected {
		a.settings.MicDevice = id
		if a.onChange != nil {
			a.onChange(a.settings)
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
	a.micTesting = !a.micTesting
	if a.onMicTestToggle != nil {
		a.onMicTestToggle(a.micTesting, a.settings.MicDevice)
	}
	if a.micTesting {
		a.startMicTicker()
	} else {
		a.stopMicTicker()
	}
}

func (a *App) startMicTicker() {
	a.stopMicTicker()
	ticker := time.NewTicker(60 * time.Millisecond)
	a.micTicker = ticker
	go func() {
		for range ticker.C {
			if a.micLevelFn != nil {
				a.micLevel = a.micLevelFn()
			}
			if a.win != nil {
				a.win.Invalidate()
			}
		}
	}()
}

func (a *App) stopMicTicker() {
	if a.micTicker != nil {
		a.micTicker.Stop()
		a.micTicker = nil
	}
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
