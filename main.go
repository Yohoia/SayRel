package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	updaternative "github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/flow"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/native"
	"github.com/yohoia/mygo-sayrel/ui/floating"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

//go:embed resources/tray.png
var trayIcon []byte

// nativeInsertBackend adapts the native input helpers plus the mygo clipboard
// to the insertion.Backend interface used by internal/insertion.
type nativeInsertBackend struct{}

// keychainCredentials adapts native.Keychain* to the settings.CredentialStore
// interface used by internal/settings, keeping internal packages free of the
// native layer.
type keychainCredentials struct {
	service string
}

func (k keychainCredentials) Get(account string) (string, error) {
	return native.KeychainGet(k.service, account)
}

func (k keychainCredentials) Set(account string, value string) error {
	if code := native.KeychainSet(k.service, account, value); code != 0 {
		return fmt.Errorf("keychain set status %d", code)
	}
	return nil
}

func (k keychainCredentials) Delete(account string) error {
	if code := native.KeychainDelete(k.service, account); code != 0 {
		return fmt.Errorf("keychain delete status %d", code)
	}
	return nil
}

func (nativeInsertBackend) InputAvailable() bool { return native.InputAvailable() }

func (nativeInsertBackend) InsertText(text string) int32 { return native.InsertText(text) }

func (nativeInsertBackend) InsertRichText(html, text string) int32 {
	return native.InsertRichText(html, text)
}

func (nativeInsertBackend) DeleteBackward(count int32) int32 { return native.DeleteBackward(count) }

func (nativeInsertBackend) SelectedText(timeoutMs int32) (string, error) {
	return native.SelectedText(timeoutMs)
}

func (nativeInsertBackend) CurrentInputState(timeoutMs int32) (string, error) {
	return native.CurrentInputState(timeoutMs)
}

func (nativeInsertBackend) ClipboardWriteText(text string) error {
	mygo.Clipboard.WriteText(text)
	return nil
}

// audioFileSink persists encoded recordings into the app's recordings
// directory, one <session id>.ogg file per recording, mirroring the original
// onAudioEncoded callback in recordingMachine.ts.
type audioFileSink struct {
	dir string
}

func (a audioFileSink) WriteAudio(id string, ogg []byte) (string, error) {
	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		return "", err
	}
	file := filepath.Join(a.dir, id+".ogg")
	if err := os.WriteFile(file, ogg, 0o644); err != nil {
		return "", err
	}
	return file, nil
}

func int16ToFloat32(samples []int16) []float32 {
	out := make([]float32, len(samples))
	for i, v := range samples {
		out[i] = float32(v) / 32768
	}
	return out
}

// recordingIssueToFloating maps the machine's recording.Issue onto the
// floating bar's alert model.
func recordingIssueToFloating(in *recording.Issue) *floating.Issue {
	if in == nil {
		return &floating.Issue{Kind: floating.IssueProcessing, Message: "Transcription failed. Please try again.", CanRetry: false}
	}
	return &floating.Issue{
		Kind:     floating.IssueKind(in.Kind),
		Service:  floating.IssueService(in.Service),
		Message:  in.Message,
		CanRetry: in.CanRetry,
	}
}

// recordingController drives one active session from the Fn hotkey (press to
// talk) and the floating capsule (click to start hands-free, plus its
// cancel/finish actions). It owns the native microphone and the machine's
// stop acknowledgement, exactly like the original renderer session controller.
type recordingController struct {
	machine   *recording.Machine
	floatUI   *floatingUI
	micDevice func() string

	sessionMu sync.Mutex
	sessionID string

	longPressMu    sync.Mutex
	longPressTimer *time.Timer
}

// start begins a session. handsFree mirrors the original START event
// (start(undefined, { handsFree: true })); false mirrors PRESS.
func (rc *recordingController) start(handsFree bool) {
	event := recording.Event{Type: recording.EventPress}
	if handsFree {
		event.Type = recording.EventStart
	}
	rc.machine.Dispatch(event)
	if state := rc.machine.State(); state.Phase == recording.PhaseError {
		rc.floatUI.showIssue(recordingIssueToFloating(state.Context.Issue))
		return
	}
	id := rc.machine.State().Context.SessionID
	if id == "" {
		return
	}
	rc.sessionMu.Lock()
	rc.sessionID = id
	rc.sessionMu.Unlock()

	rc.floatUI.showStarting()
	device := ""
	if rc.micDevice != nil {
		device = rc.micDevice()
	}
	if err := native.AudioStart(device, func(data []int16, _ float32) {
		rc.machine.PushPCM(int16ToFloat32(data), id)
	}); err != nil {
		log.Println("audio:", err)
		rc.machine.Dispatch(recording.Event{Type: recording.EventError, Error: err.Error()})
		rc.clearSession()
		rc.floatUI.showIssue(recordingIssueToFloating(rc.machine.State().Context.Issue))
		return
	}
	rc.machine.MarkStreaming()
	rc.floatUI.showRecording(handsFree)
	if !handsFree {
		rc.armLongPress()
	}
}

// armLongPress mirrors the original 600ms native long-press timer: holding Fn
// while starting/recording cancels the session and shows the long-press hint.
func (rc *recordingController) armLongPress() {
	rc.longPressMu.Lock()
	defer rc.longPressMu.Unlock()
	if rc.longPressTimer != nil {
		rc.longPressTimer.Stop()
	}
	rc.longPressTimer = time.AfterFunc(600*time.Millisecond, func() {
		rc.longPressMu.Lock()
		rc.longPressTimer = nil
		rc.longPressMu.Unlock()
		rc.triggerLongPress()
	})
}

func (rc *recordingController) stopLongPress() {
	rc.longPressMu.Lock()
	if rc.longPressTimer != nil {
		rc.longPressTimer.Stop()
		rc.longPressTimer = nil
	}
	rc.longPressMu.Unlock()
}

func (rc *recordingController) triggerLongPress() {
	rc.machine.Dispatch(recording.Event{Type: recording.EventLongPress})
	if rc.machine.State().Phase != recording.PhaseLongPressing {
		return
	}
	native.AudioStop()
	rc.clearSession()
	rc.floatUI.showLongPressing()
}

// release mirrors RELEASE: finish the current session when starting or
// recording, and otherwise leave the state untouched.
func (rc *recordingController) release() {
	rc.stopLongPress()
	id := rc.takeSession()
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventRelease})
	native.AudioStop()
	if id != "" {
		rc.machine.MarkStopped(id)
	}
	rc.handleCompletion(completion)
}

// finish mirrors FINISH and the hands-free finish button.
func (rc *recordingController) finish() {
	rc.stopLongPress()
	id := rc.takeSession()
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventFinish})
	native.AudioStop()
	if id != "" {
		rc.machine.MarkStopped(id)
	}
	rc.handleCompletion(completion)
}

// cancel mirrors CANCEL and the hands-free cancel button.
func (rc *recordingController) cancel() {
	rc.stopLongPress()
	rc.machine.Dispatch(recording.Event{Type: recording.EventCancel})
	native.AudioStop()
	rc.clearSession()
	rc.floatUI.hide()
}

// retry re-runs a failed processing with the retained audio. Without a
// retryable failure it falls back to a fresh hands-free start.
func (rc *recordingController) retry() {
	rc.stopLongPress()
	st := rc.machine.State()
	if st.Context.Issue == nil || !st.Context.Issue.CanRetry {
		rc.start(true)
		return
	}
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventRetry})
	if completion != nil {
		rc.handleCompletion(completion)
	}
}

func (rc *recordingController) takeSession() string {
	rc.sessionMu.Lock()
	id := rc.sessionID
	rc.sessionID = ""
	rc.sessionMu.Unlock()
	return id
}

func (rc *recordingController) clearSession() {
	rc.sessionMu.Lock()
	rc.sessionID = ""
	rc.sessionMu.Unlock()
}

func (rc *recordingController) handleCompletion(completion <-chan recording.Completion) {
	if completion == nil {
		rc.floatUI.hide()
		return
	}
	rc.floatUI.showProcessing()
	rc.floatUI.startProgress()
	go func() {
		c := <-completion
		rc.floatUI.stopProgress()
		if c.Err != nil {
			log.Println("process error:", c.Err)
			rc.floatUI.showIssue(recordingIssueToFloating(rc.machine.State().Context.Issue))
			return
		}
		if c.Result == nil {
			log.Println("process: no speech content")
			rc.floatUI.finishProcessing()
			return
		}
		log.Printf("done: session=%s transcript=%q refined=%q", c.Result.ID, c.Result.Transcript, c.Result.Refined)
		rc.floatUI.finishProcessing()
	}()
}

func main() {
	mygo.App.SetName("SayRel")
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.Use(updaternative.Plugin)
	if err := hub.RegisterFonts(); err != nil {
		log.Println("fonts:", err)
	}

	mygo.App.WhenReady(func() {
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    trayIcon,
			ToolTip: "SayRel",
		})
		if err != nil {
			log.Println("tray:", err)
		}
		log.Printf("tray ready bounds=%+v accessibility=%v", tray.Bounds(), native.AccessibilityPermission(false))
		log.Printf("microphone permission status=%d", native.AudioPermissionStatus())

		insert := insertion.New(nativeInsertBackend{})
		var historySink history.Sink
		var historyStore *history.Store
		var settingsStore *settings.Store
		var audioSink flow.AudioSink
		if dir, err := mygo.App.Path(mygo.PathUserData); err == nil {
			settingsStore = settings.NewStoreWithCredentials(
				filepath.Join(dir, "settings.json"),
				keychainCredentials{service: settings.KeychainService},
			)
			audioSink = audioFileSink{dir: filepath.Join(dir, "recordings")}
			store, err := history.Open(context.Background(), filepath.Join(dir, "sayrel.db"))
			if err != nil {
				log.Println("history:", err)
			} else {
				historyStore = store
				historySink = store
				mygo.App.OnQuit(func() { store.Close() })
			}
		} else {
			log.Println("user data path:", err)
			settingsStore = settings.NewStore("")
		}

		cfg := settingsStore.Get()
		if len(cfg.ServiceProviders.Profiles) == 0 {
			cfg.ServiceProviders = flow.ProviderPresets(
				os.Getenv("SAYREL_DASHSCOPE_API_KEY"),
				os.Getenv("SAYREL_DEEPSEEK_API_KEY"),
			)
		}
		if historyStore != nil {
			if removed, err := historyStore.CleanupHistory(context.Background(), cfg.HistoryRetentionDays); err != nil {
				log.Println("history cleanup:", err)
			} else if removed > 0 {
				log.Printf("history retention removed %d rows", removed)
			}
		}
		config := flow.ConfigFromSettings(cfg)
		if historyStore != nil && cfg.AudioRetentionDays > 0 {
			if removed, err := historyStore.DeleteAudioByDuration(context.Background(), cfg.AudioRetentionDays); err != nil {
				log.Println("audio retention:", err)
			} else if removed > 0 {
				log.Printf("audio retention removed %d files", removed)
			}
		}

		// The hub window: the tray click opens the whole window, whose
		// sidebar switches between dashboard, providers, history, dictionary,
		// settings and about. Dimensions and chrome mirror the original
		// hub.ts getWindowOptions.
		applyAppearance(cfg.AppearancePreference)
		dark := mygo.Theme.IsDark()
		micDevices, micDefaultLabel := loadMicDevices()
		hubApp := hub.NewApp()
		hubApp.SetSettings(hub.SettingsView{
			Appearance:            string(cfg.AppearancePreference),
			DictationShortcut:     cfg.Shortcut.Accelerator,
			MicDevice:             cfg.MicDevice,
			MicDevices:            micDevices,
			MicDefaultLabel:       micDefaultLabel,
			PushToTalk:            cfg.PushToTalk,
			ShowLiveTranscript:    cfg.ShowLiveTranscript,
			AutoPunctuation:       cfg.AutoPunctuation,
			AddTrailingSpace:      cfg.AddTrailingSpace,
			MuteWhileDictating:    cfg.MuteWhileDictating,
			DictionaryLearning:    cfg.DictionaryLearning,
			SaveAudio:             cfg.SaveAudio,
			HistoryEnabled:        cfg.HistoryEnabled,
			SendFocusedAppContext: cfg.SendFocusedAppContext,
			LaunchAtLogin:         cfg.LaunchAtLogin,
			MicPermission:         native.AudioPermissionStatus() == 1,
			Accessibility:         native.AccessibilityPermission(false),
		})
		hubApp.SetOnChange(func(v hub.SettingsView) {
			next := settingsStore.Get()
			next.AppearancePreference = settings.ColorMode(v.Appearance)
			next.Shortcut.Accelerator = v.DictationShortcut
			next.MicDevice = v.MicDevice
			next.PushToTalk = v.PushToTalk
			next.ShowLiveTranscript = v.ShowLiveTranscript
			next.AutoPunctuation = v.AutoPunctuation
			next.AddTrailingSpace = v.AddTrailingSpace
			next.MuteWhileDictating = v.MuteWhileDictating
			next.DictionaryLearning = v.DictionaryLearning
			next.SaveAudio = v.SaveAudio
			next.HistoryEnabled = v.HistoryEnabled
			next.SendFocusedAppContext = v.SendFocusedAppContext
			next.LaunchAtLogin = v.LaunchAtLogin
			if err := settingsStore.Save(next); err != nil {
				log.Println("save settings:", err)
			}
			applyAppearance(next.AppearancePreference)
		})
		hubApp.SetOnGrantAccessibility(func() {
			native.AccessibilityPermission(true)
			if err := mygo.Shell.OpenExternal(accessibilitySettingsURL); err != nil {
				log.Println("open accessibility settings:", err)
			}
		})
		hubApp.SetOnQuit(func() { mygo.App.Quit() })
		hubApp.SetOnStartShortcutCapture(func() {
			native.SetShortcutCaptureEnabled(true)
		})
		hubApp.SetOnCancelShortcutCapture(func() {
			native.SetShortcutCaptureEnabled(false)
		})
		hubApp.SetOnMicTestToggle(func(enable bool, device string) {
			if enable {
				if err := native.AudioStart(device, func([]int16, float32) {}); err != nil {
					log.Printf("mic test: start device=%q permission=%d err=%v", device, native.AudioPermissionStatus(), err)
				} else {
					log.Printf("mic test: start device=%q", device)
				}
				return
			}
			log.Println("mic test: stop")
			native.AudioStop()
		})
		hubApp.SetMicLevelFn(native.AudioLevel)

		// Typeless hub window: 1080×750 (hub.WindowSize). Its minimum is the
		// 210 sidebar plus the 540 main pane, by the same window height ratio.
		hubWidth, hubHeight := hub.WindowSize()
		hubMinWidth, hubMinHeight := 210+540, 520
		backgroundColor := "#FFFFFF"
		if dark {
			backgroundColor = "#242121"
		}
		hubWin := mygo.NewWindow(mygo.WindowOptions{
			Title:                "SayRel",
			Width:                hubWidth,
			Height:               hubHeight,
			MinWidth:             hubMinWidth,
			MinHeight:            hubMinHeight,
			Hidden:               true,
			TitleBarStyle:        mygo.TitleBarHidden,
			TrafficLightPosition: &mygo.Point{X: 26, Y: 24},
			BackgroundColor:      backgroundColor,
			Content:              ui.View(hubApp.View),
		})
		hubApp.SetWindow(hubWin)
		hubWin.OnClose(func(e *mygo.CloseEvent) {
			e.PreventDefault()
			hubApp.Hide()
		})
		tray.SetMenu(buildTrayMenu(hubApp))
		// SAYREL_SHOW_HUB opens the hub at launch, for screenshot comparison
		// with Typeless without driving the tray icon.
		if os.Getenv("SAYREL_SHOW_HUB") != "" {
			hubApp.Show()
		}

		handler := flow.NewWithAudio(config, insert, audioSink, historySink)
		if settingsStore != nil {
			var dict learning.DictionaryStore
			var hist learning.HistoryStore
			if historyStore != nil {
				dict = historyStore
				hist = historyStore
			}
			handler.SetLearning(learning.NewManager(learning.Options{
				Enabled:        func() bool { return settingsStore.Get().DictionaryLearning },
				HistoryEnabled: func() bool { return settingsStore.Get().HistoryEnabled },
				ReadInput:      insert.ReadInputState,
				KeySource: func(fn func(learning.KeyEvent)) func() {
					return native.KeyboardOnKey(func(e native.KeyEvent) {
						fn(learning.KeyEvent{Key: e.Key, Pressed: e.Pressed})
					})
				},
				Dictionary: dict,
				History:    hist,
			}))
		}
		machine := recording.New(handler, recording.Options{})
		controller := &recordingController{
			machine:   machine,
			micDevice: func() string { return settingsStore.Get().MicDevice },
		}
		floatUI := newFloatingUI(floatingActions{
			start:  func() { controller.start(true) },
			cancel: controller.cancel,
			finish: controller.finish,
			retry:  controller.retry,
		})
		controller.floatUI = floatUI

		// The floating window is the single partial consumer; the machine
		// only emits partials for the active live session, so no session
		// scoping is required here.
		_ = machine.OnPartial(func(_, text string) {
			floatUI.setPartial(text)
		})
		_ = machine.OnState(func(state recording.State) {
			timeout := state.Context.RecorderTimeoutState
			if timeout == nil || timeout.RemainingTime <= 0 || timeout.TimeUntilCountdown > 0 {
				floatUI.setCountdown("")
				return
			}
			total := timeout.RemainingTime
			floatUI.setCountdown(fmt.Sprintf("%02d:%02d", total/60, total%60))
		})

		unsub := native.KeyboardOnKey(func(e native.KeyEvent) {
			if e.Capture {
				if e.Pressed && e.Combination != "" {
					native.SetShortcutCaptureEnabled(false)
					hubApp.SetCapturedShortcut(e.Combination)
				}
				return
			}
			if e.Combination != "Fn" {
				return
			}
			if e.Pressed {
				controller.start(false)
			} else {
				controller.release()
			}
		})
		_ = unsub

		if err := native.KeyboardStart(); err != nil {
			log.Println("keyboard:", err)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// accessibilitySettingsURL opens System Settings > Privacy & Security >
// Accessibility.
const accessibilitySettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

// applyAppearance maps the persisted color mode onto mygo's appearance
// source, which re-themes the hub window on the next frame.
func applyAppearance(mode settings.ColorMode) {
	switch mode {
	case settings.ColorModeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case settings.ColorModeDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// loadMicDevices reads the CoreAudio input devices from the native layer and
// returns them for the hub's microphone picker, along with the default
// device's label for the "Auto-detect (…)" option.
func loadMicDevices() ([]hub.MicDevice, string) {
	raw, err := native.AudioDevicesJSON()
	if err != nil {
		log.Println("audio devices:", err)
		return nil, ""
	}
	var items []struct {
		DeviceID  string `json:"deviceId"`
		Label     string `json:"label"`
		IsDefault bool   `json:"isDefault"`
		Transport string `json:"transport"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		log.Println("audio devices parse:", err)
		return nil, ""
	}
	out := make([]hub.MicDevice, 0, len(items))
	defaultLabel := ""
	for _, it := range items {
		out = append(out, hub.MicDevice{
			ID:        it.DeviceID,
			Label:     it.Label,
			Transport: it.Transport,
			Default:   it.IsDefault,
		})
		if it.IsDefault {
			defaultLabel = it.Label
		}
	}
	return out, defaultLabel
}

// buildTrayMenu mirrors the original SayRel tray menu: navigation shortcuts,
// settings, about, check for updates and quit.
func buildTrayMenu(app *hub.App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{ID: "home", Label: "返回主页面", Click: func(*mygo.MenuItem, *mygo.Window) {
			app.SetRoute(hub.RouteHome)
			app.Show()
		}},
		mygo.Separator(),
		{ID: "about", Label: "关于 SayRel", Click: func(*mygo.MenuItem, *mygo.Window) {
			mygo.App.ShowAboutPanel(mygo.AboutPanelOptions{
				ApplicationName:    mygo.App.Name(),
				ApplicationVersion: mygo.App.Version(),
				Version:            mygo.App.Version(),
			})
		}},
		{ID: "update", Label: "检查更新…", Click: func(*mygo.MenuItem, *mygo.Window) {
			updater.CheckForUpdates()
		}},
		mygo.Separator(),
		{ID: "settings", Label: "设置…", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) {
			app.OpenMenu(hub.MenuSettings)
			app.Show()
		}},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
}
