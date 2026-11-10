package hub

import (
	"context"
	"errors"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func TestAutomaticLearningAppearsInDictionaryWithoutCandidateUI(t *testing.T) {
	resources, err := filepath.Abs(filepath.Join("..", "..", "resources"))
	if err != nil {
		t.Fatal(err)
	}
	mygo.App.SetPath(mygo.PathResources, resources)
	db, err := history.Open(context.Background(), filepath.Join(t.TempDir(), "words.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var edited atomic.Bool
	var nanos atomic.Int64
	nanos.Store(time.Now().UnixNano())
	reads := make(chan bool, 16)
	learned := make(chan []learning.LearnedWord, 1)
	const before = "We should ask Typeless about the update."
	const after = "We should ask SayRel about the update."
	m := learning.NewManager(learning.Options{Dictionary: db, InitialDelay: time.Millisecond, PollInterval: 2 * time.Millisecond,
		Now: func() time.Time { return time.Unix(0, nanos.Load()) },
		ReadInput: func(int32) *insertion.InputSnapshot {
			value := before
			changed := edited.Load()
			if changed {
				value = after
			}
			select {
			case reads <- changed:
			default:
			}
			return &insertion.InputSnapshot{TargetID: "editor", HasFocus: true, Value: value}
		},
		ModelConfig: func() learning.ModelConfig {
			return learning.ModelConfig{Enabled: true, Key: "test", Analyze: func(context.Context, string, string) ([]string, error) { return []string{"SayRel"}, nil }}
		},
		OnLearned: func(words []learning.LearnedWord) { learned <- words },
	})
	defer m.Clear()
	m.TrackInsertedDictation(learning.TrackInput{RequestID: "model", Before: insertion.InputSnapshot{TargetID: "editor"}, Inserted: before})
	waitReads := func(want bool) {
		t.Helper()
		for count := 0; count < 2; {
			select {
			case got := <-reads:
				if got == want {
					count++
				}
			case <-time.After(time.Second):
				t.Fatal("observer did not read expected input")
			}
		}
	}
	waitReads(false)
	edited.Store(true)
	waitReads(true)
	nanos.Add(int64(16 * time.Second))
	var words []learning.LearnedWord
	select {
	case words = <-learned:
	case <-time.After(time.Second):
		t.Fatal("automatic learning did not complete")
	}
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN", DictionaryModelLearning: true})
	a.SetLibrary(db)
	a.SetRoute(RouteDictionary)
	a.RefreshDictionaryLearning()
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if len(a.words) != 1 || tt.HasText("建议词汇") || tt.HasText("添加词汇") || len(words) != 1 {
		t.Fatal("automatic dictionary was not the only learning UI", tt.Texts())
	}
	if err := m.UndoLearnedWord(words[0].ID); err != nil {
		t.Fatal(err)
	}
	a.RefreshDictionaryLearning()
	tt.Frame()
	stored, _ := db.ListDictionary(context.Background())
	if len(stored) != 0 {
		t.Fatal("undo kept word", stored)
	}
	if _, created, err := db.AddLearnedDictionary(context.Background(), "SayRel"); err != nil || created {
		t.Fatal("undo did not persist rejection", created, err)
	}
}

func TestOnlyAutomaticLearningSwitchPersistsAndRollsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store := settings.NewStore(path)
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN"})
	fail := false
	a.SetOnChange(func(v SettingsView) error {
		if fail {
			return errors.New("学习设置保存失败")
		}
		next := store.Get()
		next.DictionaryModelLearning = v.DictionaryModelLearning
		return store.Save(next)
	})
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	tt.Scroll(800, 500, 0, 3000)
	tt.Frame()
	if tt.HasText("从编辑中学习词汇") || tt.HasText("使用模型自动学习热词") {
		t.Fatal("legacy dual-mode UI remains")
	}
	if store.Get().DictionaryModelLearning {
		t.Fatal("model enabled by default")
	}
	if err := tt.Click("自动学习热词开关"); err != nil {
		t.Fatal(err)
	}
	if !settings.NewStore(path).Get().DictionaryModelLearning {
		t.Fatal("single switch did not persist")
	}
	fail = true
	if err := tt.Click("自动学习热词开关"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.DictionaryModelLearning || a.settingsError != "学习设置保存失败" {
		t.Fatal("save failure did not roll back")
	}
}

func TestLiquidTypeLearningSettingsShots(t *testing.T) {
	if os.Getenv("SAYREL_SHOTS") == "" {
		t.Skip("screenshots require SAYREL_SHOTS")
	}
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1080, 750} {
			a := NewApp()
			a.SetSettings(SettingsView{Language: "zh-CN", DictionaryModelLearning: true})
			a.OpenMenu(MenuSettings)
			tt := ui.NewTester(a.View, width, 520)
			tt.SetLocale("zh-CN")
			tt.SetDark(dark)
			tt.Frame()
			tt.Scroll(float32(width)-100, 350, 0, 3000)
			tt.Frame()
			name := "light"
			if dark {
				name = "dark"
			}
			if width == 750 {
				name += "-narrow"
			}
			save(t, os.Getenv("SAYREL_SHOTS"), "liquidtype-settings-"+name, tt)
		}
	}
}
