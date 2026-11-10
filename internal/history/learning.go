package history

import (
	"context"
	"golang.org/x/text/unicode/norm"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// AddLearnedDictionary returns created=false for duplicates and rejected words.
// Manual add/edit and learning share this lock, so undo never owns an old word.
func (s *Store) AddLearnedDictionary(ctx context.Context, word string) (DictionaryEntry, bool, error) {
	s.dictionaryMu.Lock()
	defer s.dictionaryMu.Unlock()
	word = strings.TrimSpace(word)
	key := learningWordKey(word)
	rows, err := s.db.Query(ctx, `SELECT word_key FROM dictionary_learning_rejections WHERE word_key = ?`, key)
	if err != nil {
		return DictionaryEntry{}, false, err
	}
	if len(rows.Values) > 0 {
		return DictionaryEntry{}, false, nil
	}
	entries, err := s.ListDictionary(ctx)
	if err != nil {
		return DictionaryEntry{}, false, err
	}
	for _, entry := range entries {
		if learningWordKey(entry.Word) == key {
			return entry, false, nil
		}
	}
	entry, err := s.addDictionary(ctx, word, "auto", nil)
	return entry, err == nil, err
}

// RejectLearnedDictionary atomically removes only the unchanged owned word and
// persists the rejection. A user-edited/deleted entry is left alone. Ordinary
// dictionary deletion does not reject, following LiquidType v0.2.0 semantics.
func (s *Store) RejectLearnedDictionary(ctx context.Context, id, word string) error {
	s.dictionaryMu.Lock()
	defer s.dictionaryMu.Unlock()
	_, err := s.db.Transaction(ctx, []sqlite.Statement{
		{SQL: `INSERT OR REPLACE INTO dictionary_learning_rejections (word_key, created_at)
			SELECT ?, ? FROM dictionary WHERE id = ? AND word = ? AND source = 'auto'`,
			Args: []any{learningWordKey(word), time.Now().UTC().Format(time.RFC3339Nano), id, word}},
		{SQL: `DELETE FROM dictionary WHERE id = ? AND word = ? AND source = 'auto'`, Args: []any{id, word}},
		{SQL: `DELETE FROM dictionary_learning_rejections WHERE word_key NOT IN
			(SELECT word_key FROM dictionary_learning_rejections ORDER BY created_at DESC LIMIT 200)`},
	})
	return err
}

func learningWordKey(word string) string {
	return norm.NFC.String(strings.ToLower(strings.TrimSpace(word)))
}
