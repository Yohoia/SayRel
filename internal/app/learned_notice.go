package app

import (
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/ui/floating"
)

type learnedBatch struct {
	words []learning.LearnedWord
	undo  func() error
}

// AppDelegate.pendingLearned/showPendingLearned: merge learned words while the
// next recording is busy and show one undoable batch only when idle.
func (f *floatingUI) showLearnedWords(words []learning.LearnedWord, undo func() error) {
	if len(words) == 0 {
		return
	}
	f.learnedMu.Lock()
	f.pendingLearned = append(f.pendingLearned, learnedBatch{words, undo})
	f.learnedMu.Unlock()
	f.tryShowPendingLearned()
}
func (f *floatingUI) tryShowPendingLearned() {
	batches := f.takePendingLearned()
	if len(batches) == 0 {
		return
	}
	var names []string
	for _, batch := range batches {
		for _, word := range batch.words {
			names = append(names, word.Word)
		}
	}
	gen := f.noticeGen.Add(1)
	notice := &floating.LearnedNotice{Words: names, Undo: func() error {
		for _, batch := range batches {
			if err := batch.undo(); err != nil {
				return err
			}
		}
		return nil
	}}
	notice.OnDismiss = func() {
		if f.noticeGen.Load() == gen {
			f.noticeActive.Store(false)
			if f.idle.Load() {
				f.collapseWhenIdle()
			}
		}
	}
	f.noticeActive.Store(true)
	f.set(func(b *floating.Bar) { b.LearnedNotice = notice })
	f.setExpanded(true)
}

func (f *floatingUI) takePendingLearned() []learnedBatch {
	f.learnedMu.Lock()
	defer f.learnedMu.Unlock()
	if !f.idle.Load() || f.alertActive.Load() {
		return nil
	}
	batches := f.pendingLearned
	f.pendingLearned = nil
	return batches
}
