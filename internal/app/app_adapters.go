package app

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/yohoia/mygo-sayrel/native"
)

// nativeInsertBackend adapts the native input helpers plus the mygo clipboard
// to the insertion.Backend interface used by internal/insertion.
type nativeInsertBackend struct{}

func (nativeInsertBackend) InputAvailable() bool { return native.InputAvailable() }

func (nativeInsertBackend) InsertText(text string) int32 { return native.InsertText(text) }

func (nativeInsertBackend) InsertRichText(html, text string) int32 {
	return native.InsertRichText(html, text)
}

func (nativeInsertBackend) DeleteBackward(count int32) int32 { return native.DeleteBackward(count) }

func (nativeInsertBackend) SelectedText(timeoutMs int32) (string, error) {
	return native.SelectedText(timeoutMs)
}
func (nativeInsertBackend) SelectedTextAccessibility() (string, error) {
	return native.SelectedTextAccessibility()
}

func (nativeInsertBackend) CurrentInputState(timeoutMs int32) (string, error) {
	return native.CurrentInputState(timeoutMs)
}

func (nativeInsertBackend) ClipboardWriteText(text string) error {
	mygo.Clipboard.WriteText(text)
	return nil
}

// audioFileSink persists encoded recordings into the app's recordings
// directory, one <session id>.ogg file per recording, mirroring the original
// onAudioEncoded callback in recordingMachine.ts.
type audioFileSink struct {
	dir string
}

func (a audioFileSink) WriteAudio(id string, ogg []byte) (string, error) {
	if err := os.MkdirAll(a.dir, 0o755); err != nil {
		return "", err
	}
	file := filepath.Join(a.dir, id+".ogg")
	if err := os.WriteFile(file, ogg, 0o644); err != nil {
		return "", err
	}
	return file, nil
}

func (nativeInsertBackend) CaptureLearningInput(timeout int32) (string, error) {
	return native.CaptureLearningInput(timeout)
}
func (nativeInsertBackend) ReadCapturedLearningInput(handle uint64, timeout int32, holding string) (string, error) {
	return native.ReadCapturedLearningInput(handle, timeout, holding)
}
func (nativeInsertBackend) ReleaseLearningInput(handle uint64) { native.ReleaseLearningInput(handle) }
