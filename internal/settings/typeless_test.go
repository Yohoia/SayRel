package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypelessDefaultsAndRemovedWritingSettings(t *testing.T) {
	d := Defaults()
	if !d.LaunchAtLogin || !d.ShowLiveTranscript || d.AutoDetectLanguage || len(d.TranslationTargetLanguages) != 0 || d.TranslationTargetLanguage != "" || d.AudioRetentionDays != 0 {
		t.Fatalf("defaults differ from Typeless: %+v", d)
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	// Missing boolean fields inherit defaults; explicit user false survives.
	raw := `{"settings":{"language":"zh-CN","launchAtLogin":false,"polishLevel":"raw","writingStyle":"formal","customInstructions":"legacy instruction","dictionaryLearning":true}}`
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(path)
	got := store.Get()
	if got.LaunchAtLogin || !got.ShowInDock || !got.HistoryEnabled || got.Language != "zh-CN" || got.DictionaryModelLearning {
		t.Fatalf("partial document merge: %+v", got)
	}
	if err := store.Save(got); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"polishLevel", "writingStyle", "customInstructions", "dictionaryLearning"} {
		if strings.Contains(string(data), `"`+key+`"`) {
			t.Fatalf("removed setting persisted: %s", key)
		}
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
}

func TestLanguageHistoriesAndWindowGeometrySurviveRestartWithoutAliasing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := NewStore(path)
	next := store.Get()
	next.Language = "ja"
	next.InterfaceLanguageHistory = []string{"ja", "en", "zh-CN"}
	next.TranslationTargetHistory = []string{"fr-FR", "ja"}
	next.WindowSizeMap = map[string]WindowGeometry{"SayRel": {WindowRect: WindowRect{X: 100, Y: 100, Width: 1200, Height: 800}, DisplayBounds: &WindowRect{Width: 1920, Height: 1080}}}
	next.Shortcut.Style = ShortcutStyleHold
	if err := store.Save(next); err != nil {
		t.Fatal(err)
	}
	next.InterfaceLanguageHistory[0] = "broken"
	next.WindowSizeMap["SayRel"].DisplayBounds.Width = 0
	got := NewStore(path).Get()
	if got.Language != "ja" || got.InterfaceLanguageHistory[0] != "ja" || got.TranslationTargetHistory[0] != "fr-FR" || got.WindowSizeMap["SayRel"].DisplayBounds.Width != 1920 || got.Shortcut.Style != ShortcutStyleToggle {
		t.Fatalf("restart lost original preferences: %+v", got)
	}
	copy := got.Clone()
	copy.TranslationTargetHistory[0] = "broken"
	copy.WindowSizeMap["SayRel"].DisplayBounds.Width = 0
	if got.TranslationTargetHistory[0] != "fr-FR" || got.WindowSizeMap["SayRel"].DisplayBounds.Width != 1920 {
		t.Fatal("settings clone shares language or geometry memory")
	}
}
