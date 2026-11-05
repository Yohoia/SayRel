package main

import (
	"context"
	"io"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// Typeless kf1 saves <record id>.<audio format> through the native save
// dialog. Local recordings are Ogg/Opus; export copies the original bytes.
func exportHistoryAudio(store *history.Store, parent *mygo.Window, id, title string) (bool, error) {
	f, err := store.OpenAudio(context.Background(), id)
	if err != nil {
		return false, err
	}
	defer f.Close()
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: parent, Title: title, DefaultPath: id + ".ogg",
		Filters: []mygo.FileFilter{{Name: "Ogg Opus", Extensions: []string{"ogg"}}},
	})
	if err != nil || path == "" {
		return path == "", err
	}
	return false, copyHistoryAudio(f, path)
}

func copyHistoryAudio(source io.ReadSeeker, destination string) error {
	// A user can select the source recording itself. Do not truncate the
	// live history file or another hard link to it when confirming that path.
	if f, ok := source.(*os.File); ok {
		src, err := f.Stat()
		if err != nil {
			return err
		}
		if target, err := os.Stat(destination); err == nil && os.SameFile(src, target) {
			return nil
		}
	}
	if _, err := source.Seek(0, io.SeekStart); err != nil {
		return err
	}
	// Write a sibling temporary file first: failure leaves an existing
	// destination intact, while the save dialog handles overwrite consent.
	f, err := os.CreateTemp(filepath.Dir(destination), ".sayrel-audio-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = io.Copy(f, source); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), destination)
}
