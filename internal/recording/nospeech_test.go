package recording

import (
	"context"
	"sync"
	"testing"
	"time"
)

// Typeless's 1s delay / 5s window / 100ms interval are shortened
// proportionally: 40ms / 120ms / 5ms.
const (
	testDelay  = 40 * time.Millisecond
	testWindow = 120 * time.Millisecond
)

// noSpeechHandler records RecordNoSpeech calls on top of fakeHandler.
type noSpeechHandler struct {
	fakeHandler
	mu       sync.Mutex
	recorded []Input
	ids      []string
}

func (h *noSpeechHandler) RecordNoSpeech(_ context.Context, s *Session, in Input) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.ids = append(h.ids, s.ID)
	h.recorded = append(h.recorded, in)
	return nil
}

func (h *noSpeechHandler) calls() ([]string, []Input) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.ids...), append([]Input(nil), h.recorded...)
}

func newNoSpeechMachine(h Handler, onNoSpeech func(string)) *Machine {
	return New(h, Options{
		Handler: h, StopTimeout: 2 * time.Second, Countdown: time.Minute,
		NoSpeechDelay: testDelay, NoSpeechWindow: testWindow,
		NoSpeechInterval: 5 * time.Millisecond, OnNoSpeech: onNoSpeech,
	})
}

// streaming starts a session, enters recording and delivers one silent
// first frame so the recorder's mediaStream exists.
func streaming(m *Machine, handsFree bool) string {
	id := m.Start(ModeVoiceTranscript, handsFree)
	m.MarkStreaming()
	m.PushPCM(make([]float32, 512), id)
	return id
}

func waitPhase(t *testing.T, m *Machine, want Phase, within time.Duration) State {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		if st := m.State(); st.Phase == want {
			return st
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("phase = %s, want %s", m.State().Phase, want)
	return State{}
}

func expectStillRecording(t *testing.T, m *Machine) {
	t.Helper()
	time.Sleep(testDelay + testWindow + 80*time.Millisecond)
	if st := m.State(); st.Phase != PhaseRecording {
		t.Fatalf("phase = %s (issue %+v), want recording", st.Phase, st.Context.Issue)
	}
}

func TestNoSpeechDefaultsMatchTypeless(t *testing.T) {
	m := New(&fakeHandler{}, Options{})
	if m.opts.NoSpeechDelay != time.Second || m.opts.NoSpeechWindow != 5*time.Second || m.opts.NoSpeechInterval != 100*time.Millisecond {
		t.Fatalf("defaults = %v/%v/%v, want 1s/5s/100ms", m.opts.NoSpeechDelay, m.opts.NoSpeechWindow, m.opts.NoSpeechInterval)
	}
}

func TestSilentRecordingStopsWithRecoverableErrorAndIsRecorded(t *testing.T) {
	processed := false
	h := &noSpeechHandler{fakeHandler: fakeHandler{process: func(context.Context, *Session, Input) (*Result, error) {
		processed = true
		return nil, nil
	}}}
	var mu sync.Mutex
	var stopped []string
	m := newNoSpeechMachine(h, func(id string) { mu.Lock(); stopped = append(stopped, id); mu.Unlock() })
	id := streaming(m, true)
	m.PushPCM(make([]float32, 4096), id)

	st := waitPhase(t, m, PhaseError, time.Second)
	if st.Context.Issue == nil || st.Context.Issue.Kind != IssueNoSpeech || st.Context.Issue.CanRetry {
		t.Fatalf("issue = %+v, want non-retryable no-speech", st.Context.Issue)
	}
	if st.Context.Issue.Message != NoSpeechMessage {
		t.Fatalf("message = %q", st.Context.Issue.Message)
	}
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	if len(stopped) != 1 || stopped[0] != id {
		t.Fatalf("OnNoSpeech = %v, want [%s]", stopped, id)
	}
	mu.Unlock()
	if processed {
		t.Fatal("RECORD.STOP to error must not transcribe the audio")
	}
	if m.retryInput != nil {
		t.Fatal("no-speech keeps no bar retry input")
	}
	ids, inputs := h.calls()
	if len(ids) != 1 || ids[0] != id {
		t.Fatalf("RecordNoSpeech ids = %v, want [%s]", ids, id)
	}
	if got := len(inputs[0].PCM); got != 512+4096 {
		t.Fatalf("recorded PCM = %d samples, want all %d captured", got, 512+4096)
	}
	if inputs[0].DurationMs <= 0 || inputs[0].Mode != ModeVoiceTranscript {
		t.Fatalf("recorded input = %+v", inputs[0])
	}
	if c := m.Finish(); c != nil {
		t.Fatal("finish after no-speech must not start processing")
	}
}

func TestPracticeNoSpeechIsNotRecorded(t *testing.T) {
	h := &noSpeechHandler{}
	m := newNoSpeechMachine(h, nil)
	id := m.Start(ModeVoiceTranscript, true)
	m.mu.Lock()
	m.session.Practice = &OwnedPracticeTarget{OwnerID: 1}
	m.mu.Unlock()
	m.MarkStreaming()
	m.PushPCM(make([]float32, 512), id)
	waitPhase(t, m, PhaseError, time.Second)
	time.Sleep(20 * time.Millisecond)
	if ids, _ := h.calls(); len(ids) != 0 {
		t.Fatalf("practice no-speech recorded: %v", ids)
	}
}

func TestNoSpeechWaitsForDelayAndFullWindow(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	started := time.Now()
	streaming(m, true)
	waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(started); elapsed < testDelay+testWindow {
		t.Fatalf("no-speech after %v, want >= delay+window", elapsed)
	}
}

func TestSoundDuringWindowEndsDetection(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	id := streaming(m, true)
	time.Sleep(testDelay + 30*time.Millisecond) // inside the window
	speech := make([]float32, 2048)
	speech[100] = 0.02
	m.PushPCM(speech, id)
	expectStillRecording(t, m)
	// Detection resolved once; later silence must not reopen it.
	m.PushPCM(make([]float32, 4096), id)
	expectStillRecording(t, m)
	m.Cancel()
}

func TestSoundBeforeAnalyserConnectsIsNotHeard(t *testing.T) {
	// Co() connects a fresh AnalyserNode when detection starts; audio from
	// the 1s delay never reaches it.
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	id := m.Start(ModeVoiceTranscript, true)
	m.MarkStreaming()
	speech := make([]float32, 2048)
	speech[2047] = -0.5
	m.PushPCM(speech, id)
	st := waitPhase(t, m, PhaseError, time.Second)
	if st.Context.Issue == nil || st.Context.Issue.Kind != IssueNoSpeech {
		t.Fatalf("issue = %+v, want no-speech", st.Context.Issue)
	}
}

func TestNoAudioStreamBeforeDelaySkipsDetection(t *testing.T) {
	// recorderState.mediaStream appears on the first audio frame. Without it
	// at the 1s mark, Co() throws and VOLUME.DETECTION_ERROR is ignored.
	called := false
	m := newNoSpeechMachine(&fakeHandler{}, func(string) { called = true })
	id := m.Start(ModeVoiceTranscript, true)
	time.Sleep(testDelay + 20*time.Millisecond)
	m.MarkStreaming()
	m.PushPCM(make([]float32, 4096), id) // silent, but detection is gone
	expectStillRecording(t, m)
	if called {
		t.Fatal("OnNoSpeech after skipped detection")
	}
	m.Cancel()
}

func TestDetectionClockStartsAtEntryNotMicrophoneStart(t *testing.T) {
	// The original clock is independent of getUserMedia: frames that arrive
	// before MarkStreaming still provide the stream.
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	id := m.Start(ModeVoiceTranscript, true)
	started := time.Now()
	m.PushPCM(make([]float32, 512), id)
	time.Sleep(testDelay / 2)
	m.MarkStreaming()
	waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(started); elapsed > testDelay+testWindow+100*time.Millisecond {
		t.Fatalf("no-speech after %v; clock must start at entry", elapsed)
	}
}

func TestNoSpeechCancelledByFinishCancelAndLongPress(t *testing.T) {
	for name, stop := range map[string]func(*Machine, string){
		"finish":    func(m *Machine, id string) { m.Finish(); m.MarkStopped(id) },
		"cancel":    func(m *Machine, _ string) { m.Cancel() },
		"longPress": func(m *Machine, _ string) { m.longPress() },
	} {
		t.Run(name, func(t *testing.T) {
			called := false
			h := &noSpeechHandler{}
			m := newNoSpeechMachine(h, func(string) { called = true })
			id := streaming(m, true)
			time.Sleep(testDelay + 20*time.Millisecond) // detection running
			stop(m, id)
			time.Sleep(testWindow + 80*time.Millisecond)
			if st := m.State(); st.Context.Issue != nil && st.Context.Issue.Kind == IssueNoSpeech {
				t.Fatalf("stale no-speech after %s: %+v", name, st)
			}
			if ids, _ := h.calls(); called || len(ids) != 0 {
				t.Fatalf("no-speech side effects after %s", name)
			}
		})
	}
}

func TestModeSwitchKeepsDetectionRunning(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	started := time.Now()
	streaming(m, true)
	time.Sleep(testDelay + 20*time.Millisecond)
	m.SwitchMode(ModeAskAnything)
	st := waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(started); elapsed > testDelay+testWindow+150*time.Millisecond {
		t.Fatalf("detection restarted: no-speech after %v", elapsed)
	}
	if st.Context.Mode != ModeAskAnything || st.Context.Issue.Kind != IssueNoSpeech {
		t.Fatalf("state = %+v", st.Context)
	}
}

func TestNoSpeechFromOldSessionCannotFailNewSession(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	streaming(m, true)
	time.Sleep(testDelay + 20*time.Millisecond)
	m.Cancel()
	id := streaming(m, true)
	time.Sleep(testDelay + 20*time.Millisecond)
	speech := make([]float32, 2048)
	speech[0] = 0.1
	m.PushPCM(speech, id)
	expectStillRecording(t, m)
	if st := m.State(); st.Context.SessionID != id {
		t.Fatalf("session = %s, want %s", st.Context.SessionID, id)
	}
	m.Cancel()
}

func TestNoSpeechRecordingCanStartAgain(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	streaming(m, true)
	waitPhase(t, m, PhaseError, time.Second)
	// Typeless error state accepts PRIMARY_KEY.DOWN → initializingForTapOrHold.
	if id := m.Start(ModeVoiceTranscript, false); id == "" {
		t.Fatal("start after no-speech rejected")
	}
	if st := m.State(); st.Phase != PhaseStarting || st.Context.Issue != nil {
		t.Fatalf("state = %+v", st)
	}
	m.Cancel()
}

// Clock start: recording_active entry.

func TestToggleClockStartsOnKeyRelease(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	streaming(m, false)
	// Key still held (awaiting_long_press_or_tap): no detection.
	expectStillRecording(t, m)
	released := time.Now()
	m.SetHandsFree() // PRIMARY_KEY.UP → recording_active.handsFree
	waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(released); elapsed < testDelay+testWindow {
		t.Fatalf("no-speech %v after release, want >= delay+window", elapsed)
	}
}

func TestKeyReleasedDuringInitializationStartsClockOnRelease(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	id := m.Start(ModeVoiceTranscript, false)
	released := time.Now()
	m.SetHandsFree() // released while starting
	m.PushPCM(make([]float32, 512), id)
	m.MarkStreaming()
	waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(released); elapsed < testDelay+testWindow {
		t.Fatalf("no-speech %v after release, want >= delay+window", elapsed)
	}
}

func TestPushToTalkClockStartsOnEntry(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	streaming(m, false)
	time.Sleep(testDelay + testWindow + 50*time.Millisecond)
	entered := time.Now()
	m.EnterPushToTalk()
	waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(entered); elapsed < testDelay+testWindow {
		t.Fatalf("no-speech %v after entry, want >= delay+window", elapsed)
	}
}

func TestRepeatedEntryDoesNotRestartClock(t *testing.T) {
	m := newNoSpeechMachine(&fakeHandler{}, nil)
	started := time.Now()
	streaming(m, true)
	for range 6 {
		time.Sleep(25 * time.Millisecond)
		m.SetHandsFree()
		m.EnterPushToTalk()
	}
	waitPhase(t, m, PhaseError, time.Second)
	if elapsed := time.Since(started); elapsed > testDelay+testWindow+150*time.Millisecond {
		t.Fatalf("clock restarted: no-speech after %v", elapsed)
	}
}

func TestLongPressBeforeReleaseNeverDetects(t *testing.T) {
	called := false
	m := newNoSpeechMachine(&fakeHandler{}, func(string) { called = true })
	streaming(m, false)
	m.longPress() // LONG_HOLD from awaiting_long_press_or_tap
	m.SetHandsFree()
	time.Sleep(testDelay + testWindow + 80*time.Millisecond)
	if st := m.State(); st.Phase != PhaseLongPressing || called {
		t.Fatalf("state = %s, OnNoSpeech called = %v", st.Phase, called)
	}
}

// Sampling.

func TestSoundInWindowMatchesByteTimeDomainThreshold(t *testing.T) {
	cases := []struct {
		x    float32
		want bool
	}{
		{0, false},
		{1.0 / 256, false}, // floor(128.5) = 128
		{1.0 / 128, true},  // 129
		{-1e-6, true},      // floor(127.99..) = 127
		{-1.0 / 256, true}, // 127.5 → 127
		{2, true},          // clamped 255
	}
	for _, c := range cases {
		if got := soundInWindow([]float32{c.x}); got != c.want {
			t.Errorf("soundInWindow(%v) = %v, want %v", c.x, got, c.want)
		}
	}
	if soundInWindow(nil) {
		t.Error("empty analyser window must read as silence")
	}
}

func TestPreviewSpeechInWindowRejectsNoiseAndOffset(t *testing.T) {
	if previewSpeechInWindow(make([]float32, 2048)) {
		t.Fatal("digital silence opened the preview gate")
	}
	noise := make([]float32, 2048)
	for i := range noise {
		if i%2 == 0 {
			noise[i] = .006
		} else {
			noise[i] = -.006
		}
	}
	if previewSpeechInWindow(noise) {
		t.Fatal("constant microphone offset opened the preview gate")
	}
	if !previewSpeechInWindow(previewSpeechTestChunk()) {
		t.Fatal("speech-like audio did not open the preview gate")
	}
}

func previewSpeechTestChunk() []float32 {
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

func TestLatestSamplesUsesAnalyserWindow(t *testing.T) {
	frames := [][]float32{{1, 2, 3}, {4, 5}, {6}}
	got := latestSamples(frames, 4)
	want := []float32{3, 4, 5, 6}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	if got := latestSamples(frames, 0); len(got) != 0 {
		t.Fatalf("zero window = %v", got)
	}
}
