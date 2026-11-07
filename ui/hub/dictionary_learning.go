package hub

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/learning"
)

// DictionaryLearning is SayRel's local confirmation API. Typeless obtains
// auto_add_dictionary from /user/traits; its server algorithm is not public.
type DictionaryLearning interface {
	ListSuggestions() []learning.Suggestion
	AcceptSuggestion(string) (learning.AcceptResult, error)
	DismissSuggestion(string)
	UndoLearnedWord(string) error
}

type learnedWordUndo struct {
	id, word string
	until    time.Time
}

func (a *App) SetDictionaryLearning(manager DictionaryLearning) {
	a.dictionaryLearning = manager
	a.RefreshDictionaryLearning()
}

// RefreshDictionaryLearning handles dictionary:suggestions-changed on the UI
// thread. Only confirmed words are read from the persistent dictionary.
func (a *App) RefreshDictionaryLearning() {
	a.wordSuggestions = nil
	if a.dictionaryLearning != nil && a.settings.DictionaryLearning {
		a.wordSuggestions = a.dictionaryLearning.ListSuggestions()
	} else {
		a.learnedUndo = nil
	}
	if a.library != nil {
		if words, err := a.library.ListDictionary(context.Background()); err == nil {
			a.words = words
		} else {
			a.ShowToast("无法加载词典，请重试。", ToastError)
		}
	}
	a.invalidate()
}

// dictionaryLearningPanel ports Dictionary.tsx's suggestions and inline
// five-second undo. It uses the existing Typeless palette and row controls.
func (a *App) dictionaryLearningPanel(c *ui.Context, p palette) {
	if a.dictionaryLearning == nil || !a.settings.DictionaryLearning {
		return
	}
	a.wordSuggestions = a.dictionaryLearning.ListSuggestions()
	if len(a.wordSuggestions) > 0 {
		ui.Column(c).Padding(16).Gap(8).Radius(12).Border(1, p.borderThin).Children(func() {
			hubText(c, "建议词汇").FontSize(15).FontWeight(500).TextColor(p.textPrimary)
			hubText(c, "来自最近的口述编辑。请确认您希望 SayRel 记住的名称和术语。").FontSize(12).TextColor(p.textTertiary).Wrap()
			for _, suggestion := range a.wordSuggestions {
				// Expire suggestions while the page is open, including when no
				// further dictation or store events arrive.
				if remaining := time.UnixMilli(suggestion.CreatedAt).Add(10*time.Minute + time.Millisecond).Sub(c.Now()); remaining > 0 {
					c.After(remaining)
				}
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					hubText(c, suggestion.Word).Grow(1).Basis(0).FontSize(14).TextColor(p.textPrimary).Wrap()
					if pillButton(c, p, "learn-word-"+suggestion.ID, "添加词汇", false).Clicked() {
						result, err := a.dictionaryLearning.AcceptSuggestion(suggestion.ID)
						if err != nil {
							a.ShowToast("无法保存，请重试。", ToastError)
						} else if result.CanUndo {
							a.learnedUndo = &learnedWordUndo{id: result.Entry.ID, word: result.Entry.Word, until: c.Now().Add(5 * time.Second)}
						}
						a.RefreshDictionaryLearning()
					}
					if pillButton(c, p, "dismiss-word-"+suggestion.ID, "忽略", false).Clicked() {
						a.dictionaryLearning.DismissSuggestion(suggestion.ID)
						a.RefreshDictionaryLearning()
					}
				})
			}
		})
	}
	if undo := a.learnedUndo; undo != nil {
		if !c.Now().Before(undo.until) {
			a.learnedUndo = nil
			return
		}
		c.After(undo.until.Sub(c.Now()))
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			hubText(c, "已添加到词典").FontSize(14).TextColor(p.textSecondary)
			hubText(c, undo.word).Grow(1).Basis(0).FontSize(14).TextColor(p.textPrimary).Wrap()
			if pillButton(c, p, "undo-learned-word", "撤销", false).Clicked() {
				if err := a.dictionaryLearning.UndoLearnedWord(undo.id); err != nil {
					a.ShowToast(err.Error(), ToastError)
				} else {
					a.learnedUndo = nil
				}
				a.RefreshDictionaryLearning()
			}
		})
	}
}
