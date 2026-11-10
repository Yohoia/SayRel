// Package settings implements Typeless 2.10.0's local preferences and the
// explicitly retained provider infrastructure. Persistence is owned by Store.
package settings

import (
	"regexp"
	"strings"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

// ColorMode mirrors Settings['appearancePreference'].
type ColorMode string

const (
	ColorModeLight  ColorMode = "light"
	ColorModeDark   ColorMode = "dark"
	ColorModeSystem ColorMode = "system"
)

// ShortcutStyle mirrors ShortcutStyle.
type ShortcutStyle string

const (
	ShortcutStyleHold   ShortcutStyle = "hold"
	ShortcutStyleToggle ShortcutStyle = "toggle"
)

// ShortcutBinding mirrors ShortcutBinding. Accelerator is the Electron
// accelerator string (for example "Fn", "RightShift", "Alt+Space").
type ShortcutBinding struct {
	Accelerator string        `json:"accelerator"`
	Style       ShortcutStyle `json:"style"`
	Enabled     bool          `json:"enabled"`
}

// ProviderSettings mirrors the legacy flat Settings['provider'] block. API
// keys are never persisted here; they come from the keychain and are omitted
// when the runtime settings are written to disk.
type ProviderSettings struct {
	Transcription   string `json:"transcription"`
	Refinement      string `json:"refinement"`
	BaseURL         string `json:"baseUrl"`
	APIKey          string `json:"apiKey"`
	Model           string `json:"model"`
	RefinementModel string `json:"refinementModel"`
}

type WindowRect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// WindowGeometry follows Typeless pa/windowSizeMap, including the display
// bounds used to reject positions saved on a disconnected display.
type WindowGeometry struct {
	WindowRect
	IsMaximized   bool        `json:"isMaximized"`
	DisplayBounds *WindowRect `json:"displayBounds,omitempty"`
}

// Settings mirrors the shared Settings interface. Optional strings use ""
// for null, matching the internal convention already used by flow.Config.
type Settings struct {
	LaunchAtLogin bool                      `json:"launchAtLogin"`
	ShowInDock    bool                      `json:"showInDock"`
	Language      string                    `json:"language"`
	AutoUpdate    bool                      `json:"autoUpdate"`
	WindowSizeMap map[string]WindowGeometry `json:"windowSizeMap,omitempty"`

	AppearancePreference ColorMode `json:"appearancePreference"`

	DictationMode              recording.Mode               `json:"dictationMode"`
	PushToTalk                 bool                         `json:"pushToTalk"`
	Shortcut                   ShortcutBinding              `json:"shortcut"`
	CommandShortcut            ShortcutBinding              `json:"commandShortcut"`
	DesktopCommandShortcut     ShortcutBinding              `json:"desktopCommandShortcut"`
	AskAnythingShortcut        ShortcutBinding              `json:"askAnythingShortcut"`
	TranslationShortcut        ShortcutBinding              `json:"translationShortcut"`
	AdditionalShortcuts        map[string][]ShortcutBinding `json:"additionalShortcuts"`
	TranslationTargetLanguages []string                     `json:"translationTargetLanguages"`
	TranslationTargetLanguage  string                       `json:"translationTargetLanguage"`
	InterfaceLanguageHistory   []string                     `json:"interfaceLanguageHistory,omitempty"`
	TranslationTargetHistory   []string                     `json:"translationTargetHistory,omitempty"`
	MuteWhileDictating         bool                         `json:"muteWhileDictating"`
	ShowLiveTranscript         bool                         `json:"showLiveTranscript"`
	MicDevice                  string                       `json:"micDevice"`
	AutoPunctuation            bool                         `json:"autoPunctuation"`
	AddTrailingSpace           bool                         `json:"addTrailingSpace"`
	PlaySoundOnRecord          bool                         `json:"playSoundOnRecord"`
	SoundVolume                float64                      `json:"soundVolume"`

	TranscriptionLanguage string   `json:"transcriptionLanguage"`
	AutoDetectLanguage    bool     `json:"autoDetectLanguage"`
	PreferredLanguages    []string `json:"preferredLanguages"`

	DictionaryModelLearning bool `json:"dictionaryModelLearning"` // Explicit opt-in to model analysis and automatic admission.
	DesktopCommandsEnabled  bool `json:"desktopCommandsEnabled"`

	HistoryEnabled        bool `json:"historyEnabled"`
	SaveAudio             bool `json:"saveAudio"`
	AudioRetentionDays    int  `json:"audioRetentionDays"`
	HistoryRetentionDays  int  `json:"historyRetentionDays"`
	SendScreenContext     bool `json:"sendScreenContext"`
	SendFocusedAppContext bool `json:"sendFocusedAppContext"`
	TelemetryEnabled      bool `json:"telemetryEnabled"`

	Provider                       ProviderSettings           `json:"provider"`
	ServiceProviders               providers.ServiceProviders `json:"serviceProviders"`
	WebSearch                      websearch.Config           `json:"webSearch"`
	ProviderCredentialsUnavailable []string                   `json:"providerCredentialsUnavailable"`

	OnboardingCompleted bool `json:"onboardingCompleted"`
	OnboardingStep      *int `json:"onboardingStep"`
	DefaultModeSelected bool `json:"defaultModeSelected"`
}

// Defaults follows Typeless main.index.deobf.js:4229, with local provider
// adapter fields where the original uses its hosted voice_flow service.
func Defaults() Settings {
	return Settings{
		LaunchAtLogin: true,
		ShowInDock:    true,
		Language:      "", // Resolve once from the system at startup (Typeless fo).
		AutoUpdate:    true,

		AppearancePreference: ColorModeSystem,

		DictationMode:              recording.ModeVoiceTranscript,
		PushToTalk:                 true,
		Shortcut:                   ShortcutBinding{Accelerator: "Fn", Style: ShortcutStyleToggle, Enabled: true},
		CommandShortcut:            ShortcutBinding{Style: ShortcutStyleToggle},
		DesktopCommandShortcut:     ShortcutBinding{Style: ShortcutStyleToggle},
		AskAnythingShortcut:        ShortcutBinding{Accelerator: "Fn+Space", Style: ShortcutStyleToggle, Enabled: true},
		TranslationShortcut:        ShortcutBinding{Accelerator: "Fn+LeftShift", Style: ShortcutStyleToggle, Enabled: true},
		AdditionalShortcuts:        map[string][]ShortcutBinding{},
		TranslationTargetLanguages: []string{},
		TranslationTargetLanguage:  "",
		MuteWhileDictating:         true,
		ShowLiveTranscript:         true, // Explicitly requested extension.
		AutoPunctuation:            true,
		AddTrailingSpace:           true,
		PlaySoundOnRecord:          true,
		SoundVolume:                0.4,

		AutoDetectLanguage: false,
		PreferredLanguages: []string{},

		DesktopCommandsEnabled: false,

		HistoryEnabled:       true,
		SaveAudio:            true,
		AudioRetentionDays:   0,
		HistoryRetentionDays: 0,
		// Typeless collects visible screen text by default and has no switch.
		SendScreenContext:     true,
		SendFocusedAppContext: true,
		TelemetryEnabled:      false,

		Provider: ProviderSettings{
			Transcription:   "openai-compatible",
			Refinement:      "openai-compatible",
			BaseURL:         "https://api.openai.com/v1",
			Model:           "whisper-1",
			RefinementModel: "gpt-4o-mini",
		},
		ServiceProviders:               providers.ServiceProviders{Profiles: []providers.Profile{}},
		ProviderCredentialsUnavailable: []string{},

		OnboardingCompleted: false,
		OnboardingStep:      nil,
		DefaultModeSelected: false,
	}
}

// MergeSettings overlays a persisted settings object over the defaults,
// mirroring mergeSettings. persisted is always a complete object in this
// version (the store writes the full sanitized settings), so nested values
// are normalized rather than merged field-by-field. A nil persisted value
// returns the defaults unchanged.
func MergeSettings(persisted *Settings) Settings {
	out := Defaults()
	if persisted == nil {
		return out
	}
	out = *persisted

	out.Provider = normalizeProvider(out.Provider)
	out.Shortcut = normalizeBinding(out.Shortcut)
	out.CommandShortcut = normalizeBinding(out.CommandShortcut)
	out.DesktopCommandShortcut = normalizeBinding(out.DesktopCommandShortcut)
	out.AskAnythingShortcut = normalizeBinding(out.AskAnythingShortcut)
	out.TranslationShortcut = normalizeBinding(out.TranslationShortcut)
	// The translation default was "Fn+Shift" before it matched Typeless nn
	// (darwin translationMode "Fn+LeftShift"). Recording always produces
	// sided names, so only the old default carries the bare "Shift".
	if out.TranslationShortcut.Accelerator == "Fn+Shift" {
		out.TranslationShortcut.Accelerator = "Fn+LeftShift"
	}
	out.AdditionalShortcuts = normalizeAdditionalShortcuts(out.AdditionalShortcuts)
	// Typeless has no screen-text switch and always collects it. Earlier
	// builds persisted the old false default without any UI to change it.
	out.SendScreenContext = true

	targets := out.TranslationTargetLanguages
	if targets == nil {
		targets = []string{out.TranslationTargetLanguage}
	}
	out.TranslationTargetLanguages, out.TranslationTargetLanguage =
		NormalizeTranslationTargets(targets, out.TranslationTargetLanguage)

	if out.PreferredLanguages == nil {
		out.PreferredLanguages = []string{}
	}
	if out.ServiceProviders.Profiles == nil {
		out.ServiceProviders.Profiles = []providers.Profile{}
	}
	if out.ProviderCredentialsUnavailable == nil {
		out.ProviderCredentialsUnavailable = []string{}
	}

	return out
}

// Clone returns a deep copy so callers can mutate the result without
// affecting the store cache. It mirrors the deep-copy discipline already
// used by flow.Config.Clone.
func (s Settings) Clone() Settings {
	out := s
	if s.WindowSizeMap != nil {
		out.WindowSizeMap = make(map[string]WindowGeometry, len(s.WindowSizeMap))
		for key, value := range s.WindowSizeMap {
			if value.DisplayBounds != nil {
				bounds := *value.DisplayBounds
				value.DisplayBounds = &bounds
			}
			out.WindowSizeMap[key] = value
		}
	}
	out.WebSearch = s.WebSearch.Clone()
	out.PreferredLanguages = append([]string(nil), s.PreferredLanguages...)
	out.TranslationTargetLanguages = append([]string(nil), s.TranslationTargetLanguages...)
	out.InterfaceLanguageHistory = append([]string(nil), s.InterfaceLanguageHistory...)
	out.TranslationTargetHistory = append([]string(nil), s.TranslationTargetHistory...)
	out.ProviderCredentialsUnavailable = append([]string(nil), s.ProviderCredentialsUnavailable...)
	out.AdditionalShortcuts = cloneAdditionalShortcuts(s.AdditionalShortcuts)
	out.ServiceProviders = cloneServiceProviders(s.ServiceProviders)
	if s.OnboardingStep != nil {
		step := *s.OnboardingStep
		out.OnboardingStep = &step
	}
	return out
}

func cloneAdditionalShortcuts(m map[string][]ShortcutBinding) map[string][]ShortcutBinding {
	if m == nil {
		return nil
	}
	out := make(map[string][]ShortcutBinding, len(m))
	for key, bindings := range m {
		out[key] = append([]ShortcutBinding(nil), bindings...)
	}
	return out
}

func cloneServiceProviders(in providers.ServiceProviders) providers.ServiceProviders {
	out := providers.ServiceProviders{
		Profiles:      append([]providers.Profile(nil), in.Profiles...),
		Transcription: cloneSelection(in.Transcription),
		Refinement:    cloneSelection(in.Refinement),
	}
	for i := range out.Profiles {
		out.Profiles[i].Models = append([]string(nil), out.Profiles[i].Models...)
	}
	return out
}

func cloneSelection(s *providers.Selection) *providers.Selection {
	if s == nil {
		return nil
	}
	copy := *s
	return &copy
}

var fnKeyRe = regexp.MustCompile(`^(?i:KeyCode(?:179|63)|Globe)$`)

// NormalizeShortcut mirrors normalizeShortcut: collapse the native Fn key
// identifiers to "Fn" and de-duplicate keys while preserving order.
func NormalizeShortcut(accelerator string) string {
	if accelerator == "" {
		return ""
	}
	seen := make(map[string]bool, 4)
	out := make([]string, 0, 4)
	for _, key := range strings.Split(accelerator, "+") {
		if fnKeyRe.MatchString(key) {
			key = "Fn"
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return strings.Join(out, "+")
}

// NormalizeTranslationTargets mirrors normalizeTranslationTargets: keep at
// most three unique non-empty targets. An empty list stays empty, matching
// Typeless translationModeTargetLanguageCodes; no implicit English target.
func NormalizeTranslationTargets(targets []string, current string) ([]string, string) {
	seen := make(map[string]bool, 4)
	unique := make([]string, 0, 3)
	for _, value := range targets {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		unique = append(unique, value)
		if len(unique) == 3 {
			break
		}
	}
	if len(unique) == 0 {
		return unique, ""
	}
	language := current
	if !contains(unique, current) {
		language = unique[0]
	}
	return unique, language
}

func normalizeProvider(p ProviderSettings) ProviderSettings {
	p.APIKey = ""
	p.Transcription = migrateCloudName(p.Transcription)
	p.Refinement = migrateCloudName(p.Refinement)
	return p
}

func migrateCloudName(name string) string {
	if name == "offkey-cloud" {
		return "sayrel-cloud"
	}
	return name
}

func normalizeBinding(b ShortcutBinding) ShortcutBinding {
	b.Accelerator = NormalizeShortcut(b.Accelerator)
	// Typeless stores key combinations, not a per-binding hold/toggle mode.
	// Its unified gesture uses a tap to start/stop and a 600ms hold hint.
	b.Style = ShortcutStyleToggle
	return b
}

func normalizeAdditionalShortcuts(m map[string][]ShortcutBinding) map[string][]ShortcutBinding {
	if m == nil {
		return map[string][]ShortcutBinding{}
	}
	for key, bindings := range m {
		for i := range bindings {
			bindings[i] = normalizeBinding(bindings[i])
		}
		m[key] = bindings
	}
	return m
}

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

// ShortcutKeys mirrors SHORTCUT_KEYS from settingsControls.ts, limited to the
// features the hub edits.
var ShortcutKeys = []string{"shortcut", "translationShortcut", "askAnythingShortcut"}

func (s *Settings) binding(key string) *ShortcutBinding {
	switch key {
	case "shortcut":
		return &s.Shortcut
	case "translationShortcut":
		return &s.TranslationShortcut
	case "askAnythingShortcut":
		return &s.AskAnythingShortcut
	case "desktopCommandShortcut":
		return &s.DesktopCommandShortcut
	}
	return nil
}

// BindingsFor mirrors bindingsFor: the main binding, then the additional
// ones, keeping only enabled bindings with an accelerator.
func BindingsFor(s Settings, key string) []ShortcutBinding {
	main := s.binding(key)
	if main == nil {
		return nil
	}
	var out []ShortcutBinding
	for _, b := range append([]ShortcutBinding{*main}, s.AdditionalShortcuts[key]...) {
		if b.Enabled && b.Accelerator != "" {
			out = append(out, b)
		}
	}
	return out
}

// Accelerators returns BindingsFor's accelerators.
func Accelerators(s Settings, key string) []string {
	var out []string
	for _, b := range BindingsFor(s, key) {
		out = append(out, b.Accelerator)
	}
	return out
}

// SetAccelerators mirrors the SayRel ShortcutEditor save: the first binding
// becomes the main one (or the main one is disabled when none is left) and
// the rest go to AdditionalShortcuts. A binding keeps its style when its
// accelerator was already bound; new ones are toggle bindings.
func (s *Settings) SetAccelerators(key string, accelerators []string) {
	main := s.binding(key)
	if main == nil {
		return
	}
	styles := map[string]ShortcutStyle{}
	for _, b := range BindingsFor(*s, key) {
		styles[b.Accelerator] = b.Style
	}
	next := make([]ShortcutBinding, 0, len(accelerators))
	for _, acc := range accelerators {
		if acc == "" {
			continue
		}
		style, ok := styles[acc]
		if !ok {
			style = ShortcutStyleToggle
		}
		next = append(next, ShortcutBinding{Accelerator: acc, Style: style, Enabled: true})
	}
	if s.AdditionalShortcuts == nil {
		s.AdditionalShortcuts = map[string][]ShortcutBinding{}
	}
	if len(next) == 0 {
		main.Enabled = false
		s.AdditionalShortcuts[key] = []ShortcutBinding{}
		return
	}
	*main = next[0]
	s.AdditionalShortcuts[key] = next[1:]
}
