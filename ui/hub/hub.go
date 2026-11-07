// Package hub renders SayRel's main window as a replica of the Typeless
// 2.10.0 hub, with the requested Providers page below Home. Settings,
// Personalization, About and Help use the original settings modal.
package hub

import (
	"context"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

// Route is a sidebar page. Providers is the requested addition to the
// three original Typeless pages (DgIickWL.mjs:372-378 gS).
type Route = string

const (
	RouteHome       Route = "home"
	RouteProviders  Route = "providers"
	RouteHistory    Route = "history"
	RouteDictionary Route = "dictionary"
)

// Menu is a section of the settings modal. Typeless's enum (js/CIShNn6_.js)
// is settings/account/about/personal/help. MenuProviders is a legacy
// navigation alias redirected to RouteProviders, never a modal section.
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
	Appearance          string
	DictationShortcut   string
	TranslationShortcut string
	AskAnythingShortcut string
	// ShortcutBindings holds every binding per feature ("dictate",
	// "translate", "ask"), like Typeless featureShortcutBindings. The
	// single fields above are the first binding of each.
	ShortcutBindings         map[string][]string
	MicDevice                string
	MicDevices               []MicDevice
	MicDefaultLabel          string
	PushToTalk               bool
	ShowLiveTranscript       bool
	AutoPunctuation          bool
	AddTrailingSpace         bool
	MuteWhileDictating       bool
	DictionaryLearning       bool
	SaveAudio                bool
	HistoryEnabled           bool
	SendFocusedAppContext    bool
	LaunchAtLogin            bool
	MicPermission            bool
	Accessibility            bool
	Language                 string
	TranslationTargets       []string
	PreferredLanguages       []string
	PlaySoundOnRecord        bool
	ShowInDock               bool
	HistoryRetentionDays     int
	InterfaceLanguageHistory []string
	TranslationTargetHistory []string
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
	onChange                func(SettingsView) error
	savedSettings           SettingsView
	settingsError           string
	onStartShortcutCapture  func()
	onCancelShortcutCapture func()
	onMicTestToggle         func(enable bool, device string) error
	onCheckUpdates          func()
	micLevelFn              func() float32
	shortcut                shortcutEditor
	micTesting              bool
	micLevel                float32
	micDisplayLevel         float64
	onRefreshMicDevices     func()
	version                 string
	micTicker               *time.Ticker
	micTickerDone           chan struct{}
	micError                string
	library                 Library
	homeNewUser             bool
	onLaunchHomeApp         func(name, url string)
	statistics              statisticsState
	records                 []history.Record
	words                   []history.DictionaryEntry
	libraryError            string
	historyTab              int
	historyScroll           ui.ScrollState
	historyHasMore          bool
	historyActions          HistoryActions
	historyWork             historyWorkState
	playback                historyPlayback
	answerDialog            bool
	answer                  *AnswerView
	dictionaryTab           int
	dictionaryQuery         string
	dictionarySearch        bool
	selectedWords           map[string]bool
	wordDialog              bool
	wordDraft               string
	wordEditingID           string
	wordError               string
	dictionaryLearning      DictionaryLearning
	wordSuggestions         []learning.Suggestion
	learnedUndo             *learnedWordUndo
	onPickDictionaryCSV     func() (string, []byte, error)
	importPicking           bool
	importResults           chan dictionaryImportResult
	importDialog            bool
	importName              string
	importWords             []string
	importError             string
	confirmation            confirmation
	micDialog               bool
	languageDialog          string
	addingTranslationTarget bool
	// Typeless storageKey histories (TRANSLATION_MODE_TARGET_LANGUAGE_HISTORY,
	// INTERFACE_LANGUAGE_HISTORY), newest first.
	pageScroll                           ui.ScrollState
	modalScroll                          ui.ScrollState
	tourOpen                             bool
	guide                                guideState
	setup                                setupState
	guideActions                         GuideActions
	providers                            providers.ServiceProviders
	onSaveProviders                      func(providers.ServiceProviders) error
	providerTab                          int
	webSearch                            websearch.Config
	webSearchSaved                       websearch.Config
	onSaveWebSearch                      func(websearch.Config) error
	searchDialog                         bool
	searchDraft, searchBaseline          websearch.Profile
	searchDefault, searchBaselineDefault bool
	searchError                          string
	searchGeneration                     int
	searchTesting                        bool
	searchCancel                         context.CancelFunc
	searchResults                        chan searchTestResult
	searchTest                           func(context.Context, websearch.Profile) error
	unavailableProviders                 []string
	providerDialog                       bool
	providerDraft                        providers.Profile
	providerBaseline                     providers.Profile
	providerBaselineModel                string
	providerVolcLegacy                   bool
	providerModel                        string
	providerModelInput                   string
	providerShowSecret                   bool
	providerError                        string
	providerTesting                      bool
	providerGeneration                   int
	providerResults                      chan providerResult
	toastRequests                        []ui.Toast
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
func (a *App) SetSettings(s SettingsView) {
	a.settings = cloneSettingsView(s)
	a.savedSettings = cloneSettingsView(s)
}

// SetOnGrantAccessibility wires the permission action.
func (a *App) SetOnGrantAccessibility(fn func()) { a.onGrantAccessibility = fn }

// SetOnQuit wires the About section's quit action.
func (a *App) SetOnQuit(fn func()) { a.onQuit = fn }

// SetOnChange is called with the edited settings whenever the Settings
// section changes a value, so main.go can persist and apply it.
func (a *App) SetOnChange(fn func(SettingsView) error) { a.onChange = fn }
func cloneSettingsView(s SettingsView) SettingsView {
	s.TranslationTargets = append([]string(nil), s.TranslationTargets...)
	s.PreferredLanguages = append([]string(nil), s.PreferredLanguages...)
	s.InterfaceLanguageHistory = append([]string(nil), s.InterfaceLanguageHistory...)
	s.TranslationTargetHistory = append([]string(nil), s.TranslationTargetHistory...)
	s.MicDevices = append([]MicDevice(nil), s.MicDevices...)
	bindings := make(map[string][]string, len(s.ShortcutBindings))
	for key, values := range s.ShortcutBindings {
		bindings[key] = append([]string(nil), values...)
	}
	s.ShortcutBindings = bindings
	return s
}
func (a *App) commitSettings() error {
	if a.onChange != nil {
		if err := a.onChange(cloneSettingsView(a.settings)); err != nil {
			a.settingsError = err.Error()
			a.settings = cloneSettingsView(a.savedSettings)
			return err
		}
	}
	if !a.settings.HistoryEnabled || a.settings.HistoryRetentionDays != a.savedSettings.HistoryRetentionDays {
		a.StopHistoryPlayback()
		a.refreshLibrary()
	}
	a.savedSettings = cloneSettingsView(a.settings)
	a.settingsError = ""
	return nil
}

// SetOnStartShortcutCapture and SetOnCancelShortcutCapture wire shortcut
// recording to the native keyboard monitor through main.go.
func (a *App) SetOnStartShortcutCapture(fn func()) { a.onStartShortcutCapture = fn }

func (a *App) SetOnCancelShortcutCapture(fn func()) { a.onCancelShortcutCapture = fn }

// SetOnMicTestToggle starts or stops the live microphone test; SetMicLevelFn
// supplies the current level for the meter each frame.
func (a *App) SetOnMicTestToggle(fn func(enable bool, device string) error) { a.onMicTestToggle = fn }

func (a *App) SetMicLevelFn(fn func() float32) { a.micLevelFn = fn }

// SetOnRefreshMicDevices reloads the device list before the microphone
// modal opens, as Ox1 calls refreshDevices.
func (a *App) SetOnRefreshMicDevices(fn func()) { a.onRefreshMicDevices = fn }

// SetMicDevices replaces the listed input devices and the default's name.
func (a *App) SetMicDevices(devices []MicDevice, defaultLabel string) {
	a.settings.MicDevices = append([]MicDevice(nil), devices...)
	a.settings.MicDefaultLabel = defaultLabel
	a.savedSettings.MicDevices = append([]MicDevice(nil), devices...)
	a.savedSettings.MicDefaultLabel = defaultLabel
}

// SetVersion supplies the app version shown in the home-page footer.
func (a *App) SetVersion(version string) { a.version = version }

// SetOnCheckUpdates wires the home-page footer's update action.
func (a *App) SetOnCheckUpdates(fn func()) { a.onCheckUpdates = fn }

// Route returns the sidebar page currently shown.
func (a *App) Route() Route { return a.route }

// SetRoute selects the sidebar page and closes the settings modal.
func (a *App) SetRoute(route Route) {
	a.StopHistoryPlayback()
	a.closeModal()
	a.route = route
	a.modalOpen = false
	a.pageScroll = ui.ScrollState{}
	a.refreshLibrary()
}

// OpenMenu opens the settings modal on a section, like openSettingsHub.
func (a *App) OpenMenu(menu Menu) {
	if a.setup.active {
		a.SuspendGuide()
		a.setup.active = false
	}
	if a.guide.feature != "" {
		a.exitTour()
		a.tourOpen = false
	}
	if menu == MenuProviders {
		a.SetRoute(RouteProviders)
		return
	}
	a.closeModal()
	a.menu = menu
	a.modalScroll = ui.ScrollState{}
	a.modalOpen = true
	if a.win != nil {
		a.win.Invalidate()
	}
}

func (a *App) OpenMicrophoneSettings() {
	a.OpenMenu(MenuSettings)
	a.micDialog = true
	if !a.micTesting {
		a.toggleMicTest()
	}
	a.Show()
}
func (a *App) OpenTranslationSettings() {
	a.OpenMenu(MenuSettings)
	a.languageDialog = "translation"
	a.Show()
}

// Show brings the window to the front.
func (a *App) Show() {
	a.refreshLibrary()
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
}

// Hide keeps the app in the menu bar while the window is closed, matching
// the tray-resident SayRel behavior.
func (a *App) Hide() {
	a.SuspendGuide()
	a.StopHistoryPlayback()
	if a.win != nil {
		a.win.Hide()
	}
}

// OpenProviders takes setup alerts to the missing service's tab.
func (a *App) OpenProviders(service string) {
	a.SetRoute(RouteProviders)
	a.providerTab = 0
	if service == "refinement" {
		a.providerTab = 1
	}
}

// SetHomeNewUser accepts Typeless's account is_new_user flag. Do not infer
// it from history: clearing local history must not change the account state.
func (a *App) SetHomeNewUser(value bool) { a.homeNewUser = value }

func (a *App) SetOnLaunchHomeApp(fn func(name, url string)) { a.onLaunchHomeApp = fn }
