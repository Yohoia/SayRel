package history

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestSavedAudioLookupAndExistingOnlyUpdate(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	s, err := Open(ctx, filepath.Join(dir, "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.UpdateExisting(ctx, UpsertInput{ID: "missing", RefinedText: Str("must not insert")}); err == nil {
		t.Fatal("update inserted missing record")
	}
	f := filepath.Join(dir, "audio.ogg")
	os.WriteFile(f, []byte("OggS fixture"), 0600)
	if err := s.Upsert(ctx, UpsertInput{ID: "saved", AudioLocalPath: &f}); err != nil {
		t.Fatal(err)
	}
	stream, err := s.OpenAudio(ctx, "saved")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(stream)
	stream.Close()
	if err != nil || string(raw) != "OggS fixture" {
		t.Fatal("saved audio not returned")
	}
	os.Remove(f)
	if _, err := s.OpenAudio(ctx, "saved"); err == nil {
		t.Fatal("missing audio accepted")
	}
	s.Delete(ctx, "saved")
	if err := s.UpdateExisting(ctx, UpsertInput{ID: "saved", Status: Str(StatusCompleted)}); err == nil {
		t.Fatal("deleted recording recreated")
	}
	rows, _ := s.List(ctx, 100, 0)
	if len(rows) != 0 {
		t.Fatal("deleted row resurrected")
	}
}
