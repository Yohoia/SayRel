package recording

import (
	"context"
	"testing"
	"time"
)

type savedHandler struct {
	fakeHandler
	prepare func(context.Context) (Input, error)
}

func (h *savedHandler) PrepareHistoryRetry(ctx context.Context, _ string, _ bool, _ any) (Input, error) {
	return h.prepare(ctx)
}

func TestHistoryRetryReservesMachineAndCancellationReleasesIt(t *testing.T) {
	entered := make(chan struct{})
	h := &savedHandler{prepare: func(ctx context.Context) (Input, error) { close(entered); <-ctx.Done(); return Input{}, ctx.Err() }}
	m := New(h, Options{})
	defer m.Cancel()
	ch, err := m.RetryHistory("saved", false)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("prepare not called")
	}
	if m.State().Phase != PhaseFinishing || m.State().Context.SessionID != "saved" {
		t.Fatal("saved session not reserved")
	}
	if _, err := m.RetryHistory("other", false); err == nil {
		t.Fatal("parallel history retry allowed")
	}
	if id := m.start(ModeVoiceTranscript, false); id != "" {
		t.Fatal("started microphone session during history retry")
	}
	m.Cancel()
	select {
	case out := <-ch:
		if out.Err == nil {
			t.Fatal("cancel ignored")
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not finish")
	}
	if id := m.start(ModeVoiceTranscript, false); id == "" {
		t.Fatal("machine not released after cancel")
	}
}

func TestHistoryRetryKeepsIDAndFlagsWithoutMicrophoneDrain(t *testing.T) {
	h := &savedHandler{prepare: func(context.Context) (Input, error) {
		return Input{Kind: InputTranscript, Mode: ModeTranslation, Transcript: "saved"}, nil
	}}
	h.process = func(ctx context.Context, s *Session, input Input) (*Result, error) {
		if s.ID != "saved" || !s.HistoryRetry || !s.HistoryRefinement || s.Mode != ModeTranslation || input.Transcript != "saved" {
			t.Error("saved session identity or input changed")
		}
		return &Result{ID: s.ID, Mode: input.Mode}, nil
	}
	m := New(h, Options{})
	defer m.Cancel()
	ch, err := m.RetryHistory("saved", true)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case out := <-ch:
		if out.Err != nil || out.Result == nil {
			t.Fatalf("completion=%+v", out)
		}
	case <-time.After(time.Second):
		t.Fatal("saved retry waited for microphone")
	}
	if m.State().Phase != PhaseIdle {
		t.Fatal("machine not idle after retry")
	}
}
