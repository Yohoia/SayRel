package history

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRetentionRemovesAudioAndProtectsNewestUnfinished(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	dir := t.TempDir()
	for i, id := range []string{"old", "recent", "active"} {
		path := filepath.Join(dir, id+".ogg")
		if err := os.WriteFile(path, []byte("audio"), 0600); err != nil {
			t.Fatal(err)
		}
		status := StatusCompleted
		if id == "active" {
			status = StatusProcessing
		}
		if err := s.Upsert(ctx, UpsertInput{ID: id, Status: Str(status), AudioLocalPath: Str(path)}); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(time.Duration(i-3) * time.Minute).UTC().Format(time.RFC3339Nano)
		if _, err := s.db.Execute(ctx, `UPDATE history_v2 SET created_at = ? WHERE id = ?`, at, id); err != nil {
			t.Fatal(err)
		}
	}
	n, err := s.DeleteByDuration(ctx, 0)
	if err != nil || n != 2 {
		t.Fatalf("cleanup=%d %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "active.ogg")); err != nil {
		t.Fatal("active audio deleted", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "old.ogg")); !os.IsNotExist(err) {
		t.Fatal("old audio retained")
	}
	n, err = s.Clear(ctx)
	if err != nil || n != 1 {
		t.Fatalf("clear=%d %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "active.ogg")); !os.IsNotExist(err) {
		t.Fatal("explicit clear retained audio")
	}
}

func TestDiskWatermarksArchiveOldestAndPreserveActive(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	dir := t.TempDir()
	for _, id := range []string{"old", "new", "active"} {
		path := filepath.Join(dir, id+".ogg")
		if err := os.WriteFile(path, make([]byte, 10), 0600); err != nil {
			t.Fatal(err)
		}
		if err := s.Upsert(ctx, UpsertInput{ID: id, Status: Str(StatusCompleted), RefinedText: Str("keep"), AudioLocalPath: Str(path), DebugInfo: Str("debug"), AudioContext: Str("context")}); err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * time.Millisecond)
	}
	n, err := s.cleanupAudioDisk(ctx, dir, "active", 30, 20)
	if err != nil || n != 0 {
		t.Fatalf("at threshold=%d %v", n, err)
	}
	n, err = s.cleanupAudioDisk(ctx, dir, "active", 29, 20)
	if err != nil || n != 1 {
		t.Fatalf("over threshold=%d %v", n, err)
	}
	old, _ := s.Get(ctx, "old")
	if old.Status != StatusArchived || old.RefinedText != "keep" || old.DebugInfo != "" || old.AudioContext != "" {
		t.Fatalf("archive=%+v", old)
	}
	if _, err := os.Stat(filepath.Join(dir, "active.ogg")); err != nil {
		t.Fatal(err)
	}
	n, err = s.cleanupAudioDisk(ctx, dir, "active", 19, 0)
	if err != nil || n != 1 {
		t.Fatalf("protect active=%d %v", n, err)
	}
}
