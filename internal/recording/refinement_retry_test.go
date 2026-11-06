package recording

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRefinementFallbackRetainsTranscriptAndRetriesWithoutAudio(t *testing.T) {
	calls := 0
	h := &fakeHandler{}
	h.process = func(_ context.Context, s *Session, in Input) (*Result, error) {
		calls++
		if calls == 1 {
			return &Result{ID: s.ID, Mode: in.Mode, Transcript: "原始转写🙂", Refined: "原始转写🙂", DurationMs: 123, RefinementKind: "fallback"}, nil
		}
		if in.Kind != InputTranscript || in.Transcript != "原始转写🙂" || len(in.PCM) != 0 || in.DurationMs != 123 {
			t.Fatalf("retry re-recorded or lost original transcript: %+v", in)
		}
		if calls == 2 {
			return nil, errors.New("writing provider unavailable")
		}
		return &Result{ID: s.ID, Mode: in.Mode, Refined: "润写后的文字", Delivery: "card", RefinementKind: "completed"}, nil
	}
	m := newMachine(h)
	defer m.Cancel()
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	m.PushPCM([]float32{.1}, id)
	completion := m.Finish()
	m.MarkStopped(id)
	if out := await(t, completion); out.Err != nil {
		t.Fatal(out.Err)
	}
	state := m.State()
	if state.Phase != PhaseIdle || state.Context.Issue == nil || state.Context.Issue.Kind != IssueRefinement || !state.Context.Issue.CanRetry {
		t.Fatal("fallback was reported as an ordinary success")
	}
	completion = m.retry()
	if completion == nil {
		t.Fatal("fallback retry did not start")
	}
	if out := await(t, completion); out.Err == nil {
		t.Fatal("retry fixture did not fail")
	}
	if state = m.State(); state.Context.Issue == nil || !state.Context.Issue.CanRetry {
		t.Fatal("failed refinement retry lost the transcript")
	}
	completion = m.retry()
	if completion == nil {
		t.Fatal("second retry unavailable")
	}
	out := await(t, completion)
	if out.Err != nil || out.Result.ID != id || out.Result.Delivery != "card" || m.State().Context.Issue != nil {
		t.Fatalf("retry completion: %+v", out)
	}
}

func TestCancelAndNewRecordingClearRefinementRetry(t *testing.T) {
	for _, action := range []string{"cancel", "new-recording", "disable", "guide"} {
		t.Run(action, func(t *testing.T) {
			h := &fakeHandler{process: func(_ context.Context, s *Session, in Input) (*Result, error) {
				return &Result{ID: s.ID, Mode: in.Mode, Transcript: "原文", Refined: "原文", RefinementKind: "fallback"}, nil
			}}
			m := newMachine(h)
			defer m.Cancel()
			id := m.Start(ModeVoiceTranscript, true)
			m.MarkStreaming()
			m.PushPCM([]float32{.1}, id)
			done := m.Finish()
			m.MarkStopped(id)
			await(t, done)
			if action == "cancel" {
				m.Cancel()
			} else if action == "disable" {
				m.SetDisabled(true)
				m.SetDisabled(false)
			} else if action == "guide" {
				if err := m.BlockPractice(1); err != nil {
					t.Fatal(err)
				}
			} else {
				m.Start(ModeVoiceTranscript, true)
				m.Cancel()
			}
			if m.State().Context.Issue != nil {
				t.Fatal("old fallback issue survived reset")
			}
			if completion := m.retry(); completion != nil {
				t.Fatal("reset retained the previous transcript")
			}
		})
	}
}

func TestCancellingRefinementRetryDoesNotDeliverLateText(t *testing.T) {
	entered := make(chan struct{})
	h := &fakeHandler{}
	h.process = func(ctx context.Context, s *Session, in Input) (*Result, error) {
		if in.Kind == InputAudio {
			return &Result{ID: s.ID, Transcript: "原文", Refined: "原文", RefinementKind: "fallback", Mode: in.Mode}, nil
		}
		close(entered)
		<-ctx.Done()
		return &Result{ID: s.ID, Refined: "迟到结果", Delivery: "card"}, nil
	}
	m := newMachine(h)
	defer m.Cancel()
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	m.PushPCM([]float32{.1}, id)
	ch := m.Finish()
	m.MarkStopped(id)
	await(t, ch)
	ch = m.retry()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("retry did not start")
	}
	m.Cancel()
	if out := await(t, ch); out.Err == nil || out.Result != nil {
		t.Fatal("cancelled retry delivered a late answer")
	}
	if m.State().Phase != PhaseIdle || m.State().Context.Issue != nil {
		t.Fatal("cancelled retry changed idle state")
	}
}

func TestRepeatedAudioRetryKeepsRetainedRecording(t *testing.T) {
	calls := 0
	h := &fakeHandler{process: func(_ context.Context, s *Session, in Input) (*Result, error) {
		calls++
		if len(in.PCM) != 2 {
			t.Fatal("recording lost during retry")
		}
		if calls < 3 {
			return nil, errors.New("provider unavailable")
		}
		return &Result{ID: s.ID, Refined: "成功"}, nil
	}}
	m := newMachine(h)
	defer m.Cancel()
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	m.PushPCM([]float32{.1, .2}, id)
	ch := m.Finish()
	m.MarkStopped(id)
	if out := await(t, ch); out.Err == nil {
		t.Fatal("fixture did not fail")
	}
	if out := await(t, m.retry()); out.Err == nil {
		t.Fatal("retry fixture did not fail")
	}
	if out := await(t, m.retry()); out.Err != nil || out.Result == nil {
		t.Fatal("second audio retry lost retained PCM")
	}
}

func TestOpeningGuideDiscardsRetainedExternalAudioRetry(t *testing.T) {
	h := &fakeHandler{process: func(context.Context, *Session, Input) (*Result, error) {
		return nil, errors.New("provider unavailable")
	}}
	m := newMachine(h)
	defer m.Cancel()
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	m.PushPCM([]float32{.1}, id)
	ch := m.Finish()
	m.MarkStopped(id)
	if out := await(t, ch); out.Err == nil {
		t.Fatal("fixture did not fail")
	}
	if err := m.BlockPractice(1); err != nil {
		t.Fatal(err)
	}
	if ch = m.retry(); ch != nil {
		t.Fatal("guide allowed a retained external dictation to run")
	}
	if err := m.SetPracticeTarget(1, nil); err != nil {
		t.Fatal(err)
	}
	if ch = m.retry(); ch != nil {
		t.Fatal("closing the guide restored stale external audio")
	}
}
