package main

import (
	"context"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/recording"
)

type historyCaptureHandler struct {
	recording.Handler
	entered chan struct{}
}

func (*historyCaptureHandler) NewID() string       { return "new" }
func (*historyCaptureHandler) SnapshotConfig() any { return nil }
func (h *historyCaptureHandler) PrepareHistoryRetry(ctx context.Context, _ string, _ bool, _ any) (recording.Input, error) {
	close(h.entered)
	<-ctx.Done()
	return recording.Input{}, ctx.Err()
}

func TestRejectedStartDuringHistoryDoesNotOpenNativeCapture(t *testing.T) {
	h := &historyCaptureHandler{entered: make(chan struct{})}
	m := recording.New(h, recording.Options{})
	defer m.Cancel()
	completion, err := m.RetryHistory("saved", false)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-h.entered:
	case <-time.After(time.Second):
		t.Fatal("history retry not reserved")
	}
	// No floating window or native backend is provided: an ignored start
	// must return without touching either, or changing the capture generation.
	c := &recordingController{machine: m}
	c.startMode(recording.ModeVoiceTranscript, true)
	if c.generation.Load() != 0 || c.sessionID != "" {
		t.Fatal("rejected start changed native capture state")
	}
	m.Cancel()
	select {
	case <-completion:
	case <-time.After(time.Second):
		t.Fatal("history retry did not cancel")
	}
}
