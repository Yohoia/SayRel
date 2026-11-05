package recording

import (
	"context"
	"testing"
)

func TestPracticeScopeOwnershipAndCancellation(t *testing.T) {
	m := newMachine(&fakeHandler{})
	if err := m.BlockPractice(1); err != nil {
		t.Fatal(err)
	}
	if m.Start(ModeVoiceTranscript, true) != "" {
		t.Fatal("blocked guide started external dictation")
	}
	target := &PracticeTarget{ID: "first", Kind: "rewrite", Mode: ModeAskAnything, SelectedText: "你好🙂"}
	if err := m.SetPracticeTarget(1, target); err != nil {
		t.Fatal(err)
	}
	if err := m.SetPracticeTarget(2, target); err == nil {
		t.Fatal("another window took the scope")
	}
	if err := m.SetPracticeTarget(2, nil); err != nil {
		t.Fatal(err)
	}
	if m.Start(ModeTranslation, true) != "" {
		t.Fatal("practice accepted a different mode")
	}
	id := m.Start(ModeAskAnything, true)
	if id == "" {
		t.Fatal("practice did not start")
	}
	session := m.session
	target.SelectedText = "new selection"
	if err := m.SetPracticeTarget(1, target); err != nil {
		t.Fatal(err)
	}
	if session.Practice.Target.SelectedText != "你好🙂" {
		t.Fatal("active practice did not snapshot selection")
	}
	m.SwitchMode(ModeVoiceTranscript)
	if m.State().Context.Mode != ModeAskAnything {
		t.Fatal("chord upgrade escaped practice mode")
	}
	target.ID = "next"
	if err := m.SetPracticeTarget(1, target); err != nil {
		t.Fatal(err)
	}
	if session.ctx.Err() != context.Canceled || m.State().Phase != PhaseIdle {
		t.Fatal("step change did not cancel the old session")
	}
	if err := m.SetPracticeTarget(1, nil); err != nil {
		t.Fatal(err)
	}
	if m.Start(ModeVoiceTranscript, true) == "" {
		t.Fatal("closing practice left normal recording blocked")
	}
	m.Cancel()
}

func TestPracticeCannotStealNormalRecording(t *testing.T) {
	m := newMachine(&fakeHandler{})
	id := m.Start(ModeVoiceTranscript, true)
	if err := m.BlockPractice(1); err == nil {
		t.Fatal("guide blocked an existing normal recording")
	}
	if err := m.SetPracticeTarget(1, &PracticeTarget{ID: "practice", Kind: "translation", Mode: ModeTranslation}); err == nil {
		t.Fatal("practice took an existing normal recording")
	}
	if m.State().Context.SessionID != id {
		t.Fatal("normal recording was replaced")
	}
	m.Cancel()
}

func TestPracticeLifecycleNotifications(t *testing.T) {
	m := newMachine(&fakeHandler{})
	states := make(chan State, 16)
	m.OnState(func(s State) { states <- s })
	_ = m.SetPracticeTarget(1, &PracticeTarget{ID: "practice", Kind: "dictation", Mode: ModeVoiceTranscript})
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	m.PushPCM([]float32{.1}, id)
	completion := m.Finish()
	m.MarkStopped(id)
	if c := await(t, completion); c.Err != nil {
		t.Fatal(c.Err)
	}
	seen := map[Phase]bool{}
	for len(states) > 0 {
		seen[(<-states).Phase] = true
	}
	if !seen[PhaseStarting] || !seen[PhaseRecording] || !seen[PhaseFinishing] || !seen[PhaseIdle] {
		t.Fatalf("guide missed lifecycle state: %v", seen)
	}
}

func TestPracticeBlocksHistoryRetry(t *testing.T) {
	h := &savedHandler{prepare: func(context.Context) (Input, error) {
		t.Error("practice allowed history loading")
		return Input{}, nil
	}}
	m := New(h, Options{})
	_ = m.BlockPractice(1)
	if ch, err := m.RetryHistory("saved", false); err == nil || ch != nil {
		t.Fatal("history retry entered an open guide")
	}
}
