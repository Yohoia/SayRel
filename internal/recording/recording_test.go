package recording

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type fakeHandler struct {
	nextID int

	startIssue *Issue
	beginLive  func(*Session) LiveSession
	process    func(ctx context.Context, s *Session, in Input) (*Result, error)
}

func (h *fakeHandler) NewID() string {
	h.nextID++
	return fmt.Sprintf("s-%d", h.nextID)
}

func (h *fakeHandler) SnapshotConfig() any { return map[string]any{} }

func (h *fakeHandler) DefaultMode() Mode { return ModeVoiceTranscript }

func (h *fakeHandler) StartIssue(Mode) *Issue { return h.startIssue }

func (h *fakeHandler) BeginLive(s *Session) LiveSession {
	if h.beginLive != nil {
		return h.beginLive(s)
	}
	return nil
}

func (h *fakeHandler) Process(ctx context.Context, s *Session, in Input) (*Result, error) {
	if h.process != nil {
		return h.process(ctx, s, in)
	}
	return &Result{ID: s.ID, Transcript: "raw", Refined: "refined", Mode: in.Mode, DurationMs: in.DurationMs}, nil
}

func newMachine(h *fakeHandler) *Machine {
	return New(h, Options{Handler: h, StopTimeout: 2 * time.Second, Countdown: time.Minute})
}

func TestShortcutChordUpgradeKeepsAudioAndSwitchesMode(t *testing.T) {
	h := &fakeHandler{}
	m := newMachine(h)
	defer m.Cancel()
	m.Dispatch(Event{Type: EventPress, Mode: ModeVoiceTranscript})
	id := m.State().Context.SessionID
	m.PushPCM([]float32{0.2, -0.2}, id)
	m.SwitchMode(ModeTranslation)
	if m.State().Context.SessionID != id || m.State().Context.Mode != ModeTranslation || m.session.Mode != ModeTranslation || len(m.session.Frames) != 1 {
		t.Fatal("chord upgrade replaced the audio session")
	}
	m.SetHandsFree()
	if !m.State().Context.HandsFree {
		t.Fatal("toggle release stopped recording")
	}
	h.startIssue = &Issue{Kind: IssueProvider, Service: IssueServiceRefinement, Message: "configure writing model"}
	m.SwitchMode(ModeAskAnything)
	if m.State().Phase != PhaseError || m.session != nil {
		t.Fatal("mode upgrade bypassed provider setup check")
	}
}

type fakeLive struct {
	partials chan string
	result   chan LiveOutcome
	once     sync.Once
}

func (l *fakeLive) PushPCM([]float32)          {}
func (l *fakeLive) Finish()                    {}
func (l *fakeLive) Partials() <-chan string    { return l.partials }
func (l *fakeLive) Result() <-chan LiveOutcome { return l.result }
func (l *fakeLive) Abort() {
	l.once.Do(func() {
		close(l.partials)
		close(l.result)
	})
}

func await(t *testing.T, ch <-chan Completion) Completion {
	t.Helper()
	select {
	case c := <-ch:
		return c
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for completion")
		return Completion{}
	}
}

func TestInitialStateIdle(t *testing.T) {
	m := newMachine(&fakeHandler{})
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("initial phase = %s, want idle", s.Phase)
	}
	if m.IsDisabled() {
		t.Fatal("machine should start enabled")
	}
}

func TestStartTransitionsToStarting(t *testing.T) {
	m := newMachine(&fakeHandler{})
	id := m.start(ModeVoiceTranscript, false)
	if id == "" {
		t.Fatal("start did not create a session")
	}
	s := m.State()
	if s.Phase != PhaseStarting {
		t.Fatalf("phase = %s, want starting", s.Phase)
	}
	if !s.Context.IsStartingMicrophone {
		t.Fatal("isStartingMicrophone should be true")
	}
	if s.Context.SessionID != id {
		t.Fatalf("session id = %q, want %q", s.Context.SessionID, id)
	}
}

func TestMarkStreamingTransitionsToRecording(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	if s := m.State(); s.Phase != PhaseRecording {
		t.Fatalf("phase = %s, want recording", s.Phase)
	}
}

func TestStartIgnoredWhileActive(t *testing.T) {
	m := newMachine(&fakeHandler{})
	first := m.start(ModeVoiceTranscript, false)
	second := m.start(ModeVoiceTranscript, false)
	if second != "" {
		t.Fatalf("second start returned %q, want empty", second)
	}
	if s := m.State(); s.Context.SessionID != first {
		t.Fatalf("session changed to %q, want %q", s.Context.SessionID, first)
	}
}

func TestPushPcmAccumulatesAndIgnoresStale(t *testing.T) {
	m := newMachine(&fakeHandler{})
	id := m.start(ModeVoiceTranscript, false)
	m.PushPCM([]float32{1, 2}, id)
	m.PushPCM([]float32{3, 4}, "stale-id")
	m.PushPCM([]float32{5}, id)
	m.mu.Lock()
	defer m.mu.Unlock()
	merged := mergeFrames(m.session.Frames)
	if len(merged) != 3 {
		t.Fatalf("merged frames = %v, want 3 elements (stale chunk ignored)", merged)
	}
	if merged[0] != 1 || merged[1] != 2 || merged[2] != 5 {
		t.Fatalf("merged frames = %v, want [1 2 5]", merged)
	}
}

func TestReleaseFinishesAndReturnsToIdle(t *testing.T) {
	h := &fakeHandler{}
	var processed Input
	done := make(chan struct{})
	h.process = func(_ context.Context, s *Session, in Input) (*Result, error) {
		processed = in
		close(done)
		return &Result{ID: s.ID, Transcript: "raw", Refined: "refined", Mode: in.Mode}, nil
	}
	m := newMachine(h)
	id := m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	m.PushPCM([]float32{1, 2, 3}, id)

	ch := m.Finish()
	if ch == nil {
		t.Fatal("Finish returned nil channel")
	}
	m.MarkStopped(id)
	c := await(t, ch)
	if c.Err != nil {
		t.Fatal(c.Err)
	}
	<-done
	if processed.Kind != InputAudio || len(processed.PCM) != 3 {
		t.Fatalf("processed input kind=%s pcm=%v", processed.Kind, processed.PCM)
	}
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase after completion = %s, want idle", s.Phase)
	}
	if c.Result == nil || c.Result.Refined != "refined" {
		t.Fatalf("unexpected result %+v", c.Result)
	}
}

func TestFinishWithoutSessionReturnsNil(t *testing.T) {
	m := newMachine(&fakeHandler{})
	if ch := m.Finish(); ch != nil {
		t.Fatal("Finish with no session should return nil")
	}
}

func TestFinishTimesOutWhileStopping(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.start(ModeVoiceTranscript, false)
	ch := m.Finish()
	if ch == nil {
		t.Fatal("Finish returned nil channel")
	}
	c := await(t, ch)
	if c.Err == nil {
		t.Fatal("expected stop timeout error")
	}
	if s := m.State(); s.Phase != PhaseError {
		t.Fatalf("phase = %s, want error", s.Phase)
	}
}

func TestCancelReturnsToIdle(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	m.Cancel()
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase = %s, want idle", s.Phase)
	}
}

func TestProcessErrorFailsSession(t *testing.T) {
	h := &fakeHandler{}
	h.process = func(context.Context, *Session, Input) (*Result, error) {
		return nil, errors.New("asr failed")
	}
	m := newMachine(h)
	id := m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	m.PushPCM([]float32{1}, id)
	ch := m.Finish()
	m.MarkStopped(id)
	c := await(t, ch)
	if c.Err == nil || c.Err.Error() != "asr failed" {
		t.Fatalf("err = %v, want asr failed", c.Err)
	}
	if s := m.State(); s.Phase != PhaseError {
		t.Fatalf("phase = %s, want error", s.Phase)
	}
	if s := m.State(); s.Context.Issue == nil || s.Context.Issue.Kind != IssueProcessing {
		t.Fatalf("issue = %+v, want processing issue", s.Context.Issue)
	}
}

func TestSetDisabledCancels(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.start(ModeVoiceTranscript, false)
	m.SetDisabled(true)
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase = %s, want idle", s.Phase)
	}
	if id := m.start(ModeVoiceTranscript, false); id != "" {
		t.Fatalf("disabled machine started a session %q", id)
	}
}

func TestStartIssueEntersError(t *testing.T) {
	h := &fakeHandler{startIssue: &Issue{Kind: IssueProcessing, Message: "Enable Desktop commands first."}}
	m := newMachine(h)
	if id := m.start(ModeDesktopCommand, false); id != "" {
		t.Fatalf("start with issue returned %q, want empty", id)
	}
	if s := m.State(); s.Phase != PhaseError || s.Context.Issue == nil {
		t.Fatalf("state = %+v, want error with issue", m.State())
	}
}

func TestOnPartialRoutesLivePartials(t *testing.T) {
	live := &fakeLive{partials: make(chan string, 4), result: make(chan LiveOutcome, 1)}
	h := &fakeHandler{beginLive: func(*Session) LiveSession { return live }}
	m := newMachine(h)
	id := m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	allowPreviewForTest(m)

	received := make(chan [2]string, 4)
	unsub := m.OnPartial(func(sessionID, text string) {
		received <- [2]string{sessionID, text}
	})
	m.PushPCM(previewSpeechChunk(), id)

	live.partials <- "你好"
	live.partials <- "你好世界"

	for i, want := range []string{"你好", "你好世界"} {
		select {
		case got := <-received:
			if got[0] != id || got[1] != want {
				t.Fatalf("partial %d = %q/%q, want %q/%q", i, got[0], got[1], id, want)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for partial %d", i)
		}
	}

	unsub()
	m.Cancel()
}

func TestSilentSessionDoesNotDisplayProviderWords(t *testing.T) {
	m := newMachine(&fakeHandler{})
	defer m.Cancel()
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	var seen []string
	m.OnPartial(func(_ string, text string) { seen = append(seen, text) })
	// A provider may return a speculative transcript before any microphone
	// audio or after receiving only digital silence. Neither is live speech.
	m.emitPartial(id, "不是")
	m.PushPCM(make([]float32, 2048), id)
	m.emitPartial(id, "不是")
	if len(seen) != 0 {
		t.Fatalf("silent recording displayed provider words: %q", seen)
	}
	noise := make([]float32, 2048)
	for i := range noise {
		if i%2 == 0 {
			noise[i] = .006
		} else {
			noise[i] = -.006
		}
	}
	m.PushPCM(noise, id)
	m.emitPartial(id, "启动噪声")
	if len(seen) != 0 {
		t.Fatalf("microphone noise displayed provider words: %q", seen)
	}
	allowPreviewForTest(m)
	m.PushPCM(previewSpeechChunk(), id)
	m.emitPartial(id, "本轮语音")
	m.PushPCM(make([]float32, 2048), id)
	m.emitPartial(id, "本轮语音，停顿后修正")
	if len(seen) != 2 || seen[0] != "本轮语音" || seen[1] != "本轮语音，停顿后修正" {
		t.Fatal("speech or corrections after a pause were suppressed", seen)
	}
	m.Cancel()
	next := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	m.emitPartial(next, "不是")
	if len(seen) != 2 {
		t.Fatal("previous recording's audio opened the next silent preview", seen)
	}
}

func TestPreviewWarmupSuppressesStartFeedback(t *testing.T) {
	m := newMachine(&fakeHandler{})
	defer m.Cancel()
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	var seen []string
	m.OnPartial(func(_ string, text string) { seen = append(seen, text) })
	// The record-start sound is captured after the microphone opens. Even if
	// it is loud enough to satisfy the energy gate, it must not become a live
	// caption during the warmup window.
	m.PushPCM(previewSpeechChunk(), id)
	m.emitPartial(id, "启动提示音")
	if len(seen) != 0 {
		t.Fatalf("start feedback leaked into live caption: %q", seen)
	}
	allowPreviewForTest(m)
	m.PushPCM(previewSpeechChunk(), id)
	m.emitPartial(id, "真正语音")
	if len(seen) != 1 || seen[0] != "真正语音" {
		t.Fatalf("speech after warmup was suppressed: %q", seen)
	}
}

func previewSpeechChunk() []float32 {
	chunk := make([]float32, 2048)
	for i := range chunk {
		if i%2 == 0 {
			chunk[i] = .08
		} else {
			chunk[i] = -.08
		}
	}
	return chunk
}

func TestLatePartialsCannotReachAnotherOrStoppedSession(t *testing.T) {
	m := newMachine(&fakeHandler{})
	defer m.Cancel()
	old := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	allowPreviewForTest(m)
	m.Cancel()
	current := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	allowPreviewForTest(m)
	m.PushPCM(previewSpeechChunk(), current)
	var seen []string
	m.OnPartial(func(_ string, text string) { seen = append(seen, text) })
	drain := func(id, text string) { ch := make(chan string, 1); ch <- text; close(ch); m.forwardPartials(id, ch) }
	drain(old, "late previous session")
	if len(seen) != 0 {
		t.Fatal("previous session partial reached the active session")
	}
	drain(current, "current session")
	if len(seen) != 1 || seen[0] != "current session" {
		t.Fatal("current partial lost")
	}
	m.MarkStopped(current)
	drain(current, "after stop")
	if len(seen) != 1 {
		t.Fatal("partial after microphone stop was displayed")
	}
}

func allowPreviewForTest(m *Machine) {
	m.mu.Lock()
	if m.session != nil {
		m.session.StartedAt = time.Now().Add(-previewWarmupDuration)
		m.session.previewWarmupUntil = time.Now().Add(-previewWarmupDuration)
	}
	m.mu.Unlock()
}

func TestCountdownPublishesTimeoutState(t *testing.T) {
	h := &fakeHandler{}
	m := New(h, Options{Handler: h, Countdown: 30 * time.Second, StopTimeout: time.Second})
	states := make(chan State, 8)
	m.OnState(func(s State) {
		if s.Context.RecorderTimeoutState != nil {
			states <- s
		}
	})
	m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()

	select {
	case s := <-states:
		if s.Context.RecorderTimeoutState == nil {
			t.Fatal("expected recorderTimeoutState")
		}
		ts := s.Context.RecorderTimeoutState
		if ts.RemainingTime <= 0 || ts.RemainingTime > 30 {
			t.Fatalf("remaining = %d, want 1..30", ts.RemainingTime)
		}
		if ts.TimeUntilCountdown != 0 {
			t.Fatalf("timeUntilCountdown = %d, want 0 for a 30s countdown", ts.TimeUntilCountdown)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for countdown state")
	}
	m.Cancel()
}

func TestLongPressCancelsAndEntersLongPressing(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	m.Dispatch(Event{Type: EventLongPress})

	if s := m.State(); s.Phase != PhaseLongPressing {
		t.Fatalf("phase = %s, want long_pressing", s.Phase)
	}
	m.mu.Lock()
	if m.session != nil {
		t.Fatal("session should be released after long press")
	}
	m.mu.Unlock()

	m.Dispatch(Event{Type: EventRelease})
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase after release = %s, want idle", s.Phase)
	}
}

func TestLongPressIgnoredWhenIdle(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.Dispatch(Event{Type: EventLongPress})
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase = %s, want idle", s.Phase)
	}
}

func TestDispatchEventStartSetsHandsFree(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.Dispatch(Event{Type: EventStart})
	sid := m.State().Context.SessionID
	if sid == "" {
		t.Fatal("EventStart did not create a session")
	}
	if !m.State().Context.HandsFree {
		t.Fatal("EventStart should set handsFree")
	}
	m.Cancel()
}

func TestDispatchEventFinishCompletes(t *testing.T) {
	h := &fakeHandler{}
	m := newMachine(h)
	m.Dispatch(Event{Type: EventStart})
	sid := m.State().Context.SessionID
	m.MarkStreaming()
	m.PushPCM([]float32{1, 2}, sid)

	ch := m.Dispatch(Event{Type: EventFinish})
	if ch == nil {
		t.Fatal("EventFinish returned nil completion")
	}
	m.MarkStopped(sid)
	c := await(t, ch)
	if c.Err != nil {
		t.Fatal(c.Err)
	}
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase after finish = %s, want idle", s.Phase)
	}
}

func TestDispatchEventCancelReturnsToIdle(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.Dispatch(Event{Type: EventStart})
	m.MarkStreaming()
	m.Dispatch(Event{Type: EventCancel})
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase after cancel = %s, want idle", s.Phase)
	}
}

func TestDispatchEventErrorFailsSession(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.Dispatch(Event{Type: EventStart})
	m.MarkStreaming()
	m.Dispatch(Event{Type: EventError, Error: "mic died"})

	if s := m.State(); s.Phase != PhaseError {
		t.Fatalf("phase = %s, want error", s.Phase)
	}
	if s := m.State(); s.Context.Issue == nil || s.Context.Issue.Kind != IssueMicrophone {
		t.Fatalf("issue = %+v, want microphone issue", m.State().Context.Issue)
	}
}

func TestFailRetainsRetryInput(t *testing.T) {
	h := &fakeHandler{}
	h.process = func(context.Context, *Session, Input) (*Result, error) {
		return nil, errors.New("asr failed")
	}
	m := newMachine(h)
	id := m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	m.PushPCM([]float32{1, 2}, id)

	ch := m.Finish()
	m.MarkStopped(id)
	c := await(t, ch)
	if c.Err == nil {
		t.Fatal("expected processing error")
	}
	s := m.State()
	if s.Phase != PhaseError {
		t.Fatalf("phase = %s, want error", s.Phase)
	}
	if s.Context.Issue == nil || !s.Context.Issue.CanRetry {
		t.Fatalf("issue = %+v, want retryable processing issue", s.Context.Issue)
	}
}

func TestRetryReprocessesRetainedInput(t *testing.T) {
	calls := 0
	h := &fakeHandler{}
	h.process = func(_ context.Context, s *Session, in Input) (*Result, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("transient asr failure")
		}
		if len(in.PCM) != 3 {
			t.Fatalf("retry pcm length = %d, want retained 3", len(in.PCM))
		}
		return &Result{ID: s.ID, Transcript: "raw", Refined: "refined", Mode: in.Mode}, nil
	}
	m := newMachine(h)
	id := m.start(ModeVoiceTranscript, false)
	m.MarkStreaming()
	m.PushPCM([]float32{1, 2, 3}, id)

	ch := m.Finish()
	m.MarkStopped(id)
	if c := await(t, ch); c.Err == nil {
		t.Fatal("first run should fail")
	}

	ch = m.Dispatch(Event{Type: EventRetry})
	if ch == nil {
		t.Fatal("retry returned nil completion")
	}
	c := await(t, ch)
	if c.Err != nil {
		t.Fatal(c.Err)
	}
	if c.Result == nil || c.Result.Refined != "refined" {
		t.Fatalf("unexpected retry result %+v", c.Result)
	}
	if s := m.State(); s.Phase != PhaseIdle {
		t.Fatalf("phase after retry = %s, want idle", s.Phase)
	}
}

func TestRetryWithoutRetainedInputStartsFresh(t *testing.T) {
	m := newMachine(&fakeHandler{})
	if ch := m.Dispatch(Event{Type: EventRetry}); ch != nil {
		t.Fatal("retry without retained input should return nil")
	}
	s := m.State()
	if s.Phase != PhaseStarting || !s.Context.HandsFree {
		t.Fatalf("state = %+v, want starting hands-free", s)
	}
	m.Cancel()
}

func TestTypelessCountdownDefaultAndNativeStopHandoff(t *testing.T) {
	if got := New(&fakeHandler{}, Options{}).opts.Countdown; got != 9*time.Minute {
		t.Fatalf("default maximum: %s", got)
	}
	done := make(chan Completion, 1)
	var m *Machine
	m = New(&fakeHandler{}, Options{Countdown: time.Second, StopTimeout: time.Second, OnTimeout: func() {
		id := m.State().Context.SessionID
		ch := m.Finish()
		m.MarkStopped(id)
		if ch != nil {
			done <- <-ch
		}
	}})
	m.Dispatch(Event{Type: EventStart})
	m.MarkStreaming()
	m.PushPCM([]float32{.1, -.1}, m.State().Context.SessionID)
	select {
	case c := <-done:
		if c.Err != nil || c.Result == nil {
			t.Fatalf("timed result lost: %+v", c)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout never stopped/processed recording")
	}
	if m.State().Phase != PhaseIdle {
		t.Fatalf("phase: %s", m.State().Phase)
	}
}

func TestTranslationTargetSnapshotUpdatesOnlyBeforeProcessing(t *testing.T) {
	m := newMachine(&fakeHandler{})
	m.start(ModeTranslation, true)
	m.UpdateSessionConfig(func(any) any { return "ja" })
	if m.session.Config != "ja" {
		t.Fatal("active target did not update")
	}
	m.Cancel()
	called := false
	m.UpdateSessionConfig(func(any) any { called = true; return "en" })
	if called {
		t.Fatal("changed inactive session")
	}
}
