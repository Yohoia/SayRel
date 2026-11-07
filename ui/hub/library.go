package hub

import (
	"context"

	"github.com/yohoia/mygo-sayrel/internal/history"
)

const historyPageSize = 50 // Typeless getPaginatedList.

// Library reuses the existing SayRel stores. The UI never creates sample
// records or a second persistence model.
type Library interface {
	List(context.Context, int, int) ([]history.Record, error)
	Delete(context.Context, string) error
	Clear(context.Context) (int64, error)
	ListDictionary(context.Context) ([]history.DictionaryEntry, error)
	AddDictionary(context.Context, string, string, *string) (history.DictionaryEntry, error)
	UpdateDictionary(context.Context, string, string) (history.DictionaryEntry, error)
	RemoveDictionary(context.Context, string) error
}

func (a *App) SetLibrary(store Library) { a.library = store; a.refreshLibrary() }

func (a *App) refreshLibrary() {
	if a.library == nil {
		return
	}
	a.refreshStatistics()
	ctx := context.Background()
	records, err := a.library.List(ctx, historyPageSize, 0)
	if err != nil {
		a.libraryError = err.Error()
		return
	}
	words, err := a.library.ListDictionary(ctx)
	if err != nil {
		a.libraryError = err.Error()
		return
	}
	a.records, a.words, a.libraryError = records, words, ""
	a.historyHasMore = len(records) == historyPageSize
}

// RefreshHistory updates the visible library and aggregates after recording
// completion. Call on the UI thread; statistics are calculated off-thread.
func (a *App) RefreshHistory() {
	a.refreshLibrary()
	if a.win != nil {
		a.win.Invalidate()
	}
}

type confirmation struct {
	open                              bool
	title, description, action, error string
	onConfirm                         func() error
}

func (a *App) confirm(title, description, action string, fn func() error) {
	a.confirmation = confirmation{open: true, title: title, description: description, action: action, onConfirm: fn}
}

// Continue the existing store's limit/offset query as the user reaches the
// end of the history list. A tab may need further pages to fill its view.
func (a *App) loadMoreHistory() {
	if a.library == nil || !a.historyHasMore {
		return
	}
	records, err := a.library.List(context.Background(), historyPageSize, len(a.records))
	if err != nil {
		a.libraryError = err.Error()
		a.historyHasMore = false
		return
	}
	a.records = append(a.records, records...)
	a.historyHasMore = len(records) == historyPageSize
}
