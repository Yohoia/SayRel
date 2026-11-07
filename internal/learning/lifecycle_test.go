package learning

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

func suggestWord(m *Manager) []Suggestion {
	m.complete(context.Background(), TrackInput{RequestID: "dictation", Inserted: "We should ask Typeless about the update."}, "We should ask SayRel about the update.")
	return m.ListSuggestions()
}

func TestConfirmedWordPersistsButSuggestionsAndUndoDoNot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "words.db")
	db, err := history.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	m := NewManager(Options{Enabled: func() bool { return true }, Dictionary: db})
	items := suggestWord(m)
	if len(items) != 1 || items[0].Word != "SayRel" {
		t.Fatalf("suggestions = %+v", items)
	}
	words, _ := db.ListDictionary(context.Background())
	if len(words) != 0 {
		t.Fatal("unconfirmed suggestion was persisted")
	}
	result, err := m.AcceptSuggestion(items[0].ID)
	if err != nil || !result.CanUndo || result.Entry.Source != "auto" {
		t.Fatal(result, err)
	}
	reopened, err := history.Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	fresh := NewManager(Options{Enabled: func() bool { return true }, Dictionary: reopened})
	words, _ = reopened.ListDictionary(context.Background())
	if len(words) != 1 || words[0].Word != "SayRel" || len(fresh.ListSuggestions()) != 0 {
		t.Fatal("restart did not retain just the confirmed dictionary", words)
	}
	if err := fresh.UndoLearnedWord(result.Entry.ID); err == nil {
		t.Fatal("restart restored a stale undo window")
	}
	if len(suggestWord(fresh)) != 0 {
		t.Fatal("existing dictionary term was suggested again")
	}
}

func TestSuggestionExpiryDismissalDuplicatesAndProtectedUndo(t *testing.T) {
	for _, action := range []string{"dismiss", "expire", "duplicate", "undo-expired", "edited", "deleted"} {
		t.Run(action, func(t *testing.T) {
			db, err := history.Open(context.Background(), ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			now := time.Now()
			m := NewManager(Options{Enabled: func() bool { return true }, Dictionary: db, Now: func() time.Time { return now }})
			items := suggestWord(m)
			if len(items) != 1 || len(suggestWord(m)) != 1 {
				t.Fatal("duplicate pending suggestion")
			}
			id := items[0].ID
			switch action {
			case "dismiss":
				m.DismissSuggestion(id)
				if len(m.ListSuggestions()) != 0 {
					t.Fatal("dismissal left a candidate")
				}
			case "expire":
				now = now.Add(10*time.Minute + time.Millisecond)
				if _, err := m.AcceptSuggestion(id); err == nil || len(m.ListSuggestions()) != 0 {
					t.Fatal("expired candidate could be accepted")
				}
			case "duplicate":
				manual, _ := db.AddDictionary(context.Background(), "SAYREL", "manual", nil)
				result, err := m.AcceptSuggestion(id)
				if err != nil || result.CanUndo || result.Entry.ID != manual.ID {
					t.Fatal("confirmation duplicated or took ownership of a manual entry", result, err)
				}
			default:
				result, err := m.AcceptSuggestion(id)
				if err != nil {
					t.Fatal(err)
				}
				switch action {
				case "undo-expired":
					now = now.Add(5*time.Second + time.Millisecond)
					if err := m.UndoLearnedWord(result.Entry.ID); err == nil {
						t.Fatal("expired undo deleted a word")
					}
				case "edited":
					_, _ = db.UpdateDictionary(context.Background(), result.Entry.ID, "EditedName")
					if err := m.UndoLearnedWord(result.Entry.ID); err != nil {
						t.Fatal(err)
					}
				case "deleted":
					_ = db.RemoveDictionary(context.Background(), result.Entry.ID)
					if err := m.UndoLearnedWord(result.Entry.ID); err != nil {
						t.Fatal(err)
					}
				}
			}
			words, _ := db.ListDictionary(context.Background())
			want := 0
			if action == "duplicate" || action == "undo-expired" || action == "edited" {
				want = 1
			}
			if len(words) != want || action == "edited" && words[0].Word != "EditedName" {
				t.Fatalf("dictionary after %s = %+v", action, words)
			}
		})
	}
}

func TestStopOrDisableDropsAnInputReadAlreadyInFlight(t *testing.T) {
	for _, disable := range []bool{false, true} {
		t.Run(map[bool]string{false: "stop", true: "disable"}[disable], func(t *testing.T) {
			var enabled atomic.Bool
			enabled.Store(true)
			var reads atomic.Int32
			first, blocked, release, stopped := make(chan struct{}), make(chan struct{}), make(chan struct{}), make(chan struct{})
			var key func(KeyEvent)
			m := NewManager(Options{
				Enabled: enabled.Load, InitialDelay: time.Millisecond,
				PollInterval: time.Hour,
				KeySource:    func(fn func(KeyEvent)) func() { key = fn; return func() { close(stopped) } },
				ReadInput: func(int32) *insertion.InputSnapshot {
					value := "We should ask Typeless about the update."
					if reads.Add(1) == 1 {
						close(first)
					} else {
						close(blocked)
						<-release
						value = "We should ask SayRel about the update."
					}
					return &insertion.InputSnapshot{TargetID: "owned", HasFocus: true, Value: value}
				},
			})
			m.TrackInsertedDictation(TrackInput{RequestID: "r", Before: insertion.InputSnapshot{TargetID: "owned"}, Inserted: "We should ask Typeless about the update."})
			select {
			case <-first:
			case <-time.After(time.Second):
				t.Fatal("initial read did not run")
			}
			key(KeyEvent{Key: "Enter", Pressed: true})
			select {
			case <-blocked:
			case <-time.After(time.Second):
				t.Fatal("edit read did not run")
			}
			if disable {
				enabled.Store(false)
				m.Clear()
			} else {
				m.StopTracking()
			}
			close(release)
			select {
			case <-stopped:
			case <-time.After(time.Second):
				t.Fatal("tracker did not unsubscribe")
			}
			enabled.Store(true)
			if len(m.ListSuggestions()) != 0 {
				t.Fatal("cancelled read published a suggestion")
			}
		})
	}
}

type failingUndoDictionary struct{ fakeDictionary }

func (*failingUndoDictionary) RemoveDictionary(context.Context, string) error {
	return errors.New("disk unavailable")
}

func TestUndoReportsStorageFailure(t *testing.T) {
	db := &failingUndoDictionary{}
	m := NewManager(Options{Enabled: func() bool { return true }, Dictionary: db})
	items := suggestWord(m)
	result, err := m.AcceptSuggestion(items[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.UndoLearnedWord(result.Entry.ID); err == nil {
		t.Fatal("failed deletion was reported as successful undo")
	}
}

type deletedLearningHistory struct{ *history.Store }

func (s deletedLearningHistory) Get(ctx context.Context, id string) (*history.Record, error) {
	row, err := s.Store.Get(ctx, id)
	if err == nil {
		err = s.Delete(ctx, id)
	}
	return row, err
}

func TestLearningDoesNotRecreateDeletedHistory(t *testing.T) {
	db, err := history.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	id := "deleted-during-edit"
	if err := db.Upsert(context.Background(), history.UpsertInput{ID: id, ModeMeta: []byte(`{"transcript":"original"}`)}); err != nil {
		t.Fatal(err)
	}
	m := NewManager(Options{Enabled: func() bool { return true }, HistoryEnabled: func() bool { return true }, Dictionary: db, History: deletedLearningHistory{db}})
	m.complete(context.Background(), TrackInput{RequestID: "r", HistoryID: &id, Inserted: "We should ask Typeless about the update."}, "We should ask SayRel about the update.")
	row, err := db.Get(context.Background(), id)
	if err != nil || row != nil || len(m.ListSuggestions()) != 1 {
		t.Fatal("edit recreated a deleted history record or lost its independent candidate", row, err)
	}
}
