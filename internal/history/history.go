// Package history implements Typeless's local history_v2 and cleanup
// behavior. ASR/refinement diagnostics and the local dictionary table are
// provider-adapter extensions; hosted sync and traits are not reproduced.
package history

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"github.com/yohoia/mygo-sayrel/internal/grounding"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
)

// Status mirrors HISTORY_STATUS.
const (
	StatusRecording  = "recording"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "error"
	StatusCancelled  = "dismissed"
	StatusArchived   = "archived"
)

// Asr mirrors the asr identity stored in modeMeta.
type Asr struct {
	Kind             string `json:"kind"`
	AsrText          string `json:"asrText,omitempty"`
	DetectedLanguage string `json:"detectedLanguage,omitempty"`
	ProviderID       string `json:"providerId,omitempty"`
	Model            string `json:"model,omitempty"`
	Path             string `json:"path,omitempty"`
	ProviderPolish   bool   `json:"providerPolish,omitempty"`
}

// Refinement mirrors RefinementOutcome.
type Refinement struct {
	Kind          string `json:"kind"`
	ProviderID    string `json:"providerId,omitempty"`
	Model         string `json:"model,omitempty"`
	Changed       bool   `json:"changed,omitempty"`
	PromptVersion string `json:"promptVersion,omitempty"`
}

// Insertion mirrors InsertionOutcome.
type Insertion struct {
	Verification string         `json:"verification,omitempty"`
	Method       string         `json:"method,omitempty"`
	OK           bool           `json:"ok"`
	Error        string         `json:"error,omitempty"`
	Diagnostics  map[string]any `json:"diagnostics,omitempty"`
}

// DeliveryTiming mirrors deliveryTiming.
type DeliveryTiming struct {
	InsertionMs int64 `json:"insertionMs,omitempty"`
	CompletedAt int64 `json:"completedAt,omitempty"`
}

// AIResult mirrors aiResult.
type AIResult struct {
	Text           string              `json:"refined_text"`
	UserPrompt     string              `json:"user_prompt,omitempty"`
	Delivery       string              `json:"delivery,omitempty"`
	ExternalAction *webaction.Action   `json:"external_action,omitempty"`
	WebMetadata    *grounding.Metadata `json:"web_metadata,omitempty"`
}

// Meta is the modeMeta JSON: the layered record of one voice flow.
type Meta struct {
	Transcript       string          `json:"transcript,omitempty"`
	SelectedText     string          `json:"selected_text,omitempty"`
	DetectedLanguage string          `json:"detectedLanguage,omitempty"`
	Asr              *Asr            `json:"asr,omitempty"`
	Refinement       *Refinement     `json:"refinement,omitempty"`
	Insertion        *Insertion      `json:"insertion,omitempty"`
	DeliveryTiming   *DeliveryTiming `json:"deliveryTiming,omitempty"`
	AIResult         *AIResult       `json:"ai_result,omitempty"`
}

// Accept the earlier local adapter keys when reading saved recordings. New
// writes use Typeless's ai_result/refined_text/user_prompt contract.
func (m *Meta) UnmarshalJSON(data []byte) error {
	type wire Meta
	var value struct {
		wire
		LegacyResult *AIResult `json:"aiResult"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*m = Meta(value.wire)
	if m.AIResult == nil {
		m.AIResult = value.LegacyResult
	}
	return nil
}

func (r *AIResult) UnmarshalJSON(data []byte) error {
	type wire AIResult
	var value struct {
		wire
		LegacyText string `json:"text"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*r = AIResult(value.wire)
	if r.Text == "" {
		r.Text = value.LegacyText
	}
	return nil
}

// Record mirrors HistoryRecord.
type Record struct {
	ID             string
	Status         string
	Mode           string
	RefinedText    string
	Duration       float64
	CreatedAt      string
	UpdatedAt      string
	AudioLocalPath string
	AudioMetadata  string
	AppVersion     string
	MicDevice      string
	MicDeviceInfo  []byte
	ClientMetadata []byte
	ModeMeta       []byte
	DebugInfo      string
	AudioContext   string
}

// UpsertInput mirrors UpsertHistoryInput. Nil pointer/byte fields keep the
// existing value on update and become NULL on insert, matching the
// original's `input.x ?? existing.x` / `input.x ?? null` semantics.
type UpsertInput struct {
	ID             string
	Status         *string
	Mode           *string
	RefinedText    *string
	Duration       *float64
	AudioLocalPath *string
	AudioMetadata  *string
	MicDevice      *string
	MicDeviceInfo  []byte
	ClientMetadata []byte
	ModeMeta       []byte
	DebugInfo      *string
	AudioContext   *string
	AppVersion     *string
}

// Sink is the minimal write interface the flow depends on.
type Sink interface {
	Upsert(ctx context.Context, in UpsertInput) error
}

// Str returns a pointer to v, for building UpsertInput.
func Str(v string) *string { return &v }

// Store is an open history database connection.
type Store struct {
	db           *sqlite.DB
	dictionaryMu sync.Mutex
}

const columns = "id, status, mode, refined_text, duration, created_at, updated_at, " +
	"audio_local_path, audio_metadata, app_version, mic_device, mic_device_info, " +
	"client_metadata, mode_meta, debug_info, audio_context"

// Open opens (creating if needed) the history database and migrates the
// schema. The parent directory must already exist.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying connection; repeated calls are harmless.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS history_v2 (
			id TEXT PRIMARY KEY NOT NULL,
			status TEXT,
			mode TEXT DEFAULT 'voice_transcript',
			refined_text TEXT,
			duration REAL,
			created_at TEXT,
			updated_at TEXT,
			audio_local_path TEXT,
			audio_metadata TEXT,
			app_version TEXT NOT NULL DEFAULT '0.0.0',
			mic_device TEXT,
			mic_device_info BLOB,
			client_metadata BLOB,
			mode_meta BLOB,
			debug_info TEXT,
			audio_context TEXT
		)`,
		`CREATE INDEX IF NOT EXISTS idx_history_v2_created_at ON history_v2(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_history_v2_status ON history_v2(status)`,
		`CREATE INDEX IF NOT EXISTS idx_history_v2_status_created_at ON history_v2(status, created_at)`,
		`CREATE TABLE IF NOT EXISTS dictionary (
			id TEXT PRIMARY KEY NOT NULL,
			word TEXT NOT NULL,
			source TEXT NOT NULL DEFAULT 'manual',
			language TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_dictionary_word ON dictionary(word)`,
		`CREATE TABLE IF NOT EXISTS dictionary_learning_rejections (
			word_key TEXT PRIMARY KEY NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS recording_event (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			session_id TEXT NOT NULL,
			type TEXT NOT NULL,
			payload TEXT,
			created_at TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_recording_event_session ON recording_event(session_id, created_at)`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Execute(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
}

// Upsert mirrors upsertHistory: insert a PROCESSING row on first write and
// merge non-nil fields into the existing row afterwards.
func (s *Store) Upsert(ctx context.Context, in UpsertInput) error {
	return s.upsert(ctx, in, false)
}

// UpdateExisting is the retry write path: concurrent deletion must never
// cause a completed request to insert the recording again.
func (s *Store) UpdateExisting(ctx context.Context, in UpsertInput) error {
	return s.upsert(ctx, in, true)
}

func (s *Store) upsert(ctx context.Context, in UpsertInput, existingOnly bool) error {
	if in.Mode != nil {
		mode := normalizeMode(*in.Mode)
		in.Mode = &mode
	}
	if in.Status != nil {
		status := normalizeStatus(*in.Status)
		in.Status = &status
	}
	existing, found, err := s.get(ctx, in.ID)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if found {
		result, err := s.db.Execute(ctx, `UPDATE history_v2 SET
			status = ?, mode = ?, refined_text = ?, duration = ?, audio_local_path = ?,
			audio_metadata = ?, app_version = ?, mic_device = ?, mic_device_info = ?,
			client_metadata = ?, mode_meta = ?, debug_info = ?, audio_context = ?, updated_at = ?
			WHERE id = ?`,
			pickStr(in.Status, existing.Status),
			pickStr(in.Mode, existing.Mode),
			pickStr(in.RefinedText, existing.RefinedText),
			pickF64(in.Duration, existing.Duration),
			pickStr(in.AudioLocalPath, existing.AudioLocalPath),
			pickStr(in.AudioMetadata, existing.AudioMetadata),
			pickStr(in.AppVersion, existing.AppVersion),
			pickStr(in.MicDevice, existing.MicDevice),
			pickBytes(in.MicDeviceInfo, existing.MicDeviceInfo),
			pickBytes(in.ClientMetadata, existing.ClientMetadata),
			pickBytes(in.ModeMeta, existing.ModeMeta),
			pickStr(in.DebugInfo, existing.DebugInfo),
			pickStr(in.AudioContext, existing.AudioContext),
			now,
			in.ID,
		)
		if err == nil && existingOnly && result.Changes == 0 {
			return errors.New("This recording is no longer available")
		}
		return err
	}
	if existingOnly {
		return errors.New("This recording is no longer available")
	}
	_, err = s.db.Execute(ctx, `INSERT INTO history_v2 (
			id, status, mode, refined_text, duration, created_at, updated_at,
			audio_local_path, audio_metadata, app_version, mic_device, mic_device_info,
			client_metadata, mode_meta, debug_info, audio_context
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.ID,
		pickStr(in.Status, StatusProcessing),
		pickStr(in.Mode, "voice_transcript"),
		strOrNil(in.RefinedText),
		f64OrNil(in.Duration),
		now,
		now,
		strOrNil(in.AudioLocalPath),
		strOrNil(in.AudioMetadata),
		pickStr(in.AppVersion, "0.0.0"),
		strOrNil(in.MicDevice),
		bytesOrNil(in.MicDeviceInfo),
		bytesOrNil(in.ClientMetadata),
		bytesOrNil(in.ModeMeta),
		strOrNil(in.DebugInfo),
		strOrNil(in.AudioContext),
	)
	return err
}

// Get returns the record for id, or nil when absent.
func (s *Store) Get(ctx context.Context, id string) (*Record, error) {
	rec, found, err := s.get(ctx, id)
	if err != nil || !found {
		return nil, err
	}
	return &rec, nil
}

// List returns up to limit records ordered newest-first, skipping offset.
func (s *Store) List(ctx context.Context, limit, offset int) ([]Record, error) {
	rows, err := s.db.Query(ctx, `SELECT `+columns+` FROM history_v2
		ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, err
	}
	out := make([]Record, 0, len(rows.Values))
	for _, row := range rows.Values {
		out = append(out, scanRecord(row))
	}
	return out, nil
}

// Delete removes the row and its saved audio, as Typeless does.
func (s *Store) Delete(ctx context.Context, id string) error {
	r, err := s.Get(ctx, id)
	if err != nil || r == nil {
		return err
	}
	_, err = s.db.Execute(ctx, `DELETE FROM history_v2 WHERE id = ?`, id)
	if err == nil {
		removeAudio(r.AudioLocalPath)
	}
	return err
}

func removeAudio(path string) {
	if path != "" {
		_ = os.Remove(path)
	}
}

// Clear explicitly deletes all rows, including a recent unfinished row.
func (s *Store) Clear(ctx context.Context) (int64, error) {
	return s.deleteBefore(ctx, time.Now().Add(24*time.Hour), true)
}

// DeleteByDuration preserves the newest unfinished row for one hour.
// Typeless main.index.deobf.js:9716 (deleteByDuration).
func (s *Store) DeleteByDuration(ctx context.Context, minAgeMs int64) (int64, error) {
	if minAgeMs < 0 {
		return 0, nil
	}
	return s.deleteBefore(ctx, time.Now().Add(-time.Duration(minAgeMs)*time.Millisecond), false)
}

func (s *Store) deleteBefore(ctx context.Context, cutoff time.Time, force bool) (int64, error) {
	var count int64
	protected := ""
	first := true
	for {
		rows, err := s.db.Query(ctx, `SELECT id, status, created_at, audio_local_path FROM history_v2 WHERE created_at < ? AND id != ? ORDER BY created_at DESC LIMIT 500`, cutoff.UTC().Format(time.RFC3339Nano), protected)
		if err != nil {
			return count, err
		}
		if len(rows.Values) == 0 {
			return count, nil
		}
		for _, row := range rows.Values {
			id := cellStr(row[0])
			if first && !force {
				at, err := time.Parse(time.RFC3339Nano, cellStr(row[2]))
				if err == nil && cellStr(row[1]) != StatusCompleted && time.Since(at) <= time.Hour {
					protected = id
				}
			}
			first = false
			if id == protected {
				continue
			}
			result, err := s.db.Execute(ctx, `DELETE FROM history_v2 WHERE id = ?`, id)
			if err != nil {
				return count, err
			}
			count += result.Changes
			removeAudio(cellStr(row[3]))
		}
	}
}

// CleanupHistory deletes history rows older than the configured number of
// days, mirroring cleanup.ts. A non-positive retention disables cleanup.
func (s *Store) CleanupHistory(ctx context.Context, retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}
	return s.DeleteByDuration(ctx, int64(retentionDays)*86_400_000)
}

// DeleteAudioByDuration removes saved audio files older than the configured
// number of days and clears their audio_local_path, mirroring the original
// history.deleteAudioByDuration. A non-positive retention disables cleanup.
// Missing files are treated as already gone; only successfully unlinked files
// are counted and have their path cleared.
func (s *Store) DeleteAudioByDuration(ctx context.Context, retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, nil
	}
	cutoff := time.Now().Add(-time.Duration(retentionDays) * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	rows, err := s.db.Query(ctx, `SELECT id, audio_local_path FROM history_v2
		WHERE created_at < ? AND audio_local_path IS NOT NULL`, cutoff)
	if err != nil {
		return 0, err
	}
	var removed int64
	for _, row := range rows.Values {
		id := cellStr(row[0])
		file := cellStr(row[1])
		if file == "" {
			continue
		}
		err := os.Remove(file)
		if err != nil && !os.IsNotExist(err) {
			return removed, fmt.Errorf("audio retention could not remove %s: %w", file, err)
		}
		if _, err := s.db.Execute(ctx, `UPDATE history_v2 SET audio_local_path = NULL
			WHERE id = ? AND audio_local_path = ?`, id, file); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

// DictionaryEntry mirrors the dictionary table row.
type DictionaryEntry struct {
	ID        string
	Word      string
	Source    string
	Language  *string
	CreatedAt string
	UpdatedAt string
}

const dictionaryColumns = "id, word, source, language, created_at, updated_at"

// ListDictionary returns every dictionary entry, newest first.
func (s *Store) ListDictionary(ctx context.Context) ([]DictionaryEntry, error) {
	rows, err := s.db.Query(ctx, `SELECT `+dictionaryColumns+` FROM dictionary ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	out := make([]DictionaryEntry, 0, len(rows.Values))
	for _, row := range rows.Values {
		out = append(out, scanDictionary(row))
	}
	return out, nil
}

// SearchDictionary mirrors searchDictionary: substring match, limited.
func (s *Store) SearchDictionary(ctx context.Context, query string, limit int) ([]DictionaryEntry, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := s.db.Query(ctx, `SELECT `+dictionaryColumns+` FROM dictionary
		WHERE word LIKE ? ORDER BY created_at DESC LIMIT ?`, "%"+query+"%", limit)
	if err != nil {
		return nil, err
	}
	out := make([]DictionaryEntry, 0, len(rows.Values))
	for _, row := range rows.Values {
		out = append(out, scanDictionary(row))
	}
	return out, nil
}

// AddDictionary inserts a trimmed word, or returns the existing entry when
// the exact word is already present. It mirrors dictionary.addWord.
func (s *Store) AddDictionary(ctx context.Context, word, source string, language *string) (DictionaryEntry, error) {
	s.dictionaryMu.Lock()
	defer s.dictionaryMu.Unlock()
	if source == "" {
		source = "manual"
	}
	entry, err := s.addDictionary(ctx, word, source, language)
	return entry, err
}

func (s *Store) addDictionary(ctx context.Context, word, source string, language *string) (DictionaryEntry, error) {
	word = strings.TrimSpace(word)
	if word == "" {
		return DictionaryEntry{}, errors.New("word is required")
	}
	if textutil.UTF16Len(word) > 100 {
		return DictionaryEntry{}, errors.New("word exceeds 100 characters")
	}
	if existing, found, err := s.dictionaryByWord(ctx, word); err != nil {
		return DictionaryEntry{}, err
	} else if found {
		if source == "manual" {
			_, err = s.db.Execute(ctx, `DELETE FROM dictionary_learning_rejections WHERE word_key = ?`, learningWordKey(word))
		}
		return existing, err
	}
	if source == "" {
		source = "manual"
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	entry := DictionaryEntry{
		ID:        newDictionaryID(),
		Word:      word,
		Source:    source,
		Language:  language,
		CreatedAt: now,
		UpdatedAt: now,
	}
	statements := []sqlite.Statement{{SQL: `INSERT INTO dictionary (id, word, source, language, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, Args: []any{entry.ID, entry.Word, entry.Source, stringOrNil(language), entry.CreatedAt, entry.UpdatedAt}}}
	if source == "manual" {
		statements = append(statements, sqlite.Statement{SQL: `DELETE FROM dictionary_learning_rejections WHERE word_key = ?`, Args: []any{learningWordKey(word)}})
	}
	_, err := s.db.Transaction(ctx, statements)
	if err != nil {
		return DictionaryEntry{}, err
	}
	return entry, nil
}

// UpdateDictionary edits a word in place, keeping its identity and creation
// date. It mirrors dictionary.updateWord, including the case-insensitive
// duplicate check.
func (s *Store) UpdateDictionary(ctx context.Context, id, value string) (DictionaryEntry, error) {
	s.dictionaryMu.Lock()
	defer s.dictionaryMu.Unlock()
	word := strings.TrimSpace(value)
	if word == "" || textutil.UTF16Len(word) > 100 {
		return DictionaryEntry{}, errors.New("Enter 1 to 100 characters.")
	}
	existing, found, err := s.dictionaryByID(ctx, id)
	if err != nil {
		return DictionaryEntry{}, err
	}
	if !found {
		return DictionaryEntry{}, errors.New("This word no longer exists. Refresh and try again.")
	}
	duplicate, err := s.dictionaryDuplicate(ctx, word, id)
	if err != nil {
		return DictionaryEntry{}, err
	}
	if duplicate {
		return DictionaryEntry{}, errors.New("This word is already in your dictionary.")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := s.db.Execute(ctx, `UPDATE dictionary SET word = ?, updated_at = ? WHERE id = ?`, word, now, id); err != nil {
		return DictionaryEntry{}, err
	}
	existing.Word = word
	existing.UpdatedAt = now
	return existing, nil
}

// RemoveDictionary deletes a dictionary entry.
func (s *Store) RemoveDictionary(ctx context.Context, id string) error {
	s.dictionaryMu.Lock()
	defer s.dictionaryMu.Unlock()
	_, err := s.db.Execute(ctx, `DELETE FROM dictionary WHERE id = ?`, id)
	return err
}

// AppendRecordingEvent appends one row to the recording_event log.
func (s *Store) AppendRecordingEvent(ctx context.Context, sessionID, eventType, payload string) error {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.db.Execute(ctx, `INSERT INTO recording_event (session_id, type, payload, created_at)
		VALUES (?, ?, ?, ?)`, sessionID, eventType, stringOrNil(&payload), now)
	return err
}

func (s *Store) dictionaryByWord(ctx context.Context, word string) (DictionaryEntry, bool, error) {
	rows, err := s.db.Query(ctx, `SELECT `+dictionaryColumns+` FROM dictionary WHERE word = ?`, word)
	if err != nil {
		return DictionaryEntry{}, false, err
	}
	if len(rows.Values) == 0 {
		return DictionaryEntry{}, false, nil
	}
	return scanDictionary(rows.Values[0]), true, nil
}

func (s *Store) dictionaryByID(ctx context.Context, id string) (DictionaryEntry, bool, error) {
	rows, err := s.db.Query(ctx, `SELECT `+dictionaryColumns+` FROM dictionary WHERE id = ?`, id)
	if err != nil {
		return DictionaryEntry{}, false, err
	}
	if len(rows.Values) == 0 {
		return DictionaryEntry{}, false, nil
	}
	return scanDictionary(rows.Values[0]), true, nil
}

func (s *Store) dictionaryDuplicate(ctx context.Context, word, id string) (bool, error) {
	rows, err := s.db.Query(ctx, `SELECT word FROM dictionary WHERE id != ?`, id)
	if err != nil {
		return false, err
	}
	lower := strings.ToLower(word)
	for _, row := range rows.Values {
		if strings.ToLower(cellStr(row[0])) == lower {
			return true, nil
		}
	}
	return false, nil
}

func scanDictionary(vals []any) DictionaryEntry {
	var e DictionaryEntry
	e.ID = cellStr(vals[0])
	e.Word = cellStr(vals[1])
	e.Source = cellStr(vals[2])
	if lang := cellStr(vals[3]); lang != "" {
		e.Language = &lang
	}
	e.CreatedAt = cellStr(vals[4])
	e.UpdatedAt = cellStr(vals[5])
	return e
}

func stringOrNil(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

func newDictionaryID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (s *Store) get(ctx context.Context, id string) (Record, bool, error) {
	rows, err := s.db.Query(ctx, `SELECT `+columns+` FROM history_v2 WHERE id = ?`, id)
	if err != nil {
		return Record{}, false, err
	}
	if len(rows.Values) == 0 {
		return Record{}, false, nil
	}
	return scanRecord(rows.Values[0]), true, nil
}

func scanRecord(vals []any) Record {
	var r Record
	r.ID = cellStr(vals[0])
	r.Status = cellStr(vals[1])
	r.Status = normalizeStatus(r.Status)
	r.Mode = cellStr(vals[2])
	r.Mode = normalizeMode(r.Mode)
	r.RefinedText = cellStr(vals[3])
	r.Duration = cellF64(vals[4])
	r.CreatedAt = cellStr(vals[5])
	r.UpdatedAt = cellStr(vals[6])
	r.AudioLocalPath = cellStr(vals[7])
	r.AudioMetadata = cellStr(vals[8])
	r.AppVersion = cellStr(vals[9])
	r.MicDevice = cellStr(vals[10])
	r.MicDeviceInfo = cellBytes(vals[11])
	r.ClientMetadata = cellBytes(vals[12])
	r.ModeMeta = cellBytes(vals[13])
	r.DebugInfo = cellStr(vals[14])
	r.AudioContext = cellStr(vals[15])
	return r
}

func cellStr(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return ""
	}
}

func cellF64(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	default:
		return 0
	}
}

func cellBytes(v any) []byte {
	if b, ok := v.([]byte); ok {
		return b
	}
	return nil
}

func pickStr(v *string, fallback string) string {
	if v != nil {
		return *v
	}
	return fallback
}

func pickF64(v *float64, fallback float64) float64 {
	if v != nil {
		return *v
	}
	return fallback
}

func pickBytes(v, fallback []byte) []byte {
	if v != nil {
		return v
	}
	return fallback
}

func strOrNil(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}

func f64OrNil(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

func bytesOrNil(v []byte) any {
	if v == nil {
		return nil
	}
	return v
}
