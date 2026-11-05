package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	updaternative "github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/credentials"
	"github.com/yohoia/mygo-sayrel/internal/flow"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/native"
	"github.com/yohoia/mygo-sayrel/ui/floating"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

// The Figma 36px wrapper keeps its 32px logo at 16pt in mygo's 18pt tray slot.
//
//go:embed resources/tray-mygo@2x.png
var trayIcon []byte

//go:embed resources/icon.png
var dockIcon []byte

// nativeInsertBackend adapts the native input helpers plus the mygo clipboard
// to the insertion.Backend interface used by internal/insertion.
type nativeInsertBackend struct{}

// Read old credentials once for migration; never write/delete Keychain items.
type legacyKeychainCredentials struct {
	service string
}

func (k legacyKeychainCredentials) Get(account string) (string, error) {
	return native.KeychainGet(k.service, account)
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
	machine           *recording.Machine
	floatUI           *floatingUI
	micDevice         func() string
	feedback          *recordingFeedback
	feedbackConfig    func() settings.Settings
	onResult          func(*recording.Result)
	configureFloating func(recording.Mode)
	beforeCapture     func()
	generation        atomic.Uint64

	sessionMu sync.Mutex
	sessionID string

	longPressMu    sync.Mutex
	longPressTimer *time.Timer
}

// start begins a session. handsFree mirrors the original START event
// (start(undefined, { handsFree: true })); false mirrors PRESS.
func (rc *recordingController) start(handsFree bool) {
	rc.startMode("", handsFree)
}

func (rc *recordingController) startMode(mode recording.Mode, handsFree bool) {
	// sessionController.sync opens audio only for a newly starting session.
	// A rejected start must not reuse a saved/finishing session's ID.
	id := rc.machine.Start(mode, handsFree)
	if id == "" {
		if state := rc.machine.State(); state.Phase == recording.PhaseError {
			rc.floatUI.showIssue(recordingIssueToFloating(state.Context.Issue))
		}
		return
	}
	state := rc.machine.State()
	if state.Phase != recording.PhaseStarting || state.Context.SessionID != id {
		return
	}
	rc.generation.Add(1)
	if rc.beforeCapture != nil {
		rc.beforeCapture()
	}
	rc.sessionMu.Lock()
	rc.sessionID = id
	rc.sessionMu.Unlock()

	rc.floatUI.showStarting()
	if rc.configureFloating != nil {
		rc.configureFloating(rc.machine.State().Context.Mode)
	}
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
	if rc.feedback != nil && rc.feedbackConfig != nil {
		rc.feedback.Start(rc.feedbackConfig())
	}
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
	rc.stopAudio()
	rc.clearSession()
	rc.floatUI.showLongPressing()
}

// release mirrors RELEASE: finish the current session when starting or
// recording, and otherwise leave the state untouched.
func (rc *recordingController) release() {
	rc.stopLongPress()
	id := rc.takeSession()
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventRelease})
	rc.stopAudio()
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
	rc.stopAudio()
	if id != "" {
		rc.machine.MarkStopped(id)
	}
	rc.handleCompletion(completion)
}

// cancel mirrors CANCEL and the hands-free cancel button.
func (rc *recordingController) cancel() {
	rc.generation.Add(1)
	rc.stopLongPress()
	rc.machine.Dispatch(recording.Event{Type: recording.EventCancel})
	rc.stopAudio()
	rc.clearSession()
	rc.floatUI.hide()
}

// retry re-runs a failed processing with the retained audio. Without a
// retryable failure it falls back to a fresh hands-free start.
func (rc *recordingController) retry() {
	rc.generation.Add(1)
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
	gen := rc.generation.Load()
	go func() {
		c := <-completion
		if rc.generation.Load() != gen {
			return
		}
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
		log.Printf("done: session=%s mode=%s", c.Result.ID, c.Result.Mode)
		if rc.onResult != nil {
			rc.onResult(c.Result)
		}
		rc.floatUI.finishProcessing()
	}()
}

// appQuitting lets windows that hide on close (hub, answer card) close for
// real during a quit: mygo's quit closes every window first and any refusal
// cancels it, which left Quit in the tray menu doing nothing.
var appQuitting atomic.Bool

func main() {
	mygo.App.SetName("SayRel")
	// SayRel src/main/index.ts: a second launch quits and the running
	// instance opens the hub (OnSecondInstance below).
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { appQuitting.Store(true) })
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.Use(updaternative.Plugin)
	if err := hub.RegisterFonts(); err != nil {
		log.Println("fonts:", err)
	}

	mygo.App.WhenReady(func() {
		if err := mygo.App.Dock.SetIcon(dockIcon); err != nil {
			log.Println("dock icon:", err)
		}
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:           trayIcon,
			IconIsTemplate: true,
			ToolTip:        "SayRel",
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
			vault, err := credentials.Open(filepath.Join(dir, "credentials"), legacyKeychainCredentials{service: settings.KeychainService})
			var credentialStore settings.CredentialStore
			if err != nil {
				log.Println("credentials:", err)
				// Never fall back to plaintext, Keychain, or a new key on failure.
				credentialStore = unavailableCredentials{err: err}
			} else {
				credentialStore = vault
				mygo.App.OnQuit(func() { vault.Close() })
			}
			settingsStore = settings.NewStoreWithCredentials(filepath.Join(dir, "settings.json"), credentialStore)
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
		mygo.App.SetLocale(cfg.Language)
		if cfg.ShowInDock {
			mygo.App.Dock.Show()
		} else {
			mygo.App.Dock.Hide()
		}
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
		if historyStore != nil {
			hubApp.SetLibrary(historyStore)
		}
		hubApp.SetUnavailableProviders(settingsStore.CredentialsUnavailable())
		var providerStateEdited atomic.Bool
		hubApp.SetProviders(cfg.ServiceProviders, func(state providers.ServiceProviders) error {
			next := settingsStore.Get()
			next.ServiceProviders = state
			if err := settingsStore.Save(next); err != nil {
				return err
			}
			hubApp.SetUnavailableProviders(settingsStore.CredentialsUnavailable())
			providerStateEdited.Store(true)
			return nil
		})
		hubApp.SetSettings(hub.SettingsView{
			Appearance:            string(cfg.AppearancePreference),
			DictationShortcut:     cfg.Shortcut.Accelerator,
			TranslationShortcut:   cfg.TranslationShortcut.Accelerator,
			AskAnythingShortcut:   cfg.AskAnythingShortcut.Accelerator,
			ShortcutBindings:      hubShortcutBindings(cfg),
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
			Language:              cfg.Language,
			TranslationTargets:    cfg.TranslationTargetLanguages,
			PreferredLanguages:    cfg.PreferredLanguages,
			PlaySoundOnRecord:     cfg.PlaySoundOnRecord,
			ShowInDock:            cfg.ShowInDock,
			HistoryRetentionDays:  cfg.HistoryRetentionDays,
		})
		hubApp.SetOnPickDictionaryCSV(func() (string, []byte, error) {
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Title: "导入 CSV", Filters: []mygo.FileFilter{{Name: "CSV", Extensions: []string{"csv"}}}})
			if err != nil || len(paths) == 0 {
				return "", nil, err
			}
			f, err := os.Open(paths[0])
			if err != nil {
				return "", nil, err
			}
			defer f.Close()
			raw, err := io.ReadAll(io.LimitReader(f, 5*1024*1024+1))
			return filepath.Base(paths[0]), raw, err
		})
		hubApp.SetVersion(mygo.App.Version())
		hubApp.SetOnCheckUpdates(func() { updater.CheckForUpdates() })
		hubApp.SetOnChange(func(v hub.SettingsView) error {
			next := settingsStore.Get()
			next.AppearancePreference = settings.ColorMode(v.Appearance)
			for hubKey, key := range hubShortcutKeys {
				next.SetAccelerators(key, v.ShortcutBindings[hubKey])
			}
			next.Language = v.Language
			target := next.TranslationTargetLanguage
			if !slices.Equal(next.TranslationTargetLanguages, v.TranslationTargets) {
				target = ""
			}
			next.TranslationTargetLanguages, next.TranslationTargetLanguage = settings.NormalizeTranslationTargets(v.TranslationTargets, target)
			next.PreferredLanguages = v.PreferredLanguages
			next.PlaySoundOnRecord = v.PlaySoundOnRecord
			next.ShowInDock = v.ShowInDock
			next.HistoryRetentionDays = v.HistoryRetentionDays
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
				return err
			}
			if cfg.LaunchAtLogin != next.LaunchAtLogin {
				if err := mygo.App.SetOpenAtLogin(next.LaunchAtLogin); err != nil {
					log.Println("auto launch:", err)
				}
			}
			if cfg.ShowInDock != next.ShowInDock {
				if next.ShowInDock {
					mygo.App.Dock.Show()
				} else {
					mygo.App.Dock.Hide()
				}
			}
			if historyStore != nil && (!next.HistoryEnabled || cfg.HistoryRetentionDays != next.HistoryRetentionDays) {
				if !next.HistoryEnabled {
					_, _ = historyStore.Clear(context.Background())
				} else {
					_, _ = historyStore.CleanupHistory(context.Background(), next.HistoryRetentionDays)
				}
			}
			cfg = next
			applyAppearance(next.AppearancePreference)
			mygo.App.SetLocale(next.Language)
			if err := native.UpdateTargetShortcuts(shortcutTargets(next)); err != nil {
				log.Println("shortcuts:", err)
			}
			return nil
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
		hubApp.SetOnMicTestToggle(func(enable bool, device string) error {
			if enable {
				if err := native.AudioStart(device, func([]int16, float32) {}); err != nil {
					log.Printf("mic test: start device=%q permission=%d err=%v", device, native.AudioPermissionStatus(), err)
					return err
				} else {
					log.Printf("mic test: start device=%q", device)
				}
				return nil
			}
			log.Println("mic test: stop")
			native.AudioStop()
			return nil
		})
		hubApp.SetMicLevelFn(native.AudioLevel)
		hubApp.SetOnRefreshMicDevices(func() { hubApp.SetMicDevices(loadMicDevices()) })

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
		// yo leaves editing on page-event--hub--window-blurred/closed.
		hubWin.OnBlur(func() { mygo.RunOnMain(func() { hubApp.CancelShortcutCapture(); hubApp.BlurGuide() }) })
		hubWin.OnFocus(func() {
			mygo.RunOnMain(func() {
				hubApp.RefreshPermissions(native.AudioPermissionStatus() == 1, native.AccessibilityPermission(false))
				hubApp.ResumeGuide()
			})
		})
		hubWin.OnClose(func(e *mygo.CloseEvent) {
			hubApp.CancelShortcutCapture()
			if appQuitting.Load() {
				return
			}
			e.PreventDefault()
			hubApp.Hide()
		})
		mygo.App.OnSecondInstance(func([]string, string) { hubApp.Show() })
		// Typeless main N_: activating the Dock icon brings back the hub.
		// Other visible windows (including the floating panel) must not block it.
		mygo.App.OnActivate(func(bool) { hubApp.Show() })
		tray.SetMenu(buildTrayMenu(hubApp))
		// SAYREL_SHOW_HUB opens the hub at launch, for screenshot comparison
		// with Typeless without driving the tray icon.
		if os.Getenv("SAYREL_SHOW_HUB") != "" {
			hubApp.Show()
		}

		initialProviderState := cfg.ServiceProviders
		handler := flow.NewWithAudio(config, insert, audioSink, historySink)
		handler.SetConfigSource(func() flow.Config {
			current := settingsStore.Get()
			if len(current.ServiceProviders.Profiles) == 0 && !providerStateEdited.Load() {
				current.ServiceProviders = initialProviderState
			}
			return flow.ConfigFromSettings(current)
		})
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
		var controller *recordingController
		machine := recording.New(handler, recording.Options{OnTimeout: func() {
			if controller != nil {
				controller.finish()
			}
		}})
		if historyStore != nil {
			hubApp.SetHistoryActions(hub.HistoryActions{
				OpenAudio:   func(id string) (io.ReadSeekCloser, error) { return historyStore.OpenAudio(context.Background(), id) },
				ExportAudio: func(id, title string) (bool, error) { return exportHistoryAudio(historyStore, hubWin, id, title) },
				Retry: func(id string, refine bool) error {
					completion, err := machine.RetryHistory(id, refine)
					if err != nil {
						return err
					}
					return (<-completion).Err
				},
			})
		}
		controller = &recordingController{
			machine:       machine,
			beforeCapture: func() { mygo.RunOnMain(func() { hubApp.StopHistoryPlayback(); hubApp.StopMicrophonePreview() }) },
			micDevice:     func() string { return settingsStore.Get().MicDevice },
			feedback:      newRecordingFeedback(), feedbackConfig: settingsStore.Get,
		}
		floatUI := newFloatingUI(floatingActions{
			start:  func() { controller.start(true) },
			cancel: controller.cancel,
			finish: controller.finish,
			retry:  controller.retry,
			providers: func(service floating.IssueService) {
				mygo.RunOnMain(func() { hubApp.OpenProviders(string(service)); hubApp.Show() })
			},
			microphone: func() { mygo.RunOnMain(hubApp.OpenMicrophoneSettings) },
		})
		controller.floatUI = floatUI
		hubApp.SetGuideActions(hub.GuideActions{
			Scope: func(target *recording.PracticeTarget, blocked bool) error {
				old := machine.PracticeTarget()
				if old != nil && (target == nil || target.ID != old.ID) {
					controller.cancel()
				}
				if blocked {
					return machine.BlockPractice(1)
				}
				return machine.SetPracticeTarget(1, target)
			},
			Start:  func(mode recording.Mode) { controller.startMode(mode, true) },
			Finish: controller.finish,
			RequestMicrophone: func() {
				if native.AudioPermissionStatus() == 2 {
					if err := mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_Microphone"); err != nil {
						log.Println("open microphone settings:", err)
					}
					return
				}
				go func() {
					native.AudioRequestPermission()
					mygo.RunOnMain(func() {
						hubApp.RefreshPermissions(native.AudioPermissionStatus() == 1, native.AccessibilityPermission(false))
						hubApp.ResumeGuide()
					})
				}()
			},
			SaveOnboarding: func(step int, completed bool) error {
				next := settingsStore.Get()
				next.OnboardingCompleted = completed
				if completed {
					next.OnboardingStep = nil
				} else {
					next.OnboardingStep = &step
				}
				if err := settingsStore.Save(next); err != nil {
					return err
				}
				cfg = next
				return nil
			},
		})
		mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
			hubApp.SuspendGuide()
			controller.cancel()
			hubApp.StopHistoryPlayback()
		})
		controller.configureFloating = func(mode recording.Mode) {
			s := settingsStore.Get()
			langs := make([]floating.Language, 0, len(s.TranslationTargetLanguages))
			for _, code := range s.TranslationTargetLanguages {
				langs = append(langs, floating.Language{Code: code, Label: floating.LanguageLabel(s.Language, code)})
			}
			floatUI.alertActive.Store(mode == recording.ModeTranslation || mode == recording.ModeAskAnything || mode == recording.ModeVoiceCommand)
			floatUI.set(func(b *floating.Bar) {
				b.Mode = string(mode)
				b.Shortcuts = [3]string{s.Shortcut.Accelerator, s.TranslationShortcut.Accelerator, s.AskAnythingShortcut.Accelerator}
				b.SetLanguages(langs, s.TranslationTargetLanguage, func(code string) error {
					next := settingsStore.Get()
					next.TranslationTargetLanguage = code
					if err := settingsStore.Save(next); err != nil {
						return err
					}
					machine.UpdateSessionConfig(func(value any) any {
						if c, ok := value.(flow.Config); ok {
							c = c.Clone()
							c.TranslationTargetLanguage = code
							return c
						}
						return value
					})
					return nil
				}, func() { mygo.RunOnMain(hubApp.OpenTranslationSettings) })
			})
		}
		answers := newAnswerWindow()
		controller.onResult = func(result *recording.Result) {
			if result.Practice != nil {
				mygo.RunOnMain(func() { hubApp.AcceptPracticeResult(result) })
				return
			}
			mygo.RunOnMain(hubApp.RefreshHistory)
			if result.Delivery == string(insertion.DeliveryCard) {
				answers.Show(hub.AnswerPayload{UserPrompt: result.Transcript, SelectedText: result.SelectedText, Answer: result.Refined})
			}
		}
		mygo.App.OnQuit(func() { controller.feedback.Stop(false) })

		// The floating window is the single partial consumer; the machine
		// only emits partials for the active live session, so no session
		// scoping is required here.
		_ = machine.OnPartial(func(_, text string) {
			floatUI.setPartial(text)
		})
		_ = machine.OnState(func(state recording.State) {
			mygo.RunOnMain(func() { hubApp.SetGuideRecordingState(state) })
			if state.Phase == recording.PhaseIdle || state.Phase == recording.PhaseError || state.Phase == recording.PhaseFinishing {
				controller.feedback.Stop(true)
			}
			timeout := state.Context.RecorderTimeoutState
			if timeout == nil || timeout.RemainingTime <= 0 || timeout.TimeUntilCountdown > 0 {
				floatUI.setCountdown("")
				return
			}
			total := timeout.RemainingTime
			floatUI.setCountdown(fmt.Sprintf("%02d:%02d", total/60, total%60))
		})

		if err := native.UpdateTargetShortcuts(shortcutTargets(settingsStore.Get())); err != nil {
			log.Println("shortcuts:", err)
		}
		activeCombination, activeSessionID := "", ""
		activeStyle := settings.ShortcutStyleToggle
		ignored := false
		unsub := native.KeyboardOnKey(func(e native.KeyEvent) {
			if e.Capture {
				// The helper reports the held set on every press and once
				// more when the first key lifts; yo commits on that release.
				combination := e.Combination
				if !e.Pressed {
					combination = ""
				}
				mygo.RunOnMain(func() {
					if !hubApp.GuideShortcutPressing(combination) {
						hubApp.SetShortcutPressing(combination)
					}
				})
				return
			}
			if !e.Pressed {
				if e.Combination != activeCombination {
					return
				}
				activeCombination = ""
				controller.stopLongPress()
				if ignored {
					return
				}
				state := machine.State()
				if state.Phase == recording.PhaseLongPressing {
					controller.cancel()
					return
				}
				if activeSessionID == "" || state.Context.SessionID != activeSessionID {
					return
				}
				if e.Cancelled {
					controller.cancel()
				} else if activeStyle == settings.ShortcutStyleHold {
					controller.release()
				} else {
					machine.SetHandsFree()
					floatUI.showRecording(true)
				}
				return
			}
			if e.Combination == "Escape" {
				controller.cancel()
				activeCombination = ""
				return
			}
			current := settingsStore.Get()
			mode, binding, ok := resolveShortcut(current, e.Combination)
			if !ok || activeCombination == e.Combination {
				return
			}
			if activeCombination != "" {
				if e.ReplacedCombination == activeCombination {
					activeCombination = e.Combination
					activeStyle = binding.Style
					if ignored {
						return
					}
					if activeSessionID != "" && machine.State().Context.SessionID == activeSessionID {
						machine.SwitchMode(mode)
						controller.configureFloating(machine.State().Context.Mode)
						if state := machine.State(); state.Phase == recording.PhaseError {
							controller.stopAudio()
							controller.clearSession()
							floatUI.showIssue(recordingIssueToFloating(state.Context.Issue))
						}
					} else if phase := machine.State().Phase; phase == recording.PhaseIdle || phase == recording.PhaseError {
						controller.startMode(mode, false)
						activeSessionID = machine.State().Context.SessionID
					}
				}
				return
			}
			activeCombination = e.Combination
			activeStyle = binding.Style
			activeSessionID = ""
			ignored = false
			switch machine.State().Phase {
			case recording.PhaseFinishing, recording.PhaseLongPressing:
				ignored = true
				return
			case recording.PhaseStarting, recording.PhaseRecording:
				ignored = true
				controller.finish()
				return
			}
			controller.startMode(mode, false)
			activeSessionID = machine.State().Context.SessionID
			if binding.Style == settings.ShortcutStyleHold {
				controller.stopLongPress()
			}
		})
		// Match SayRel's before-quit cleanup: detach the Go listener before
		// stopping the native monitor, which can emit a final cancelled key.
		mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
			unsub()
			native.KeyboardStop()
		})

		if err := native.KeyboardStart(); err != nil {
			log.Println("keyboard:", err)
		}
		// Typeless's lite setup is also used when permissions are missing.
		if !cfg.OnboardingCompleted || native.AudioPermissionStatus() != 1 || !native.AccessibilityPermission(false) {
			step := 0
			if cfg.OnboardingStep != nil {
				step = *cfg.OnboardingStep
			}
			if native.AudioPermissionStatus() != 1 || !native.AccessibilityPermission(false) {
				step = 0
			}
			hubApp.StartOnboarding(step)
			hubApp.Show()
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

// buildTrayMenu keeps the four entries requested for the menu bar.
func buildTrayMenu(app *hub.App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{ID: "home", Label: "打开 SayRel", Click: func(*mygo.MenuItem, *mygo.Window) {
			app.SetRoute(hub.RouteHome)
			app.Show()
		}},
		{ID: "update", Label: "检查更新", Click: func(*mygo.MenuItem, *mygo.Window) {
			updater.CheckForUpdates()
		}},
		{ID: "settings", Label: "设置", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) {
			app.OpenMenu(hub.MenuSettings)
			app.Show()
		}},
		{ID: "quit", Label: "退出 SayRel", Role: mygo.RoleQuit},
	})
}

// Bindings use the same service order as SayRel/hotkeys.ts. Releases use
// the original pressed combination even if its binding was edited meanwhile.
func resolveShortcut(s settings.Settings, combination string) (recording.Mode, settings.ShortcutBinding, bool) {
	for _, entry := range []struct {
		key  string
		mode recording.Mode
	}{
		{"shortcut", recording.ModeVoiceTranscript}, {"translationShortcut", recording.ModeTranslation}, {"askAnythingShortcut", recording.ModeAskAnything},
	} {
		for _, binding := range settings.BindingsFor(s, entry.key) {
			if binding.Accelerator == combination {
				return entry.mode, binding, true
			}
		}
	}
	return "", settings.ShortcutBinding{}, false
}

// hubShortcutKeys maps the hub's feature keys to the settings fields.
var hubShortcutKeys = map[string]string{"dictate": "shortcut", "translate": "translationShortcut", "ask": "askAnythingShortcut"}

func hubShortcutBindings(s settings.Settings) map[string][]string {
	out := make(map[string][]string, len(hubShortcutKeys))
	for hubKey, key := range hubShortcutKeys {
		out[hubKey] = settings.Accelerators(s, key)
	}
	return out
}

func shortcutTargets(s settings.Settings) []string {
	values := []string{"Escape"}
	for _, key := range settings.ShortcutKeys {
		values = append(values, settings.Accelerators(s, key)...)
	}
	return values
}
