package history

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

func TestAutomaticWordRejectionPersistsAndManualAddClearsIt(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "words.db")
	s, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	e, created, err := s.AddLearnedDictionary(ctx, "SayRel")
	if err != nil || !created {
		t.Fatal(e, created, err)
	}
	if err := s.RejectLearnedDictionary(ctx, e.ID, e.Word); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if _, created, err := reopened.AddLearnedDictionary(ctx, "SAYREL"); err != nil || created {
		t.Fatal("relearned rejected word", created, err)
	}
	manual, err := reopened.AddDictionary(ctx, "SayRel", "manual", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.RemoveDictionary(ctx, manual.ID); err != nil {
		t.Fatal(err)
	}
	if _, created, err := reopened.AddLearnedDictionary(ctx, "SayRel"); err != nil || !created {
		t.Fatal("manual add did not clear rejection", created, err)
	}
}

func TestConcurrentAutomaticAddOwnsOnlyOneNewWord(t *testing.T) {
	s, err := Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var wg sync.WaitGroup
	created := make(chan DictionaryEntry, 8)
	for i := 0; i < 8; i++ {
		wg.Go(func() {
			e, newWord, err := s.AddLearnedDictionary(context.Background(), "青煵书店")
			if err != nil {
				t.Error(err)
			}
			if newWord {
				created <- e
			}
		})
	}
	wg.Wait()
	close(created)
	if len(created) != 1 {
		t.Fatalf("created %d owned words", len(created))
	}
	words, _ := s.ListDictionary(context.Background())
	if len(words) != 1 {
		t.Fatal(words)
	}
	_, _ = s.UpdateDictionary(context.Background(), words[0].ID, "用户已修改")
	if err := s.RejectLearnedDictionary(context.Background(), words[0].ID, words[0].Word); err != nil {
		t.Fatal(err)
	}
	words, _ = s.ListDictionary(context.Background())
	if len(words) != 1 || words[0].Word != "用户已修改" {
		t.Fatal("undo deleted user edit", words)
	}
}
