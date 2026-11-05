package learning

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

type fakeDictionary struct {
	entries []history.DictionaryEntry
}

func (f *fakeDictionary) ListDictionary(context.Context) ([]history.DictionaryEntry, error) {
	return append([]history.DictionaryEntry(nil), f.entries...), nil
}

func (f *fakeDictionary) AddDictionary(_ context.Context, word, source string, _ *string) (history.DictionaryEntry, error) {
	for _, e := range f.entries {
		if e.Word == word {
			return e, nil
		}
	}
	e := history.DictionaryEntry{ID: "id-" + word, Word: word, Source: source}
	f.entries = append(f.entries, e)
	return e, nil
}

func (f *fakeDictionary) RemoveDictionary(_ context.Context, id string) error {
	for i, e := range f.entries {
		if e.ID == id {
			f.entries = append(f.entries[:i], f.entries[i+1:]...)
			return nil
		}
	}
	return nil
}

type fakeHistory struct {
	records map[string]*history.Record
	updated chan struct{}
}

func (f *fakeHistory) Get(_ context.Context, id string) (*history.Record, error) {
	return f.records[id], nil
}

func (f *fakeHistory) Upsert(_ context.Context, in history.UpsertInput) error {
	if f.records == nil {
		f.records = map[string]*history.Record{}
	}
	if f.records[in.ID] == nil {
		f.records[in.ID] = &history.Record{ID: in.ID}
	}
	if in.ModeMeta != nil {
		f.records[in.ID].ModeMeta = in.ModeMeta
	}
	if f.updated != nil {
		f.updated <- struct{}{}
	}
	return nil
}

func TestAcceptAndUndoSuggestion(t *testing.T) {
	dict := &fakeDictionary{}
	now := time.Now()
	m := NewManager(Options{
		Enabled:    func() bool { return true },
		Dictionary: dict,
		Now:        func() time.Time { return now },
	})
	m.mu.Lock()
	m.suggestions["s1"] = Suggestion{ID: "s1", RequestID: "r1", Word: "超市", CreatedAt: now.UnixMilli()}
	m.suggestionOrder = []string{"s1"}
	m.mu.Unlock()

	res, err := m.AcceptSuggestion("s1")
	if err != nil {
		t.Fatalf("AcceptSuggestion: %v", err)
	}
	if !res.CanUndo || res.Entry.Source != "auto" || res.Entry.Word != "超市" {
		t.Fatalf("accept = %+v", res)
	}
	if got := m.ListSuggestions(); len(got) != 0 {
		t.Fatalf("suggestions after accept = %+v", got)
	}

	if err := m.UndoLearnedWord(res.Entry.ID); err != nil {
		t.Fatalf("UndoLearnedWord: %v", err)
	}
	entries, _ := dict.ListDictionary(context.Background())
	if len(entries) != 0 {
		t.Fatalf("dictionary after undo = %+v", entries)
	}
}

func TestAcceptSuggestionExpired(t *testing.T) {
	m := NewManager(Options{Enabled: func() bool { return true }})
	if _, err := m.AcceptSuggestion("missing"); err == nil {
		t.Fatal("expected expired suggestion error")
	}
}

func TestTrackInsertedDictationLearnsOnEnter(t *testing.T) {
	dict := &fakeDictionary{}
	hist := &fakeHistory{updated: make(chan struct{}, 1), records: map[string]*history.Record{
		"h1": {ID: "h1", ModeMeta: []byte(`{}`)},
	}}

	inserted := "今天天气很好"
	edited := "今天天气不错"

	var mu sync.Mutex
	current := inserted
	readInput := func(timeoutMs int32) *insertion.InputSnapshot {
		mu.Lock()
		defer mu.Unlock()
		return &insertion.InputSnapshot{
			TargetID:      "t1",
			HasFocus:      true,
			Value:         current,
			CaretLocation: 0,
		}
	}

	var listener func(KeyEvent)
	keySource := func(fn func(KeyEvent)) func() {
		listener = fn
		return func() {}
	}

	now := time.Now()
	m := NewManager(Options{
		Enabled:        func() bool { return true },
		HistoryEnabled: func() bool { return true },
		ReadInput:      readInput,
		KeySource:      keySource,
		Dictionary:     dict,
		History:        hist,
		Now:            func() time.Time { return now },
		InitialDelay:   5 * time.Millisecond,
		PollInterval:   20 * time.Millisecond,
	})

	before := insertion.InputSnapshot{TargetID: "t1", HasFocus: true}
	historyID := "h1"
	m.TrackInsertedDictation(TrackInput{
		RequestID: "r1",
		HistoryID: &historyID,
		Before:    before,
		Inserted:  inserted,
	})

	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	current = edited
	mu.Unlock()

	if listener == nil {
		t.Fatal("key listener not registered")
	}
	listener(KeyEvent{Key: "Enter", Pressed: true})

	deadline := time.Now().Add(500 * time.Millisecond)
	var got []Suggestion
	for time.Now().Before(deadline) {
		got = m.ListSuggestions()
		if len(got) > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if len(got) != 1 || got[0].Word != "不错" {
		t.Fatalf("suggestions = %+v, want [不错]", got)
	}

	// The final edited text must have been written back into history meta.
	// Suggestions are published before history is written. Wait for that
	// separate asynchronous write before inspecting the test double.
	select {
	case <-hist.updated:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for history update")
	}
	if rec := hist.records[historyID]; rec == nil || !strings.Contains(string(rec.ModeMeta), "今天天气不错") {
		t.Fatalf("history meta not written: %+v", hist.records)
	}
}

func TestTrackInsertedDictationDisabled(t *testing.T) {
	m := NewManager(Options{Enabled: func() bool { return false }})
	before := insertion.InputSnapshot{TargetID: "t1", HasFocus: true}
	m.TrackInsertedDictation(TrackInput{RequestID: "r1", Before: before, Inserted: "今天天气很好"})
	time.Sleep(20 * time.Millisecond)
	if got := m.ListSuggestions(); len(got) != 0 {
		t.Fatalf("suggestions = %+v, want none when disabled", got)
	}
}
