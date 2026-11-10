package app

import (
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"testing"
)

func TestLearnedWordsQueueDuringRecordingAndMergeAtIdle(t *testing.T) {
	f := &floatingUI{}
	undo := func() error { return nil }
	f.showLearnedWords([]learning.LearnedWord{{ID: "one", Word: "One"}}, undo)
	f.showLearnedWords([]learning.LearnedWord{{ID: "two", Word: "Two"}}, undo)
	if got := f.takePendingLearned(); len(got) != 0 {
		t.Fatal("notice displayed while busy", got)
	}
	f.idle.Store(true)
	batches := f.takePendingLearned()
	if len(batches) != 2 || len(f.takePendingLearned()) != 0 {
		t.Fatal("pending notices not merged and drained", batches)
	}
}
