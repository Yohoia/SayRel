package hub

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

// Generate the candidate through the actual tracker, with only the input
// reader and key subscription replaced. No native keys or user data are used.
func dictionaryLearningFixture(t *testing.T) (*App, *learning.Manager, *history.Store, *ui.Tester) {
	t.Helper()
	db, err := history.Open(context.Background(), filepath.Join(t.TempDir(), "words.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	var edited atomic.Bool
	first, changed := make(chan struct{}), make(chan struct{}, 4)
	var once sync.Once
	var key func(learning.KeyEvent)
	m := learning.NewManager(learning.Options{
		Enabled: func() bool { return true }, Dictionary: db,
		InitialDelay: time.Millisecond, PollInterval: time.Hour,
		ReadInput: func(int32) *insertion.InputSnapshot {
			value := "We should ask Typeless about the update."
			if edited.Load() {
				value = "We should ask SayRel about the update."
			}
			once.Do(func() { close(first) })
			return &insertion.InputSnapshot{TargetID: "owned-editor", HasFocus: true, Value: value}
		},
		KeySource: func(fn func(learning.KeyEvent)) func() { key = fn; return func() {} },
		OnChanged: func() { changed <- struct{}{} },
	})
	t.Cleanup(m.Clear)
	m.TrackInsertedDictation(learning.TrackInput{RequestID: "dictation", Before: insertion.InputSnapshot{TargetID: "owned-editor"}, Inserted: "We should ask Typeless about the update."})
	select {
	case <-first:
	case <-time.After(time.Second):
		t.Fatal("initial insertion was not observed")
	}
	edited.Store(true)
	key(learning.KeyEvent{Key: "Enter", Pressed: true})
	select {
	case <-changed:
	case <-time.After(time.Second):
		t.Fatal("edit did not produce a change event")
	}
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN", DictionaryLearning: true})
	a.SetLibrary(db)
	a.SetDictionaryLearning(m)
	a.SetRoute(RouteDictionary)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	return a, m, db, tt
}

func TestDictionaryLearningConfirmAndUndoThroughUI(t *testing.T) {
	a, m, db, tt := dictionaryLearningFixture(t)
	if !tt.HasText("建议词汇") || !tt.HasText("SayRel") || len(a.words) != 0 {
		t.Fatal("candidate is missing or was saved without confirmation")
	}
	if err := tt.Click("添加词汇"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	words, _ := db.ListDictionary(context.Background())
	if len(words) != 1 || words[0].Source != "auto" || words[0].Word != "SayRel" || len(m.ListSuggestions()) != 0 || !tt.HasText("撤销") {
		t.Fatal("confirmation did not update the store, candidate and undo", words, tt.Texts())
	}
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	words, _ = db.ListDictionary(context.Background())
	if len(words) != 0 || len(a.words) != 0 || tt.HasText("撤销") {
		t.Fatal("undo did not remove the learned word")
	}
}

func TestDictionaryLearningDismissAndUndoDeadline(t *testing.T) {
	t.Run("dismiss", func(t *testing.T) {
		_, m, db, tt := dictionaryLearningFixture(t)
		if err := tt.Click("忽略"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		words, _ := db.ListDictionary(context.Background())
		if len(m.ListSuggestions()) != 0 || len(words) != 0 || tt.HasText("建议词汇") {
			t.Fatal("dismissal saved a word or left the candidate visible")
		}
	})
	t.Run("undo deadline", func(t *testing.T) {
		_, _, db, tt := dictionaryLearningFixture(t)
		if err := tt.Click("添加词汇"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(5*time.Second + time.Millisecond)
		words, _ := db.ListDictionary(context.Background())
		if tt.HasText("撤销") || len(words) != 1 {
			t.Fatal("undo did not expire without removing the confirmed word")
		}
	})
}

func TestDictionaryLearningSettingPersistsAndRollsBack(t *testing.T) {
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
		next.DictionaryLearning = v.DictionaryLearning
		return store.Save(next)
	})
	a.OpenMenu(MenuSettings)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	tt.Scroll(800, 500, 0, 3000)
	tt.Frame()
	if err := tt.Click("从编辑中学习词汇开关"); err != nil {
		t.Fatal(err)
	}
	if !settings.NewStore(path).Get().DictionaryLearning || !a.settings.DictionaryLearning {
		t.Fatal("learning preference did not survive reopening the store")
	}
	fail = true
	if err := tt.Click("从编辑中学习词汇开关"); err != nil {
		t.Fatal(err)
	}
	if !a.settings.DictionaryLearning || a.settingsError != "学习设置保存失败" || !settings.NewStore(path).Get().DictionaryLearning {
		t.Fatal("save failure did not roll back the learning preference")
	}
}

type failedLearningConfirmation struct{ DictionaryLearning }

func (failedLearningConfirmation) AcceptSuggestion(string) (learning.AcceptResult, error) {
	return learning.AcceptResult{}, errors.New("dictionary unavailable")
}

func TestDictionaryLearningFailureKeepsCandidate(t *testing.T) {
	a, m, db, tt := dictionaryLearningFixture(t)
	a.SetDictionaryLearning(failedLearningConfirmation{m})
	tt.Frame()
	if err := tt.Click("添加词汇"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	words, _ := db.ListDictionary(context.Background())
	if len(words) != 0 || len(m.ListSuggestions()) != 1 || !tt.HasText("无法保存，请重试。") || tt.HasText("撤销") {
		t.Fatal("failed confirmation hid the candidate or reported success")
	}
}

func TestDictionaryLearningShots(t *testing.T) {
	if os.Getenv("SAYREL_SHOTS") == "" {
		t.Skip("screenshots require SAYREL_SHOTS")
	}
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1080, 750} {
			a, _, _, tt := dictionaryLearningFixture(t)
			tt.SetDark(dark)
			tt.SetSize(width, 520)
			tt.Frame()
			name := "light"
			if dark {
				name = "dark"
			}
			if width == 750 {
				name += "-narrow"
			}
			save(t, os.Getenv("SAYREL_SHOTS"), "learning-suggestions-"+name, tt)
			if err := tt.Click("添加词汇"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			save(t, os.Getenv("SAYREL_SHOTS"), "learning-undo-"+name, tt)
			a.OpenMenu(MenuSettings)
			tt.Frame()
			tt.Scroll(float32(width)-100, 350, 0, 3000)
			tt.Frame()
			save(t, os.Getenv("SAYREL_SHOTS"), "learning-settings-"+name, tt)
		}
	}
}
