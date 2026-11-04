// Package hub renders SayRel's main window: a sidebar-navigated set of pages
// for the dashboard, providers, history, dictionary, settings and about.
// The layout mirrors the original SayRel hub window (src/main/windows/hub.ts
// and src/renderer/hub/App.tsx), while the palette follows Typeless via
// Theme in theme.go.
package hub

import (
	"math"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Route is a page of the hub. It is a string so ui.Sidebar can write the
// selected item straight into App.route.
type Route = string

const (
	RouteHome       Route = "home"
	RouteProviders  Route = "providers"
	RouteHistory    Route = "history"
	RouteDictionary Route = "dictionary"
	RouteSettings   Route = "settings"
	RouteAbout      Route = "about"
)

const (
	titleBarHeight = 52
	sidebarWidth   = 220
)

// Appearance values mirror settings.ColorMode. The hub keeps them as
// strings so it stays free of the settings package.
const (
	AppearanceLight  = "light"
	AppearanceDark   = "dark"
	AppearanceSystem = "system"
)

// SettingsView is the slice of real settings the Settings page renders.
// main.go fills it from settings.Store.Get() and the native permission
// checks, keeping this package free of the native layer.
type SettingsView struct {
	Appearance            string
	DictationShortcut     string
	MicDevice             string
	MicDevices            []MicDevice
	MicDefaultLabel       string
	PushToTalk            bool
	ShowLiveTranscript    bool
	AutoPunctuation       bool
	AddTrailingSpace      bool
	MuteWhileDictating    bool
	DictionaryLearning    bool
	SaveAudio             bool
	HistoryEnabled        bool
	SendFocusedAppContext bool
	LaunchAtLogin         bool
	MicPermission         bool
	Accessibility         bool
}

// MicDevice is one CoreAudio input device, from the native device list.
type MicDevice struct {
	ID        string
	Label     string
	Transport string
	Default   bool
}

// App is the state the hub window shows.
type App struct {
	route                   Route
	win                     *mygo.Window
	settings                SettingsView
	onGrantAccessibility    func()
	onQuit                  func()
	onChange                func(SettingsView)
	onStartShortcutCapture  func()
	onCancelShortcutCapture func()
	onMicTestToggle         func(enable bool, device string)
	micLevelFn              func() float32
	shortcutCapturing       bool
	micTesting              bool
	micLevel                float32
	micTicker               *time.Ticker
}

// NewApp returns a hub state on its home page.
func NewApp() *App {
	return &App{route: RouteHome}
}

// SetWindow stores the window that Show/Hide/Focus operate on.
func (a *App) SetWindow(w *mygo.Window) { a.win = w }

// SetSettings refreshes the settings snapshot shown on the Settings page.
func (a *App) SetSettings(s SettingsView) { a.settings = s }

// SetOnGrantAccessibility wires the About page's permission action.
func (a *App) SetOnGrantAccessibility(fn func()) { a.onGrantAccessibility = fn }

// SetOnQuit wires the About page's quit action.
func (a *App) SetOnQuit(fn func()) { a.onQuit = fn }

// SetOnChange is called with the edited settings whenever the Settings page
// changes a value, so main.go can persist and apply it.
func (a *App) SetOnChange(fn func(SettingsView)) { a.onChange = fn }

// SetOnStartShortcutCapture and SetOnCancelShortcutCapture wire shortcut
// recording to the native keyboard monitor through main.go.
func (a *App) SetOnStartShortcutCapture(fn func()) { a.onStartShortcutCapture = fn }

func (a *App) SetOnCancelShortcutCapture(fn func()) { a.onCancelShortcutCapture = fn }

// SetOnMicTestToggle starts or stops the live microphone test; SetMicLevelFn
// supplies the current level for the meter each frame.
func (a *App) SetOnMicTestToggle(fn func(enable bool, device string)) { a.onMicTestToggle = fn }

func (a *App) SetMicLevelFn(fn func() float32) { a.micLevelFn = fn }

// SetCapturedShortcut finishes a shortcut-recording gesture and stores the
// captured accelerator in the settings view.
func (a *App) SetCapturedShortcut(acc string) {
	if !a.shortcutCapturing {
		return
	}
	a.shortcutCapturing = false
	a.settings.DictationShortcut = acc
	if a.onChange != nil {
		a.onChange(a.settings)
	}
}

// Route returns the page currently shown.
func (a *App) Route() Route { return a.route }

// SetRoute selects the page to show the next time Show is called.
func (a *App) SetRoute(route Route) { a.route = route }

// Show brings the window to the front.
func (a *App) Show() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
}

// Hide keeps the app in the menu bar while the window is closed, matching
// the tray-resident SayRel behavior.
func (a *App) Hide() {
	if a.win != nil {
		a.win.Hide()
	}
}

// View renders the window: a sidebar on the left, a page on the right, both
// under a custom title bar that drags the window.
func (a *App) View(c *ui.Context) {
	c.SetTheme(Theme(c.Theme().Dark))
	t := c.Theme()

	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		side := ui.Column(c).Width(sidebarWidth).Shrink(0).Background(sidebarBackground(t.Dark))
		side.Children(func() {
			ui.Box(c).Height(titleBarHeight).Shrink(0).DragWindow()
			ui.Row(c).AlignItems(ui.Center).Padding(4, 20, 12, 20).Children(func() {
				ui.Text(c, "SayRel").Font("Prompt").FontWeight(600).FontSize(18).TextColor(t.Text)
			})
			ui.Divider(c)
			a.sidebar(c)
		})
		ui.Box(c).Width(1).Background(t.Border)
		a.content(c)
	})
}

// sidebar builds the navigation items; ui.Sidebar writes the chosen id into
// a.route, which the content pane then renders.
func (a *App) sidebar(c *ui.Context) {
	t := c.Theme()
	ui.Sidebar(c, &a.route, func() {
		ui.SidebarItem(c, RouteHome, navIcon(RouteHome), "首页统计")
		ui.SidebarItem(c, RouteProviders, navIcon(RouteProviders), "服务商")
		ui.SidebarItem(c, RouteHistory, navIcon(RouteHistory), "历史")
		ui.SidebarItem(c, RouteDictionary, navIcon(RouteDictionary), "词典")
		ui.SidebarItem(c, RouteSettings, navIcon(RouteSettings), "设置")
		ui.SidebarItem(c, RouteAbout, navIcon(RouteAbout), "关于")
	}).Grow(1).Label("导航").Background(sidebarBackground(t.Dark))
}

// navIcon returns the Typeless icon for a sidebar route. Home, History,
// Dictionary and Settings map to their names in the original icon set;
// Providers and About have no original icon, so they reuse sparkle and help
// from the same set until the design settles on dedicated glyphs.
func navIcon(route Route) *ui.SVG {
	switch route {
	case RouteProviders:
		return referenceIcons["sparkle"]
	case RouteAbout:
		return referenceIcons["help"]
	case RouteHistory:
		return referenceIcons["history"]
	case RouteDictionary:
		return referenceIcons["dictionary"]
	case RouteSettings:
		return referenceIcons["settings"]
	default:
		return referenceIcons["home"]
	}
}

// content draws the selected page without an extra title bar; the sidebar's
// top strip keeps the traffic lights and still drags the window.
func (a *App) content(c *ui.Context) {
	t := c.Theme()
	pane := ui.Column(c).Grow(1).MinWidth(0).Background(t.Background)
	pane.Children(func() {
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Padding(24, 28).Gap(16).MaxWidth(720).Children(func() {
				a.page(c)
			})
		})
	})
}

func (a *App) page(c *ui.Context) {
	switch a.route {
	case RouteProviders:
		a.providersPage(c)
	case RouteHistory:
		a.historyPage(c)
	case RouteDictionary:
		a.dictionaryPage(c)
	case RouteSettings:
		a.settingsPage(c)
	case RouteAbout:
		a.aboutPage(c)
	default:
		a.homePage(c)
	}
}

func (a *App) homePage(c *ui.Context) {
	pageTitle(c, "首页统计")
	emptyPage(c, RouteHome, "统计与使用概览待接入。")
}

func (a *App) providersPage(c *ui.Context) {
	pageTitle(c, "服务商")
	emptyPage(c, RouteProviders, "服务商管理待接入。")
}

func (a *App) historyPage(c *ui.Context) {
	pageTitle(c, "历史")
	emptyPage(c, RouteHistory, "历史记录待接入。")
}

func (a *App) dictionaryPage(c *ui.Context) {
	pageTitle(c, "词典")
	emptyPage(c, RouteDictionary, "词典与词汇学习待接入。")
}

// settingsPage shows the real persisted values and permission status passed
// in by main.go. Boolean values and appearance are editable; each change is
// reported through SetOnChange so main.go persists it immediately.
func (a *App) settingsPage(c *ui.Context) {
	pageTitle(c, "设置")
	ui.Column(c).Gap(8).Children(func() {
		changed := false

		sectionTitle(c, "外观")
		appearance := appearanceIndex(a.settings.Appearance)
		if ui.Segmented(c, &appearance, "浅色", "深色", "跟随系统").Changed() {
			a.settings.Appearance = appearanceFromIndex(appearance)
			changed = true
		}
		if ui.Toggle(c, &a.settings.LaunchAtLogin, "开机启动").Changed() {
			changed = true
		}

		sectionTitle(c, "听写")
		if ui.Toggle(c, &a.settings.PushToTalk, "按住说话").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.ShowLiveTranscript, "实时转写").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.AutoPunctuation, "自动标点").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.AddTrailingSpace, "插入后加空格").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.MuteWhileDictating, "听写时静音").Changed() {
			changed = true
		}

		sectionTitle(c, "麦克风")
		ui.Column(c).Gap(4).AlignItems(ui.Stretch).Children(func() {
			a.micOption(c, "", autoMicLabel(a.settings), "使用系统默认麦克风")
			for _, d := range a.settings.MicDevices {
				a.micOption(c, d.ID, d.Label, transportLabel(d.Transport))
			}
		})
		a.micTestRow(c)

		sectionTitle(c, "隐私与存储")
		if ui.Toggle(c, &a.settings.HistoryEnabled, "保存历史记录").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.SendFocusedAppContext, "发送前台应用上下文").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.DictionaryLearning, "词典学习").Changed() {
			changed = true
		}
		if ui.Toggle(c, &a.settings.SaveAudio, "保存音频").Changed() {
			changed = true
		}

		sectionTitle(c, "权限")
		a.shortcutRow(c)
		settingRow(c, "麦克风权限", permissionLabel(a.settings.MicPermission))
		settingRow(c, "辅助功能权限", permissionLabel(a.settings.Accessibility))

		if changed && a.onChange != nil {
			a.onChange(a.settings)
		}
	})
}

// sectionTitle renders a Typeless settings section label: small, muted and
// visually separated from the rows above it.
func sectionTitle(c *ui.Context, title string) {
	t := c.Theme()
	ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(t.TextMuted).
		Margin(16, 0, 4, 0)
}

// emptyPage draws a Typeless-style placeholder card for pages that still
// need their real content wired up.
func emptyPage(c *ui.Context, route Route, description string) {
	t := c.Theme()
	ui.Column(c).Padding(28).Radius(12).Background(t.Surface).Gap(10).
		AlignItems(ui.Center).Children(func() {
		ui.Icon(c, navIcon(route)).Size(28, 28).TextColor(t.TextMuted)
		ui.Text(c, description).TextColor(t.TextMuted).TextAlign(ui.Center)
	})
}

// shortcutRow renders the dictation shortcut with a record action, matching
// Typeless's keyboard-shortcut row.
func (a *App) shortcutRow(c *ui.Context) {
	t := c.Theme()
	ui.Row(c).Padding(12, 14).Radius(8).Background(t.Surface).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Children(func() {
			ui.Text(c, "听写快捷键")
			value := a.settings.DictationShortcut
			if a.shortcutCapturing {
				value = "按下快捷键…"
			}
			ui.Text(c, value).FontSize(12).TextColor(t.TextMuted)
		})
		if a.shortcutCapturing {
			if ui.Button(c, "取消").Clicked() {
				a.cancelShortcutCapture()
			}
		} else if ui.Button(c, "录制").Clicked() {
			a.startShortcutCapture()
		}
	})
}

// micTestRow shows a live input-level meter while the user tests the selected
// microphone.
func (a *App) micTestRow(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Gap(8).Padding(12, 14).Radius(8).Background(t.Surface).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "输入电平").Grow(1)
			label := "测试麦克风"
			if a.micTesting {
				label = "停止测试"
			}
			if ui.Button(c, label).Clicked() {
				a.toggleMicTest()
			}
		})
		if a.micTesting {
			ui.Meter(c, inputMeterLevel(a.micLevel), 0, 1, nil).Width(240)
		}
	})
}

// inputMeterLevel maps the native RMS level (0..1) to a dB-normalized value
// that makes quiet input and speech visible on the settings meter.
func inputMeterLevel(level float32) float64 {
	if level <= 0 {
		return 0
	}
	db := 20 * math.Log10(float64(level))
	const floor = -60.0
	normalized := (db - floor) / -floor
	if normalized < 0 {
		return 0
	}
	if normalized > 1 {
		return 1
	}
	return normalized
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

func (a *App) aboutPage(c *ui.Context) {
	t := c.Theme()
	pageTitle(c, "关于")
	ui.Text(c, "SayRel").Font("Prompt").FontWeight(600).FontSize(18).TextColor(t.Text)
	ui.Text(c, "Go + mygo 重写版，功能对齐原版 SayRel，样式对齐 Typeless。").
		TextColor(t.TextMuted)
	settingRow(c, "辅助功能权限", permissionLabel(a.settings.Accessibility))
	if !a.settings.Accessibility && a.onGrantAccessibility != nil {
		if ui.Button(c, "打开系统设置授权").Clicked() {
			a.onGrantAccessibility()
		}
	}
	if a.onQuit != nil {
		if ui.Button(c, "退出 SayRel").Clicked() {
			a.onQuit()
		}
	}
}

// pageTitle renders a Typeless-style display heading in the Prompt face.
func pageTitle(c *ui.Context, title string) {
	t := c.Theme()
	ui.Text(c, title).Font("Prompt").FontWeight(500).FontSize(30).TextColor(t.Text)
}

// settingRow draws a label on the left and its value on the right, on a
// surface-colored rounded row.
func settingRow(c *ui.Context, label, value string) {
	t := c.Theme()
	ui.Row(c).Padding(12, 14).Radius(8).Background(t.Surface).AlignItems(ui.Center).
		Children(func() {
			ui.Text(c, label).Grow(1)
			ui.Text(c, value).TextColor(t.TextMuted)
		})
}

func permissionLabel(v bool) string {
	if v {
		return "已授权"
	}
	return "未授权"
}

// appearanceIndex maps an appearance mode to its position in the Settings
// page's segmented control.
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

// appearanceFromIndex maps the segmented control's selection back to an
// appearance mode.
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

// micOption renders one selectable microphone row; a click selects it and
// reports the change so main.go persists the choice.
func (a *App) micOption(c *ui.Context, id, label, hint string) {
	t := c.Theme()
	selected := a.settings.MicDevice == id
	row := ui.ButtonBase(c.Key("mic-"+id)).Padding(12, 14).Radius(8).AlignItems(ui.Center)
	if selected {
		row.Background(t.Accent).TextColor(t.AccentText)
	} else if row.Hovered() {
		row.Background(t.SurfaceHover)
	} else {
		row.Background(t.Surface)
	}
	row.Children(func() {
		ui.Column(c).Grow(1).Children(func() {
			ui.Text(c, label)
			if hint != "" {
				ui.Text(c, hint).FontSize(12).TextColor(t.TextMuted)
			}
		})
		if selected {
			ui.Icon(c, referenceIcons["check"]).Size(16, 16)
		}
	})
	if row.Clicked() && a.settings.MicDevice != id {
		a.settings.MicDevice = id
		if a.onChange != nil {
			a.onChange(a.settings)
		}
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
