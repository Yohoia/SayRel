package hub

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/flow"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/providers"
)

func TestPagesRender(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	out := os.Getenv("SAYREL_SHOTS")
	for _, dark := range []bool{false, true} {
		mode := "light"
		if dark {
			mode = "dark"
		}
		a := NewApp()
		a.SetSettings(SettingsView{HistoryEnabled: true, DictationShortcut: "Fn", TranslationShortcut: "Fn+Shift", AskAnythingShortcut: "Fn+Space", TranslationTargets: []string{"en"}, MicDevices: []MicDevice{{ID: "built-in", Label: "MacBook Pro Microphone"}}})
		a.SetVersion("0.1.0")
		a.SetProviders(flow.ProviderPresets("", ""), func(providers.ServiceProviders) error { return nil })
		tt := ui.NewTester(a.View, 1080, 750)
		tt.SetLocale("zh-CN")
		tt.SetDark(dark)
		tt.Advance(time.Second)
		for _, route := range []Route{RouteHistory, RouteDictionary} {
			a.SetRoute(route)
			tt.Frame()
			save(t, out, route+"-empty-"+mode, tt)
		}
		for _, menu := range []Menu{MenuSettings, MenuProviders, MenuPersonal, MenuAbout, MenuHelp} {
			a.OpenMenu(menu)
			tt.Frame()
			save(t, out, menu+"-"+mode, tt)
			if menu == MenuSettings || menu == MenuProviders {
				tt.Scroll(800, 500, 0, 3000)
				tt.Frame()
				save(t, out, menu+"-bottom-"+mode, tt)
			}
			if tt.HasText("账户") || tt.HasText("云同步") || tt.HasText("订阅") {
				t.Errorf("%s: excluded account/cloud controls present", menu)
			}
		}
		a.OpenMenu(MenuProviders)
		a.openProvider(a.providers.Profiles[1], "deepseek-flash")
		tt.Frame()
		save(t, out, "provider-editor-"+mode, tt)
		tt.Scroll(750, 450, 0, 3000)
		tt.Frame()
		save(t, out, "provider-editor-bottom-"+mode, tt)
		a.providerDialog = false
		a.modalOpen = false
		a.SetRoute(RouteDictionary)
		a.words = []history.DictionaryEntry{{ID: "1", Word: "SayRel", Source: "manual"}, {ID: "2", Word: "Typeless", Source: "auto"}, {ID: "3", Word: "DeepSeek", Source: "manual"}, {ID: "4", Word: "阿里云", Source: "manual"}}
		tt.Frame()
		save(t, out, "dictionary-filled-"+mode, tt)
		a.records = []history.Record{{ID: "1", CreatedAt: time.Now().Format(time.RFC3339Nano), Status: history.StatusCompleted, Mode: "voice_transcript", RefinedText: "今天的项目进度已经整理好了，我们下午一起确认。"}, {ID: "2", CreatedAt: time.Now().Add(-time.Hour).Format(time.RFC3339Nano), Status: history.StatusCompleted, Mode: "translation", RefinedText: "The project update is ready for review."}}
		a.route = RouteHistory
		tt.Frame()
		save(t, out, "history-filled-"+mode, tt)
		a.OpenMenu(MenuProviders)
		a.providerTab = 1
		tt.Frame()
		save(t, out, "providers-refinement-"+mode, tt)
		tt.Scroll(800, 500, 0, 3000)
		tt.Frame()
		save(t, out, "providers-refinement-bottom-"+mode, tt)
		tt.SetSize(750, 520)
		a.OpenMenu(MenuProviders)
		tt.Frame()
		save(t, out, "providers-small-"+mode, tt)
		a.openProvider(providers.Presets[len(providers.Presets)-1].Profile(), "")
		tt.Frame()
		save(t, out, "whisper-small-"+mode, tt)
		tt.Scroll(500, 300, 0, 3000)
		tt.Frame()
		save(t, out, "whisper-small-bottom-"+mode, tt)
		a.providerDialog = false
		tt.SetSize(1080, 750)
		a.settings.Language = "en"
		tt.SetLocale("en")
		a.OpenMenu(MenuSettings)
		tt.Frame()
		save(t, out, "settings-en-"+mode, tt)
	}
}

func TestDisabledProviderDoesNotClearAnotherDefault(t *testing.T) {
	a := NewApp()
	state := flow.ProviderPresets("", "")
	other := providers.Presets[0].Profile()
	other.Enabled = true
	state.Profiles = append(state.Profiles, other)
	state.Refinement = &providers.Selection{ProviderID: other.ID, Model: other.Models[0]}
	a.SetProviders(state, func(providers.ServiceProviders) error { return nil })
	a.openProvider(state.Profiles[1], state.Profiles[1].Models[0])
	a.providerDraft.Enabled = false
	a.saveProvider()
	if a.providerDialog || a.providers.Refinement == nil || a.providers.Refinement.ProviderID != other.ID {
		t.Fatalf("cleared other selection: %+v %s", a.providers.Refinement, a.providerError)
	}
}

func TestSettingsFailureRollsBackAndKeepsFeedback(t *testing.T) {
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN", TranslationTargets: []string{"en"}})
	a.SetOnChange(func(SettingsView) error { return errors.New("磁盘不可写") })
	a.settings.Language = "en"
	a.settings.TranslationTargets[0] = "ja"
	if err := a.commitSettings(); err == nil || a.settings.Language != "zh-CN" || a.settings.TranslationTargets[0] != "en" || a.settingsError == "" {
		t.Fatal("save failure left misleading settings")
	}
}

func TestCSVPreviewAndPersistence(t *testing.T) {
	words, err := parseDictionaryCSV("words.csv", []byte("\uFEFF SayRel\n\"a,b\"\nSayRel\n,,\nTypeless,\n"))
	if err != nil || len(words) != 3 || words[1] != "a,b" {
		t.Fatal(words, err)
	}
	for _, input := range []struct{ name, content string }{{"words.txt", "x"}, {"words.csv", "a,b"}, {"words.csv", "\x00"}, {"words.csv", "\"broken"}} {
		if _, err := parseDictionaryCSV(input.name, []byte(input.content)); err == nil {
			t.Fatal("accepted invalid CSV")
		}
	}
	db, err := history.Open(context.Background(), filepath.Join(t.TempDir(), "dictionary.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a := NewApp()
	a.SetLibrary(db)
	a.importDialog = true
	a.importWords = words
	a.submitDictionaryImport()
	if a.importDialog || len(a.words) != 3 {
		t.Fatal(a.importError, a.words)
	}
	for _, word := range a.words {
		if word.Source != "csv" {
			t.Fatal(word)
		}
	}
}

func TestProviderEditorSaveAndReopen(t *testing.T) {
	a := NewApp()
	var persisted providers.ServiceProviders
	a.SetProviders(providers.ServiceProviders{}, func(state providers.ServiceProviders) error { persisted = state; return nil })
	p := providers.Presets[5].Profile()
	p.Enabled = true
	p.APIKey = "unit-test"
	p.Name = "  Saved provider  "
	a.openProvider(p, p.Models[1])
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	if err := tt.Click("保存配置"); err != nil {
		t.Fatal(err)
	}
	if a.providerDialog || a.confirmation.open || len(persisted.Profiles) != 1 || persisted.Refinement == nil || persisted.Refinement.Model != p.Models[1] {
		t.Fatalf("save did not close and activate model: %s", a.providerError)
	}
	if persisted.Profiles[0].Name != "Saved provider" {
		t.Fatal("profile not normalized")
	}
	reopened := NewApp()
	reopened.SetProviders(persisted, nil)
	reopened.openProvider(persisted.Profiles[0], "")
	if reopened.providerModel != p.Models[1] {
		t.Fatal("preferred model lost on reopening")
	}
	a.providerResults = make(chan providerResult, 1)
	a.providerGeneration = 10
	a.providerError = ""
	a.providerResults <- providerResult{generation: 9, message: "stale result"}
	tt.Frame()
	if a.providerError != "" {
		t.Fatal("old async test result applied to new configuration")
	}
}

type failingAddLibrary struct {
	*history.Store
	fail bool
}

func (s *failingAddLibrary) AddDictionary(ctx context.Context, word, source string, language *string) (history.DictionaryEntry, error) {
	if s.fail {
		return history.DictionaryEntry{}, errors.New("保存失败")
	}
	return s.Store.AddDictionary(ctx, word, source, language)
}

func TestDictionaryPersistenceAndFailure(t *testing.T) {
	ctx := context.Background()
	db, err := history.Open(ctx, filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := &failingAddLibrary{Store: db}
	a := NewApp()
	a.SetLibrary(store)
	a.SetRoute(RouteDictionary)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	if err := tt.Click("新词汇"); err != nil {
		t.Fatal(err)
	}
	a.wordDraft = "SayRel"
	tt.Frame()
	if err := tt.Click("添加词汇"); err != nil {
		t.Fatal(err)
	}
	if a.wordDialog || len(a.words) != 1 || a.words[0].Word != "SayRel" {
		t.Fatalf("word not saved: %v", a.words)
	}
	// Reload through a new app to verify this is persisted, not UI-only.
	reopened := NewApp()
	reopened.SetLibrary(store)
	if len(reopened.words) != 1 {
		t.Fatal("saved word not read back")
	}
	store.fail = true
	a.wordDraft = "保留输入"
	a.wordDialog = true
	tt.Frame()
	if err := tt.Click("添加词汇"); err != nil {
		t.Fatal(err)
	}
	if !a.wordDialog || a.wordDraft != "保留输入" || a.wordError == "" {
		t.Fatal("failed save lost input or closed editor")
	}
}

func TestProviderSaveFailurePreservesDraft(t *testing.T) {
	a := NewApp()
	state := flow.ProviderPresets("", "")
	a.SetProviders(state, func(providers.ServiceProviders) error { return errors.New("钥匙串不可用") })
	a.openProvider(state.Profiles[1], "deepseek-flash")
	a.providerDraft.Name = "保留配置"
	a.saveProvider()
	if !a.providerDialog || a.providerDraft.Name != "保留配置" || a.providerError == "" {
		t.Fatal("failed save discarded configuration")
	}
	if a.providers.Profiles[1].Name != "DeepSeek" {
		t.Fatal("failed save changed active providers")
	}
}
