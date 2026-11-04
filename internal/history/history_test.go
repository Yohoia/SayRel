package history

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestUpsertInsertsProcessingDefault(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if err := s.Upsert(ctx, UpsertInput{ID: "r1", Mode: Str("voice_transcript"), AppVersion: Str("1.0.0")}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	rec, err := s.Get(ctx, "r1")
	if err != nil || rec == nil {
		t.Fatalf("Get: %v %v", rec, err)
	}
	if rec.Status != StatusProcessing {
		t.Fatalf("status = %q, want processing", rec.Status)
	}
	if rec.Mode != "voice_transcript" {
		t.Fatalf("mode = %q", rec.Mode)
	}
	if rec.AppVersion != "1.0.0" {
		t.Fatalf("app_version = %q", rec.AppVersion)
	}
}

func TestUpsertMergesNonNullFields(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if err := s.Upsert(ctx, UpsertInput{ID: "r1", Mode: Str("voice_transcript")}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	refined := "final text"
	meta := []byte(`{"transcript":"hello","asr":{"kind":"final"}}`)
	if err := s.Upsert(ctx, UpsertInput{ID: "r1", Status: Str(StatusCompleted), RefinedText: &refined, ModeMeta: meta}); err != nil {
		t.Fatalf("Upsert merge: %v", err)
	}
	rec, _ := s.Get(ctx, "r1")
	if rec.Status != StatusCompleted {
		t.Fatalf("status = %q, want completed", rec.Status)
	}
	if rec.RefinedText != "final text" {
		t.Fatalf("refined_text = %q", rec.RefinedText)
	}
	if string(rec.ModeMeta) != string(meta) {
		t.Fatalf("mode_meta = %s", rec.ModeMeta)
	}
	if rec.Mode != "voice_transcript" {
		t.Fatalf("existing mode must be preserved, got %q", rec.Mode)
	}
}

func TestDictionaryCRUD(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()

	entry, err := s.AddDictionary(ctx, "  FooBar  ", "manual", nil)
	if err != nil {
		t.Fatalf("AddDictionary: %v", err)
	}
	if entry.Word != "FooBar" || entry.Source != "manual" {
		t.Fatalf("entry = %+v", entry)
	}

	// Exact-word duplicate returns the existing row.
	dup, err := s.AddDictionary(ctx, "FooBar", "manual", nil)
	if err != nil {
		t.Fatalf("duplicate AddDictionary: %v", err)
	}
	if dup.ID != entry.ID {
		t.Fatalf("duplicate id = %q, want %q", dup.ID, entry.ID)
	}

	updated, err := s.UpdateDictionary(ctx, entry.ID, "Baz")
	if err != nil {
		t.Fatalf("UpdateDictionary: %v", err)
	}
	if updated.Word != "Baz" || updated.CreatedAt != entry.CreatedAt {
		t.Fatalf("updated = %+v", updated)
	}

	found, err := s.SearchDictionary(ctx, "ba", 10)
	if err != nil || len(found) != 1 || found[0].Word != "Baz" {
		t.Fatalf("SearchDictionary = %+v, %v", found, err)
	}

	if err := s.RemoveDictionary(ctx, entry.ID); err != nil {
		t.Fatalf("RemoveDictionary: %v", err)
	}
	all, err := s.ListDictionary(ctx)
	if err != nil || len(all) != 0 {
		t.Fatalf("ListDictionary = %+v, %v", all, err)
	}
}

func TestRecordingEventAppend(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if err := s.AppendRecordingEvent(ctx, "s1", "start", `{"foo":1}`); err != nil {
		t.Fatalf("AppendRecordingEvent: %v", err)
	}
}

func TestCleanupHistory(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if err := s.Upsert(ctx, UpsertInput{ID: "old"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	// Backdate the row beyond one day so retention can remove it.
	past := time.Now().Add(-48 * time.Hour).UTC().Format(time.RFC3339Nano)
	if _, err := s.db.Execute(ctx, `UPDATE history_v2 SET created_at = ?, updated_at = ? WHERE id = ?`, past, past, "old"); err != nil {
		t.Fatalf("backdate: %v", err)
	}
	removed, err := s.CleanupHistory(ctx, 1)
	if err != nil {
		t.Fatalf("CleanupHistory: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
}

func TestLayeredModeMetaRoundTrip(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	meta := Meta{
		Transcript:       "原始转写",
		DetectedLanguage: "zh",
		Asr:              &Asr{Kind: "final", AsrText: "原始转写", DetectedLanguage: "zh", ProviderID: "qwen", Model: "qwen3-asr-flash", Path: "live"},
		Refinement:       &Refinement{Kind: "completed", ProviderID: "ds", Model: "deepseek-flash", Changed: true},
		Insertion:        &Insertion{Verification: "verified", Method: "native", OK: true},
		DeliveryTiming:   &DeliveryTiming{CompletedAt: 1700000000000},
		AIResult:         &AIResult{Text: "润写后的最终文本", Delivery: "insert"},
	}
	raw, err := json.Marshal(meta)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	refined := "润写后的最终文本"
	if err := s.Upsert(ctx, UpsertInput{ID: "r1", Status: Str(StatusCompleted), RefinedText: &refined, ModeMeta: raw}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	rec, _ := s.Get(ctx, "r1")
	var got Meta
	if err := json.Unmarshal(rec.ModeMeta, &got); err != nil {
		t.Fatalf("unmarshal mode_meta: %v", err)
	}
	if got.Transcript != "原始转写" || got.AIResult.Text != "润写后的最终文本" {
		t.Fatalf("layered meta mismatch: %+v", got)
	}
	if got.Asr == nil || got.Asr.Path != "live" || got.Insertion == nil || !got.Insertion.OK {
		t.Fatalf("asr/insertion meta mismatch: %+v", got)
	}
}

func TestListOrdersNewestFirst(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	for _, id := range []string{"r1", "r2", "r3"} {
		if err := s.Upsert(ctx, UpsertInput{ID: id}); err != nil {
			t.Fatalf("Upsert %s: %v", id, err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	rows, err := s.List(ctx, 2, 0)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("limit: got %d rows", len(rows))
	}
	if rows[0].ID != "r3" || rows[1].ID != "r2" {
		t.Fatalf("order = [%s, %s], want [r3, r2]", rows[0].ID, rows[1].ID)
	}
}

func TestDeleteByDuration(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	if err := s.Upsert(ctx, UpsertInput{ID: "old"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	// Force the first row's created_at into the past.
	if _, err := s.db.Execute(ctx, `UPDATE history_v2 SET created_at = '2000-01-01T00:00:00Z' WHERE id = 'old'`); err != nil {
		t.Fatalf("backdate: %v", err)
	}
	if err := s.Upsert(ctx, UpsertInput{ID: "new"}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	n, err := s.DeleteByDuration(ctx, 24*60*60*1000)
	if err != nil {
		t.Fatalf("DeleteByDuration: %v", err)
	}
	if n != 1 {
		t.Fatalf("removed = %d, want 1", n)
	}
	rows, _ := s.List(ctx, 10, 0)
	if len(rows) != 1 || rows[0].ID != "new" {
		t.Fatalf("remaining = %+v, want only new", rows)
	}
}

func TestDeleteAudioByDuration(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	dir := t.TempDir()

	file := filepath.Join(dir, "old.ogg")
	if err := os.WriteFile(file, []byte("OggS"), 0o644); err != nil {
		t.Fatalf("write audio: %v", err)
	}
	if err := s.Upsert(ctx, UpsertInput{ID: "old", AudioLocalPath: &file}); err != nil {
		t.Fatalf("Upsert old: %v", err)
	}
	past := time.Now().Add(-48 * time.Hour).UTC().Format(time.RFC3339Nano)
	if _, err := s.db.Execute(ctx, `UPDATE history_v2 SET created_at = ?, updated_at = ? WHERE id = ?`, past, past, "old"); err != nil {
		t.Fatalf("backdate: %v", err)
	}

	// A fresh row with a missing file: the path is still cleared, matching the
	// original's ENOENT-is-already-gone behavior.
	missing := filepath.Join(dir, "missing.ogg")
	if err := s.Upsert(ctx, UpsertInput{ID: "fresh-missing", AudioLocalPath: &missing}); err != nil {
		t.Fatalf("Upsert fresh-missing: %v", err)
	}

	removed, err := s.DeleteAudioByDuration(ctx, 1)
	if err != nil {
		t.Fatalf("DeleteAudioByDuration: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("old audio still exists (stat err = %v)", err)
	}
	rec, err := s.Get(ctx, "old")
	if err != nil || rec == nil {
		t.Fatalf("Get old: %v %v", rec, err)
	}
	if rec.AudioLocalPath != "" {
		t.Fatalf("old audio_local_path = %q, want empty", rec.AudioLocalPath)
	}
}
