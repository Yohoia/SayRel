package recording

import (
	"context"
	"testing"
)

type contextHandler struct {
	fakeHandler
	captures int
	marker   *int
}

func (h *contextHandler) BeginSessionContext(context.Context, any) any { h.captures++; return h.marker }
func (h *contextHandler) PrepareHistoryRetry(context.Context, string, bool, any) (Input, error) {
	return Input{Mode: ModeAskAnything, Kind: InputTranscript, Transcript: "saved", Context: "saved-context"}, nil
}

func TestRecordingRetainsStartContextAndPracticeDoesNotCapture(t *testing.T) {
	marker := 1
	h := &contextHandler{marker: &marker}
	h.process = func(_ context.Context, _ *Session, input Input) (*Result, error) {
		if input.Context != h.marker {
			t.Error("lost the start-time context")
		}
		return &Result{}, nil
	}
	m := New(h, Options{})
	id := m.Start(ModeAskAnything, true)
	if h.captures != 1 || m.session.CapturedContext != h.marker {
		t.Fatal("context was not started with the session")
	}
	m.MarkStreaming()
	m.PushPCM([]float32{.1}, id)
	completion := m.Finish()
	m.MarkStopped(id)
	if result := await(t, completion); result.Err != nil {
		t.Fatal(result.Err)
	}
	_ = m.SetPracticeTarget(1, &PracticeTarget{ID: "practice", Kind: "question", Mode: ModeAskAnything})
	m.Start(ModeAskAnything, true)
	if h.captures != 1 {
		t.Fatal("practice captured an external app")
	}
	m.Cancel()
}

func TestHistoryRetryNeverCapturesCurrentContext(t *testing.T) {
	h := &contextHandler{}
	h.process = func(_ context.Context, _ *Session, input Input) (*Result, error) {
		if input.Context != "saved-context" {
			t.Error("history context was replaced")
		}
		return &Result{}, nil
	}
	m := New(h, Options{})
	completion, err := m.RetryHistory("saved", false)
	if err != nil {
		t.Fatal(err)
	}
	if out := await(t, completion); out.Err != nil {
		t.Fatal(out.Err)
	}
	if h.captures != 0 {
		t.Fatal("history retry captured the foreground application")
	}
}
