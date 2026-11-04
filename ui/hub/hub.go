// Package hub renders SayRel's main window as a replica of the Typeless
// 2.10.0 hub: a sidebar card with Home, History and Dictionary, a bottom
// row of icon buttons, and a settings modal holding Account, Settings,
// Personalization, About and Help. Sizes, colors and structure come from
// the shipped Typeless renderer (see tokens.go); SayRel-only features such
// as Providers live inside the settings modal.
package hub

import (
	"time"

	"github.com/egoist/mygo"
)

// Route is a sidebar page. Typeless's hub has exactly three
// (DgIickWL.mjs:372-378 gS): /dashboard, /history, /dictionary.
type Route = string

const (
	RouteHome       Route = "home"
	RouteHistory    Route = "history"
	RouteDictionary Route = "dictionary"
)

// Menu is a section of the settings modal. Typeless's enum (js/CIShNn6_.js)
// is settings/account/about/personal/help; SayRel adds providers.
type Menu = string

const (
	MenuAccount   Menu = "account"
	MenuSettings  Menu = "settings"
	MenuProviders Menu = "providers"
	MenuPersonal  Menu = "personal"
	MenuAbout     Menu = "about"
	MenuHelp      Menu = "help"
)

// Appearance values mirror settings.ColorMode. The hub keeps them as
// strings so it stays free of the settings package.
const (
	AppearanceLight  = "light"
	AppearanceDark   = "dark"
	AppearanceSystem = "system"
)

// SettingsView is the slice of real settings the Settings section renders.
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
	route Route
	win   *mygo.Window

	modalOpen bool
	menu      Menu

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

// NewApp returns a hub state on its home page, the default route qB[0].
func NewApp() *App {
	return &App{route: RouteHome, menu: MenuSettings}
}

// WindowSize is the Typeless hub window size.
func WindowSize() (width, height int) { return windowWidth, windowHeight }

// SetWindow stores the window that Show/Hide/Focus operate on.
func (a *App) SetWindow(w *mygo.Window) { a.win = w }

// SetSettings refreshes the settings snapshot shown in the Settings section.
func (a *App) SetSettings(s SettingsView) { a.settings = s }

// SetOnGrantAccessibility wires the permission action.
func (a *App) SetOnGrantAccessibility(fn func()) { a.onGrantAccessibility = fn }

// SetOnQuit wires the About section's quit action.
func (a *App) SetOnQuit(fn func()) { a.onQuit = fn }

// SetOnChange is called with the edited settings whenever the Settings
// section changes a value, so main.go can persist and apply it.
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

// Route returns the sidebar page currently shown.
func (a *App) Route() Route { return a.route }

// SetRoute selects the sidebar page and closes the settings modal.
func (a *App) SetRoute(route Route) {
	a.route = route
	a.modalOpen = false
}

// OpenMenu opens the settings modal on a section, like openSettingsHub.
func (a *App) OpenMenu(menu Menu) {
	a.menu = menu
	a.modalOpen = true
	if a.win != nil {
		a.win.Invalidate()
	}
}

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
