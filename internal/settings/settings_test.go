package settings

import (
	"reflect"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

func TestDefaults(t *testing.T) {
	d := Defaults()
	if !d.ShowInDock {
		t.Fatalf("ShowInDock = false, want true")
	}
	if d.Language != "en" {
		t.Fatalf("Language = %q, want en", d.Language)
	}
	if d.AppearancePreference != ColorModeSystem {
		t.Fatalf("AppearancePreference = %q, want system", d.AppearancePreference)
	}
	if d.DictationMode != recording.ModeVoiceTranscript {
		t.Fatalf("DictationMode = %q, want voice_transcript", d.DictationMode)
	}
	if d.Shortcut != (ShortcutBinding{Accelerator: "Fn", Style: ShortcutStyleToggle, Enabled: true}) {
		t.Fatalf("Shortcut = %+v", d.Shortcut)
	}
	if d.AskAnythingShortcut.Accelerator != "Fn+Space" || d.TranslationShortcut.Accelerator != "Fn+LeftShift" {
		t.Fatalf("reference shortcuts = %q / %q", d.AskAnythingShortcut.Accelerator, d.TranslationShortcut.Accelerator)
	}
	if d.SoundVolume != 0.6 {
		t.Fatalf("SoundVolume = %v, want 0.6", d.SoundVolume)
	}
	if !d.HistoryEnabled || !d.SaveAudio || d.AudioRetentionDays != 30 || d.HistoryRetentionDays != 0 {
		t.Fatalf("history defaults = %+v", d)
	}
	if d.Provider.BaseURL != "https://api.openai.com/v1" {
		t.Fatalf("provider base URL = %q", d.Provider.BaseURL)
	}
	if d.ServiceProviders.Profiles == nil {
		t.Fatalf("ServiceProviders.Profiles = nil, want empty slice")
	}
}

func TestMergeNilReturnsDefaults(t *testing.T) {
	if got := MergeSettings(nil); !reflect.DeepEqual(got, Defaults()) {
		t.Fatalf("MergeSettings(nil) = %+v, want defaults", got)
	}
}

func TestMergeNormalizes(t *testing.T) {
	persisted := Defaults()
	persisted.Shortcut.Accelerator = "KeyCode179+Shift+Shift"
	persisted.TranslationTargetLanguages = []string{"zh", "zh", "en", "fr"}
	persisted.TranslationTargetLanguage = "fr"
	persisted.Provider.APIKey = "secret"
	persisted.Provider.Transcription = "offkey-cloud"
	persisted.PolishLevel = "bad"
	persisted.WritingStyle = "formal"

	got := MergeSettings(&persisted)

	if got.Shortcut.Accelerator != "Fn+Shift" {
		t.Fatalf("Shortcut.Accelerator = %q, want Fn+Shift", got.Shortcut.Accelerator)
	}
	if want := []string{"zh", "en", "fr"}; !reflect.DeepEqual(got.TranslationTargetLanguages, want) {
		t.Fatalf("TranslationTargetLanguages = %v, want %v", got.TranslationTargetLanguages, want)
	}
	if got.TranslationTargetLanguage != "fr" {
		t.Fatalf("TranslationTargetLanguage = %q, want fr", got.TranslationTargetLanguage)
	}
	if got.Provider.APIKey != "" {
		t.Fatalf("Provider.APIKey = %q, want empty", got.Provider.APIKey)
	}
	if got.Provider.Transcription != "sayrel-cloud" {
		t.Fatalf("Provider.Transcription = %q, want sayrel-cloud", got.Provider.Transcription)
	}
	if got.PolishLevel != "light" {
		t.Fatalf("PolishLevel = %q, want light", got.PolishLevel)
	}
	if got.WritingStyle != "formal" {
		t.Fatalf("WritingStyle = %q, want formal", got.WritingStyle)
	}
}

func TestMergeKeepsServiceProviders(t *testing.T) {
	persisted := Defaults()
	persisted.ServiceProviders = providers.ServiceProviders{
		Profiles: []providers.Profile{{ID: "asr-aliyun_qwen"}},
	}
	got := MergeSettings(&persisted)
	if len(got.ServiceProviders.Profiles) != 1 || got.ServiceProviders.Profiles[0].ID != "asr-aliyun_qwen" {
		t.Fatalf("ServiceProviders = %+v", got.ServiceProviders)
	}
}

func TestNormalizeShortcut(t *testing.T) {
	cases := map[string]string{
		"Fn":                 "Fn",
		"KeyCode179":         "Fn",
		"Globe":              "Fn",
		"KeyCode63":          "Fn",
		"Fn+Shift+Shift":     "Fn+Shift",
		"Shift+Fn":           "Shift+Fn",
		"Alt+Space":          "Alt+Space",
		"":                   "",
		"KeyCode179+Control": "Fn+Control",
	}
	for in, want := range cases {
		if got := NormalizeShortcut(in); got != want {
			t.Fatalf("NormalizeShortcut(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeTranslationTargets(t *testing.T) {
	t.Run("dedupe and cap", func(t *testing.T) {
		langs, current := NormalizeTranslationTargets([]string{"zh", "zh", "en", "fr"}, "fr")
		if want := []string{"zh", "en", "fr"}; !reflect.DeepEqual(langs, want) || current != "fr" {
			t.Fatalf("got %v / %q, want %v / fr", langs, current, want)
		}
	})
	t.Run("fallback when current missing", func(t *testing.T) {
		langs, current := NormalizeTranslationTargets([]string{"zh", "en"}, "de")
		if want := []string{"zh", "en"}; !reflect.DeepEqual(langs, want) || current != "zh" {
			t.Fatalf("got %v / %q, want %v / zh", langs, current, want)
		}
	})
	t.Run("empty targets fallback", func(t *testing.T) {
		langs, current := NormalizeTranslationTargets([]string{""}, "")
		if want := []string{"en"}; !reflect.DeepEqual(langs, want) || current != "en" {
			t.Fatalf("got %v / %q, want %v / en", langs, current, want)
		}
	})
}

func TestMergeMigratesTranslationDefault(t *testing.T) {
	persisted := Defaults()
	persisted.TranslationShortcut.Accelerator = "Fn+Shift"
	if got := MergeSettings(&persisted).TranslationShortcut.Accelerator; got != "Fn+LeftShift" {
		t.Fatalf("old translation default migrated to %q, want Fn+LeftShift", got)
	}
	persisted.TranslationShortcut.Accelerator = "Fn+RightShift"
	if got := MergeSettings(&persisted).TranslationShortcut.Accelerator; got != "Fn+RightShift" {
		t.Fatalf("recorded shortcut changed to %q", got)
	}
}

func TestShortcutAccelerators(t *testing.T) {
	s := Defaults()
	s.SetAccelerators("shortcut", []string{"Fn", "RightAlt"})
	if got := Accelerators(s, "shortcut"); !reflect.DeepEqual(got, []string{"Fn", "RightAlt"}) {
		t.Fatalf("Accelerators = %v", got)
	}
	if s.AdditionalShortcuts["shortcut"][0].Style != ShortcutStyleToggle {
		t.Fatalf("new binding style = %q", s.AdditionalShortcuts["shortcut"][0].Style)
	}
	s.SetAccelerators("translationShortcut", nil)
	if s.TranslationShortcut.Enabled || len(Accelerators(s, "translationShortcut")) != 0 {
		t.Fatalf("empty list must disable the feature: %+v", s.TranslationShortcut)
	}
}

// Typeless always collects visible screen text and has no switch; settings
// saved with the earlier false default are normalized on load.
func TestSendScreenContextFollowsTypelessDefault(t *testing.T) {
	if !Defaults().SendScreenContext {
		t.Fatal("default must collect screen text")
	}
	saved := Defaults()
	saved.SendScreenContext = false
	if !MergeSettings(&saved).SendScreenContext {
		t.Fatal("persisted false must migrate to the Typeless default")
	}
}
