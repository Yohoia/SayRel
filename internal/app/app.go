package app

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/credentials"
	"github.com/yohoia/mygo-sayrel/internal/flow"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
	"github.com/yohoia/mygo-sayrel/native"
	"github.com/yohoia/mygo-sayrel/ui/floating"
	"github.com/yohoia/mygo-sayrel/ui/hub"
	"github.com/yohoia/mygo-sayrel/ui/locale"
)

// initializeApplication wires the windows, settings and recording services.
func initializeApplication(icons Icons) {
	if err := mygo.App.Dock.SetIcon(icons.Dock); err != nil {
		log.Println("dock icon:", err)
	}
	tray, err := mygo.NewTray(mygo.TrayOptions{
		Icon:           icons.Tray,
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
	var recordingsDir string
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
		recordingsDir = filepath.Join(dir, "recordings")
		audioSink = audioFileSink{dir: recordingsDir}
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
	if cfg.Language == "" {
		system := "en"
		if preferred := mygo.App.PreferredLanguages(); len(preferred) > 0 {
			system = preferred[0]
		}
		cfg.Language = locale.Canonical(system)
		if err := settingsStore.Save(cfg); err != nil {
			log.Println("save initial language:", err)
		}
	}
	mygo.App.SetLocale(cfg.Language)
	// Apply the persisted value on launch too; a fresh install defaults to
	// enabled, as Typeless A_ does after app.whenReady.
	if err := mygo.App.SetOpenAtLogin(cfg.LaunchAtLogin); err != nil {
		log.Println("auto launch:", err)
	}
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

	// The hub window: the tray click opens the whole window, whose
	// sidebar switches between dashboard, providers, history, dictionary,
	// settings and about. Dimensions and chrome mirror the original
	// hub.ts getWindowOptions.
	applyAppearance(cfg.AppearancePreference)
	dark := mygo.Theme.IsDark()
	micDevices, micDefaultLabel := loadMicDevices()
	hubApp := hub.NewApp()
	hubApp.SetOnLaunchHomeApp(func(name, url string) {
		if name == "" || native.LaunchApplicationByName(name) != 0 {
			if err := mygo.Shell.OpenExternal(url); err != nil {
				log.Println("use case:", err)
			}
		}
	})
	if historyStore != nil {
		hubApp.SetLibrary(historyStore)
	}
	hubApp.SetUnavailableProviders(settingsStore.CredentialsUnavailable())
	hubApp.SetWebSearch(cfg.WebSearch, func(search websearch.Config) error {
		next := settingsStore.Get()
		next.WebSearch = search
		return settingsStore.Save(next)
	})
	var providerStateEdited atomic.Bool
	var wordLearning *learning.Manager
	initialProviderState := cfg.ServiceProviders
	hubApp.SetProviders(cfg.ServiceProviders, func(state providers.ServiceProviders) error {
		next := settingsStore.Get()
		next.ServiceProviders = state
		if err := settingsStore.Save(next); err != nil {
			return err
		}
		hubApp.SetUnavailableProviders(settingsStore.CredentialsUnavailable())
		providerStateEdited.Store(true)
		if wordLearning != nil {
			wordLearning.Clear()
		}
		return nil
	})
	hubApp.SetSettings(hub.SettingsView{
		Appearance:               string(cfg.AppearancePreference),
		DictationShortcut:        cfg.Shortcut.Accelerator,
		TranslationShortcut:      cfg.TranslationShortcut.Accelerator,
		AskAnythingShortcut:      cfg.AskAnythingShortcut.Accelerator,
		ShortcutBindings:         hubShortcutBindings(cfg),
		MicDevice:                cfg.MicDevice,
		MicDevices:               micDevices,
		MicDefaultLabel:          micDefaultLabel,
		PushToTalk:               cfg.PushToTalk,
		ShowLiveTranscript:       cfg.ShowLiveTranscript,
		AutoPunctuation:          cfg.AutoPunctuation,
		AddTrailingSpace:         cfg.AddTrailingSpace,
		MuteWhileDictating:       cfg.MuteWhileDictating,
		DictionaryModelLearning:  cfg.DictionaryModelLearning,
		SaveAudio:                cfg.SaveAudio,
		HistoryEnabled:           cfg.HistoryEnabled,
		SendFocusedAppContext:    cfg.SendFocusedAppContext,
		LaunchAtLogin:            cfg.LaunchAtLogin,
		MicPermission:            native.AudioPermissionStatus() == 1,
		Accessibility:            native.AccessibilityPermission(false),
		Language:                 cfg.Language,
		TranslationTargets:       cfg.TranslationTargetLanguages,
		PreferredLanguages:       cfg.PreferredLanguages,
		PlaySoundOnRecord:        cfg.PlaySoundOnRecord,
		ShowInDock:               cfg.ShowInDock,
		HistoryRetentionDays:     cfg.HistoryRetentionDays,
		InterfaceLanguageHistory: cfg.InterfaceLanguageHistory,
		TranslationTargetHistory: cfg.TranslationTargetHistory,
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
	var floatUI *floatingUI
	hubApp.SetOnChange(func(v hub.SettingsView) error {
		next := settingsStore.Get()
		next.AppearancePreference = settings.ColorMode(v.Appearance)
		for hubKey, key := range hubShortcutKeys {
			next.SetAccelerators(key, v.ShortcutBindings[hubKey])
		}
		next.Language = v.Language
		next.InterfaceLanguageHistory = v.InterfaceLanguageHistory
		next.TranslationTargetHistory = v.TranslationTargetHistory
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
		next.DictionaryModelLearning = v.DictionaryModelLearning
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
		resetLearning := !next.DictionaryModelLearning || cfg.DictionaryModelLearning != next.DictionaryModelLearning
		cfg = next
		if wordLearning != nil && resetLearning {
			wordLearning.Clear()
		}
		hubApp.RefreshDictionaryLearning()
		if floatUI != nil {
			floatUI.setLiveTranscript(next.ShowLiveTranscript)
		}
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
	permissions := &permissionMonitor{
		read: func() permissionState {
			return permissionState{microphone: native.AudioPermissionStatus() == 1, accessibility: native.AccessibilityPermission(false)}
		},
		publish:       func(state permissionState) { hubApp.RefreshPermissions(state.microphone, state.accessibility) },
		startKeyboard: native.KeyboardStart,
		stopKeyboard:  native.KeyboardStop,
		resetKeyboard: func() { native.ResetPressingKeycodes() },
	}

	// Typeless Zp/pa: 1080×750, minimum 988×685, saved visible geometry.
	hubWidth, hubHeight := hub.WindowSize()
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
	if geometry, ok := restoreHubGeometry(cfg.WindowSizeMap[hubSizeKey], mygo.Screen.Displays()); ok {
		hubWin.SetBounds(geometry)
		if cfg.WindowSizeMap[hubSizeKey].IsMaximized {
			hubWin.Maximize()
		}
	}
	observeHubGeometry(hubWin, settingsStore)
	// yo leaves editing on page-event--hub--window-blurred/closed.
	hubWin.OnBlur(func() { mygo.RunOnMain(func() { hubApp.CancelShortcutCapture(); hubApp.BlurGuide() }) })
	hubWin.OnFocus(func() {
		mygo.RunOnMain(func() {
			permissions.refresh()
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
		wordLearning = learning.NewManager(learning.Options{
			HistoryEnabled: func() bool { return settingsStore.Get().HistoryEnabled },
			ReadInput:      insert.ReadLearningInputState,
			CaptureInput:   insert.CaptureLearningInput, ReadTrackedInput: insert.ReadCapturedLearningInput, ReleaseInput: insert.ReleaseLearningInput,
			Dictionary: dict,
			History:    hist,
			ModelConfig: func() learning.ModelConfig {
				current := settingsStore.Get()
				if len(current.ServiceProviders.Profiles) == 0 && !providerStateEdited.Load() {
					current.ServiceProviders = initialProviderState
				}
				return dictionaryModelConfig(current)
			},
			OnLearned: func(words []learning.LearnedWord) {
				mygo.RunOnMain(func() {
					if appQuitting.Load() {
						return
					}
					if floatUI != nil {
						floatUI.showLearnedWords(words, func() error {
							for _, word := range words {
								if err := wordLearning.UndoLearnedWord(word.ID); err != nil {
									return err
								}
							}
							return nil
						})
					}
				})
			},
			OnError: func(error) {
				mygo.RunOnMain(func() {
					if !appQuitting.Load() {
						hubApp.ShowToast("热词学习未完成，请检查润写模型和连接后重试。", hub.ToastError)
					}
				})
			},
			OnChanged: func() {
				mygo.RunOnMain(func() {
					if !appQuitting.Load() {
						hubApp.RefreshDictionaryLearning()
					}
				})
			},
		})
		handler.SetLearning(wordLearning)
	}
	var controller *recordingController
	machine := recording.New(handler, recording.Options{OnTimeout: func() {
		if controller != nil {
			controller.finish()
		}
	}, OnNoSpeech: func(id string) {
		// Serialize with shortcut handling, which runs on the UI thread.
		mygo.RunOnMain(func() {
			if controller != nil {
				controller.noSpeech(id)
			}
		})
	}, OnNoSpeechRecorded: func(string) {
		if hubApp != nil {
			mygo.RunOnMain(hubApp.RefreshHistory)
		}
	}})
	if historyStore != nil {
		// Typeless rc/ac: history every minute, disk watermarks hourly.
		cleanupContext, stopCleanup := context.WithCancel(context.Background())
		cleanupDone := make(chan struct{})
		mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { stopCleanup(); <-cleanupDone })
		go func() {
			defer close(cleanupDone)
			historyTick := time.NewTicker(time.Minute)
			diskTick := time.NewTicker(time.Hour)
			defer historyTick.Stop()
			defer diskTick.Stop()
			cleanDisk := func() {
				state := machine.State()
				active := ""
				if state.Phase != recording.PhaseIdle && state.Phase != recording.PhaseError {
					active = state.Context.SessionID
				}
				if _, err := historyStore.CleanupAudioDisk(cleanupContext, recordingsDir, active); err != nil && cleanupContext.Err() == nil {
					log.Println("disk cleanup:", err)
				}
			}
			cleanDisk()
			for {
				select {
				case <-cleanupContext.Done():
					return
				case <-historyTick.C:
					state := machine.State()
					if state.Phase != recording.PhaseIdle && state.Phase != recording.PhaseError {
						continue
					}
					if _, err := historyStore.CleanupHistory(cleanupContext, settingsStore.Get().HistoryRetentionDays); err != nil && cleanupContext.Err() == nil {
						log.Println("history cleanup:", err)
					}
				case <-diskTick.C:
					cleanDisk()
				}
			}
		}()
	}
	if historyStore != nil {
		hubApp.SetHistoryActions(hub.HistoryActions{
			OpenURL:     mygo.Shell.OpenExternal,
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
	floatUI = newFloatingUI(floatingActions{
		start:  func() { controller.start(true) },
		cancel: controller.cancel,
		finish: controller.finish,
		retry:  controller.retry,
		providers: func(service floating.IssueService) {
			mygo.RunOnMain(func() { hubApp.OpenProviders(string(service)); hubApp.Show() })
		},
		// ho(): permission:request microphone asks for access and opens
		// System Settings > Microphone when it is not granted.
		microphone: func() {
			go func() {
				if native.AudioRequestPermission() == 1 {
					return
				}
				if err := mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_Microphone"); err != nil {
					log.Println("open microphone settings:", err)
				}
			}()
		},
		// ho() Get help: page:open-url In + Us.
		microphoneHelp: func() {
			if err := mygo.Shell.OpenExternal("https://www.typeless.com/help/troubleshooting/microphone-unavailable"); err != nil {
				log.Println("open microphone help:", err)
			}
		},
		settings:            func() { mygo.RunOnMain(func() { hubApp.OpenMenu(hub.MenuSettings); hubApp.Show() }) },
		translationSettings: func() { mygo.RunOnMain(hubApp.OpenTranslationSettings) },
	})
	// Explicit user extension: preserve the two-line live transcript preview.
	floatUI.setLiveTranscript(cfg.ShowLiveTranscript)
	controller.floatUI = floatUI
	var microphoneHint microphoneNotice
	controller.onMicrophoneStarted = func(device string) {
		devices, _ := loadMicDevices()
		if label := microphoneHint.started(device, devices); label != "" {
			floatUI.set(func(b *floating.Bar) { b.ShowMicrophoneNotice(label, time.Now()) })
		}
	}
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
					permissions.refresh()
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
		if wordLearning != nil {
			wordLearning.Clear()
		}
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
			b.Shortcuts = floatingShortcuts(s)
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
	controller.onResult = func(result *recording.Result, generation uint64) {
		mygo.RunOnMain(func() {
			deliverResult(result, generation, controller.generation.Load, resultActions{
				language: cfg.Language,
				practice: hubApp.AcceptPracticeResult, refresh: hubApp.RefreshHistory,
				openURL: mygo.Shell.OpenExternal, answer: answers.Show,
			})
		})
	}
	mygo.App.OnQuit(func() { controller.feedback.Stop(false) })

	// Recheck ownership on the UI thread too: cancellation can happen
	// between the producer's session check and the queued window update.
	_ = machine.OnPartial(func(sessionID, text string) {
		mygo.RunOnMain(func() {
			state := machine.State()
			if state.Context.SessionID != sessionID || state.Phase != recording.PhaseRecording && state.Phase != recording.PhaseStarting {
				return
			}
			floatUI.setPartial(text)
		})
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
	handleShortcut := func(e native.KeyEvent) {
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
			machine.EnterPushToTalk()
		}
	}
	// The original renderer/hotkeys.ts serializes releases and hold timers
	// on its event loop. Preserve that ordering on the native UI thread.
	unsub := native.KeyboardOnKey(func(e native.KeyEvent) {
		mygo.RunOnMain(func() { handleShortcut(e) })
	})
	// Match SayRel's before-quit cleanup: detach the Go listener before
	// stopping the native monitor, which can emit a final cancelled key.
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		unsub()
		native.KeyboardStop()
	})
	permissionContext, stopPermissions := context.WithCancel(context.Background())
	permissionTicks := time.NewTicker(time.Second)
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		stopPermissions()
		permissionTicks.Stop()
	})

	if err := native.KeyboardStart(); err != nil {
		log.Println("keyboard:", err)
	}
	permissions.refresh()
	permissions.watch(permissionContext, permissionTicks.C, mygo.RunOnMain)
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
}
