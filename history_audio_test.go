package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestExportAudioCopiesOriginalBytesAndPreservesSameFile(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.ogg")
	dest := filepath.Join(dir, "export.ogg")
	want := []byte("OggS synthetic saved recording")
	if err := os.WriteFile(source, want, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(source)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, target := range []string{dest, source} {
		if err := copyHistoryAudio(f, target); err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(target)
		if !bytes.Equal(raw, want) {
			t.Fatal("export changed audio")
		}
	}
	broken := &failedAudioRead{Reader: bytes.NewReader(want)}
	if err := copyHistoryAudio(broken, dest); err == nil {
		t.Fatal("failed copy reported success")
	}
	raw, _ := os.ReadFile(dest)
	if !bytes.Equal(raw, want) {
		t.Fatal("failed export replaced existing destination")
	}
}

type failedAudioRead struct{ *bytes.Reader }

func (*failedAudioRead) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }

// Prevent io.Copy from using bytes.Reader.WriteTo instead of the failing Read.
func (r *failedAudioRead) WriteTo(w io.Writer) (int64, error) { return 0, io.ErrUnexpectedEOF }
