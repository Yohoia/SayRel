// Package recording adapts Typeless 2.10.0's BHIm7wKJ.mjs state machine.
// The Go phases combine renderer substates; tap/hold timing, mode switches,
// no-speech detection and the nine-minute limit follow the verified source.
// Handler injects provider-specific processing, insertion and persistence.
package recording

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/grounding"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
)

// Phase mirrors the original RecorderPhase.
type Phase uint8

const (
	PhaseIdle Phase = iota
	PhaseLongPressing
	PhaseStarting
	PhaseRecording
	PhaseFinishing
	PhaseError
)

func (p Phase) String() string {
	switch p {
	case PhaseIdle:
		return "idle"
	case PhaseLongPressing:
		return "long_pressing"
	case PhaseStarting:
		return "starting"
	case PhaseRecording:
		return "recording"
	case PhaseFinishing:
		return "finishing"
	case PhaseError:
		return "error"
	default:
		return fmt.Sprintf("phase(%d)", p)
	}
}

// Mode mirrors the original Mode union. Only the first-version modes are
// listed; the rest are added as the providers land.
type Mode string

const (
	ModeVoiceTranscript Mode = "voice_transcript"
	ModeVoiceCommand    Mode = "voice_command"
	ModeAskAnything     Mode = "ask_anything"
	ModeTranslation     Mode = "translation"
	ModeDesktopCommand  Mode = "desktop_command"
)

// IssueKind mirrors RecordingIssue.kind for the phases that matter.
type IssueKind string

const (
	IssueMicrophone IssueKind = "microphone"
	IssueProvider   IssueKind = "provider-setup"
	IssueProcessing IssueKind = "processing"
	IssueRefinement IssueKind = "refinement"
	// IssueNoSpeech mirrors Typeless RECOVERABLE_NO_SPEECH_DETECTED.
	IssueNoSpeech          IssueKind = "no-speech"
	IssueTranslationTarget IssueKind = "translation-target"
)

// IssueService mirrors the provider-setup `service` discriminator.
type IssueService string

const (
	IssueServiceTranscription IssueService = "transcription"
	IssueServiceRefinement    IssueService = "refinement"
)

// Issue is the subset of RecordingIssue the machine reports.
type Issue struct {
	Kind     IssueKind
	Service  IssueService
	Message  string
	CanRetry bool
}

// Context mirrors RecorderContext. recorderTimeoutState is derived on demand
// from the session start time rather than stored.
type Context struct {
	SessionID            string
	IsStartingMicrophone bool
	HandsFree            bool
	Mode                 Mode
	Error                string
	Issue                *Issue
	RecorderTimeoutState *TimeoutState
}

// TimeoutState mirrors the original recorderTimeoutState: remaining time in
// seconds and the delay until the on-screen countdown should appear.
type TimeoutState struct {
	RemainingTime      int
	TimeUntilCountdown int
}

// State mirrors RecordingMachineState.
type State struct {
	Phase   Phase
	Context Context
}

// EventType mirrors the subset of MachineEvent the first version uses. The
// SHORTCUT_* gesture events are intentionally deferred to the floating bar.
type EventType uint8

const (
	EventPress EventType = iota
	EventRelease
	EventStart
	EventStarted
	EventFinish
	EventCancel
	EventLongPress
	EventRetry
	EventTimeout
	EventError
)

// Event carries an event plus its optional payload.
type Event struct {
	Type  EventType
	Mode  Mode
	Error string
}

// LiveOutcome is the final result of a live transcription session.
type LiveOutcome struct {
	Transcript       string
	DetectedLanguage string
	Provider         string
	Err              error
}

// LiveSession is the realtime ASR transport, consumed by the controller.
// The machine only stores it; the original forwards PCM into it in pushPcm.
type LiveSession interface {
	PushPCM(chunk []float32)
	Finish()
	Abort()
	// Partials delivers live partial transcripts as they arrive. It returns
	// nil when the transport does not stream partials.
	Partials() <-chan string
	// Result delivers the final live transcription exactly once.
	Result() <-chan LiveOutcome
}

// Session mirrors the original Session fields used by the machine core.
type Session struct {
	ID                string
	StartedAt         time.Time
	Mode              Mode
	Frames            [][]float32
	Config            any
	Stopped           bool
	StoppedAt         time.Time
	AsrRequestID      string
	Dictionary        []string
	Live              LiveSession
	HistoryRetry      bool
	HistoryRefinement bool
	RefinementRetry   bool
	Practice          *OwnedPracticeTarget
	CapturedContext   any

	// noSpeechArmed records that Typeless's one-shot recording_active
	// after-1000ms detection has been scheduled for this session.
	noSpeechArmed bool
	// samples counts every PCM sample pushed, so detection can see only the
	// audio that arrives after its analyser is connected.
	samples int
	// previewHasSound is session-local and only gates the optional live
	// caption. It becomes true only after a meaningful amount of audio energy
	// is observed, so provider speculation during microphone startup or on
	// device noise is not shown as a caption.
	previewHasSound      bool
	previewSpeechSamples int
	previewWarmupUntil   time.Time

	stopCh   chan struct{}
	stopOnce sync.Once
	ctx      context.Context
	cancel   context.CancelFunc
	finishCh chan Completion
}

// InputKind mirrors ProcessingInput.kind.
type InputKind string

const (
	InputAudio      InputKind = "audio"
	InputTranscript InputKind = "transcript"
)

// Input is what the processor receives once capture has stopped.
type Input struct {
	Kind             InputKind
	PCM              []float32
	Mode             Mode
	DurationMs       int64
	Context          any
	Config           any
	SampleRate       int
	Transcript       string
	DetectedLanguage string
	Asr              any // saved ASR metadata, interpreted by the processing handler
}

// Result is the subset of VoiceFlowResult the machine hands back.
type Result struct {
	ID               string
	Transcript       string
	SelectedText     string
	Refined          string
	Delivery         string
	Mode             Mode
	DurationMs       int64
	Practice         *OwnedPracticeTarget
	RefinementKind   string
	ExternalAction   *webaction.Action
	WebMetadata      *grounding.Metadata
	DetectedLanguage string
	Asr              any
	Insertion        *insertion.Outcome
}

// Completion is the outcome of Finish.
type Completion struct {
	Result *Result
	Err    error
}

// Handler injects the side effects the machine defers to the controller.
type Handler interface {
	// NewID returns a fresh session/asr request id (the original uses UUIDs).
	NewID() string
	// SnapshotConfig returns a deep copy of the current settings.
	SnapshotConfig() any
	// DefaultMode returns the configured dictation mode.
	DefaultMode() Mode
	// StartIssue reports a setup issue for mode, or nil to allow starting.
	StartIssue(mode Mode) *Issue
	// BeginLive starts a live ASR session for the session, or returns nil
	// when the configured transcription provider does not support it. The
	// machine attaches the session and replays already-buffered frames.
	BeginLive(session *Session) LiveSession
	// Process runs transcribe → refine → insert for the finished input and
	// must honor ctx cancellation.
	Process(ctx context.Context, session *Session, input Input) (*Result, error)
}

// Options tunes the machine; zero values fall back to the original defaults.
type Options struct {
	Handler     Handler
	Countdown   time.Duration // Typeless ze.MAX_DURATION_MS: 9 minutes
	StopTimeout time.Duration // mic drain wait; original 15s
	// OnTimeout stops/drains the native microphone and consumes completion.
	// Without an adapter the machine finishes on its own.
	OnTimeout func()
	// No-speech detection (Typeless BHIm7wKJ.mjs recording_active
	// after 0x3e8 → startVolumeDetection duration 5, cr.checkInterval 0x64).
	NoSpeechDelay    time.Duration // 1s after entering recording
	NoSpeechWindow   time.Duration // 5s detection duration
	NoSpeechInterval time.Duration // 100ms check interval
	// OnNoSpeech runs after the machine has entered the no-speech error so
	// the adapter can stop the native microphone of that session.
	OnNoSpeech func(sessionID string)
	// OnNoSpeechRecorded runs after the handler has stored the stopped
	// recording (Typeless status "error" + saved audio).
	OnNoSpeechRecorded func(sessionID string)
}

// Machine owns the single active recording session.
type Machine struct {
	mu              sync.Mutex
	handler         Handler
	opts            Options
	state           State
	session         *Session
	disabled        bool
	practiceOwner   int
	practiceTarget  *PracticeTarget
	retryInput      *Input
	refinementRetry *retainedRefinement
	countdown       *time.Ticker
	countdownDone   chan struct{}
	noSpeechDone    chan struct{}

	partialMu        sync.Mutex
	partialSeq       int
	partialListeners []partialListener

	stateMu        sync.Mutex
	stateSeq       int
	stateListeners []stateListener
}

type retainedRefinement struct {
	id    string
	input Input
}

// partialListener is one registered partial-transcript subscriber.
type partialListener struct {
	id int
	fn func(sessionID, text string)
}

// stateListener is one registered state subscriber.
type stateListener struct {
	id int
	fn func(State)
}

// New returns a Machine in the idle phase.
func New(handler Handler, opts Options) *Machine {
	if opts.Countdown == 0 {
		opts.Countdown = 9 * time.Minute
	}
	if opts.StopTimeout == 0 {
		opts.StopTimeout = 15 * time.Second
	}
	if opts.NoSpeechDelay == 0 {
		opts.NoSpeechDelay = time.Second
	}
	if opts.NoSpeechWindow == 0 {
		opts.NoSpeechWindow = 5 * time.Second
	}
	if opts.NoSpeechInterval == 0 {
		opts.NoSpeechInterval = 100 * time.Millisecond
	}
	m := &Machine{handler: handler, opts: opts}
	m.state = State{Phase: PhaseIdle, Context: Context{Mode: ModeVoiceTranscript}}
	return m
}

// State returns the current phase and context.
func (m *Machine) State() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state
}

// UpdateSessionConfig updates only an actively recording session. The
// translation target popover can change its target before audio is submitted.
func (m *Machine) UpdateSessionConfig(update func(any) any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session != nil && (m.state.Phase == PhaseStarting || m.state.Phase == PhaseRecording) {
		m.session.Config = update(m.session.Config)
	}
}

// SwitchMode ports recordingMachine.switchMode for a physical shortcut
// chord upgrade (for example Fn -> Fn+Shift). Keep the same audio session.
func (m *Machine) SwitchMode(mode Mode) {
	defer m.emitState()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.disabled || m.session == nil || (m.state.Phase != PhaseStarting && m.state.Phase != PhaseRecording) {
		return
	}
	if m.session.Practice != nil && mode != m.session.Practice.Target.Mode {
		return
	}
	var issue *Issue
	if h, ok := m.handler.(interface{ StartIssueWithConfig(Mode, any) *Issue }); ok {
		issue = h.StartIssueWithConfig(mode, m.session.Config)
	} else {
		issue = m.handler.StartIssue(mode)
	}
	if issue != nil {
		m.releaseSessionLocked()
		m.retryInput = nil
		m.state = State{Phase: PhaseError, Context: Context{Mode: mode, Issue: issue, Error: issue.Message}}
		return
	}
	m.session.Mode = mode
	m.state.Context.Mode = mode
	// A chord upgrade reaches Typeless's START_AUDIO with the new mode, so
	// Ask anything still gets its selected-text fallback.
	if m.session.Practice == nil {
		if h, ok := m.handler.(interface {
			PrepareSessionMode(context.Context, any, Mode)
		}); ok {
			h.PrepareSessionMode(m.session.ctx, m.session.CapturedContext, mode)
		}
	}
}

// SetHandsFree mirrors the toggle shortcut's release action. It does not
// stop the microphone; the next shortcut press finishes the session.
func (m *Machine) SetHandsFree() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session != nil && (m.state.Phase == PhaseStarting || m.state.Phase == PhaseRecording) {
		m.state.Context.HandsFree = true
		m.enterRecordingActiveLocked()
	}
}

// EnterPushToTalk marks a held (hold-style) shortcut session as recording.
// Typeless 2.10.0 has no reachable hold-to-talk path; this maps SayRel's hold
// style onto recording_active's initial pushToTalk substate.
func (m *Machine) EnterPushToTalk() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session != nil && (m.state.Phase == PhaseStarting || m.state.Phase == PhaseRecording) {
		m.enterRecordingActiveLocked()
	}
}

// IsDisabled reports whether recording is disabled.
func (m *Machine) IsDisabled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.disabled
}

// SetDisabled mirrors the original: disabling cancels any active session.
func (m *Machine) SetDisabled(v bool) {
	m.mu.Lock()
	m.disabled = v
	if v {
		m.stopLearningTracking()
		m.releaseSessionLocked()
		m.retryInput, m.refinementRetry = nil, nil
		m.state = idleState(m.state.Context.Mode)
	}
	m.mu.Unlock()
}

// Dispatch routes a MachineEvent like the original dispatch.
func (m *Machine) Dispatch(e Event) <-chan Completion {
	switch e.Type {
	case EventPress:
		m.start(e.Mode, false)
		return nil
	case EventStart:
		m.start(e.Mode, true)
		return nil
	case EventRelease:
		if m.State().Phase == PhaseLongPressing {
			m.Cancel()
			return nil
		}
		if p := m.State().Phase; p == PhaseStarting || p == PhaseRecording {
			return m.Finish()
		}
		return nil
	case EventStarted:
		m.MarkStreaming()
		return nil
	case EventFinish, EventTimeout:
		return m.Finish()
	case EventCancel:
		m.Cancel()
		return nil
	case EventLongPress:
		m.longPress()
		return nil
	case EventRetry:
		return m.retry()
	case EventError:
		m.mu.Lock()
		if m.session != nil {
			m.failLocked(m.session, errors.New(e.Error))
		}
		m.mu.Unlock()
		return nil
	default:
		return nil
	}
}

// Start begins a session. It mirrors the original start: a no-op when
// disabled, when a session is active, or during a long press.
func (m *Machine) Start(mode Mode, handsFree bool) string {
	id := m.start(mode, handsFree)
	m.emitState()
	return id
}

func (m *Machine) start(mode Mode, handsFree bool) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.disabled || m.session != nil || m.state.Phase == PhaseLongPressing {
		return ""
	}
	requested := mode
	if requested == "" {
		requested = m.handler.DefaultMode()
	}
	if m.practiceOwner != 0 && (m.practiceTarget == nil || requested != m.practiceTarget.Mode) {
		return ""
	}
	issue := m.handler.StartIssue(requested)
	if m.practiceTarget != nil {
		if h, ok := m.handler.(interface{ StartPracticeIssue(Mode, any) *Issue }); ok {
			issue = h.StartPracticeIssue(requested, m.handler.SnapshotConfig())
		}
	}
	if issue != nil {
		m.releaseSessionLocked()
		m.retryInput = nil
		m.state = State{Phase: PhaseError, Context: Context{
			Mode: requested, Error: issue.Message, Issue: issue,
		}}
		return ""
	}
	if h, ok := m.handler.(interface{ FinishLearningTracking() }); ok && m.practiceTarget == nil {
		h.FinishLearningTracking()
	} else {
		m.stopLearningTracking()
	}
	session, err := m.newSession(requested)
	if err != nil {
		m.setInitializationError(requested, err, false)
		return ""
	}
	m.refinementRetry = nil
	if session.Practice == nil {
		if h, ok := m.handler.(interface {
			BeginSessionContextForMode(context.Context, any, Mode) any
		}); ok {
			session.CapturedContext = h.BeginSessionContextForMode(session.ctx, session.Config, requested)
		} else if h, ok := m.handler.(interface {
			BeginSessionContext(context.Context, any) any
		}); ok {
			session.CapturedContext = h.BeginSessionContext(session.ctx, session.Config)
		}
	}
	m.session = session
	m.retryInput = nil
	m.state = State{Phase: PhaseStarting, Context: Context{
		SessionID:            session.ID,
		Mode:                 requested,
		HandsFree:            handsFree,
		IsStartingMicrophone: true,
	}}
	m.stopCountdownLocked()
	m.countdownDone = make(chan struct{})
	m.countdown = time.NewTicker(time.Second)
	go m.runCountdown(session, m.countdown, m.countdownDone)
	if handsFree {
		// A hands-free start has no key to release; it enters
		// recording_active when initialization completes, which is now.
		m.enterRecordingActiveLocked()
	}
	return session.ID
}

// runCountdown mirrors the original start() interval: every second it
// publishes recorderTimeoutState, and finishes the session when the
// remaining time reaches zero.
func (m *Machine) runCountdown(session *Session, t *time.Ticker, done <-chan struct{}) {
	// Capture the session's ticker while start holds mu. Reading the shared
	// field here could race with cancel or bind this worker to a newer timer.
	defer t.Stop()
	total := int(m.opts.Countdown / time.Second)
	for {
		select {
		case <-done:
			return
		case <-t.C:
			if !m.active(session) {
				return
			}
			m.mu.Lock()
			if m.session != session {
				m.mu.Unlock()
				return
			}
			startedAt := session.StartedAt
			m.mu.Unlock()

			remaining := total - int(time.Since(startedAt)/time.Second)
			if remaining < 0 {
				remaining = 0
			}
			until := remaining - 60
			if until < 0 {
				until = 0
			}

			m.mu.Lock()
			if m.session != session {
				m.mu.Unlock()
				return
			}
			m.state.Context.RecorderTimeoutState = &TimeoutState{
				RemainingTime:      remaining,
				TimeUntilCountdown: until,
			}
			m.mu.Unlock()
			m.emitState()

			if remaining == 0 {
				if m.opts.OnTimeout != nil {
					m.opts.OnTimeout()
				} else {
					m.Finish()
				}
				return
			}
		}
	}
}

// MarkStreaming mirrors markStreaming: the microphone started, so the phase
// advances from starting to recording and the session clock restarts.
func (m *Machine) MarkStreaming() {
	defer m.emitState()
	m.mu.Lock()
	s := m.session
	if s == nil || m.state.Phase != PhaseStarting {
		m.mu.Unlock()
		return
	}
	s.StartedAt = time.Now()
	// BeginLive may take time to establish its connection. Start with a
	// conservative window here so partials produced during that transition do
	// not open the caption gate. The controller re-arms it immediately before
	// playing the record-start feedback sound.
	s.previewWarmupUntil = time.Now().Add(previewWarmupDuration)
	handler := m.handler
	m.mu.Unlock()

	live := handler.BeginLive(s)

	m.mu.Lock()
	if m.session == s && m.state.Phase == PhaseStarting {
		if live != nil {
			s.Live = live
			for _, chunk := range s.Frames {
				live.PushPCM(chunk)
			}
			go m.forwardPartials(s.ID, live.Partials())
		}
		m.state.Phase = PhaseRecording
		m.state.Context.IsStartingMicrophone = false
	}
	m.mu.Unlock()
}

// ArmPreviewWarmup starts the live-caption warmup immediately before the
// record-start feedback is played. It is separate from microphone capture so
// a slow realtime connection cannot consume the entire feedback-protection
// window before the sound starts.
func (m *Machine) ArmPreviewWarmup() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session == nil || m.session.Stopped {
		return
	}
	m.session.previewWarmupUntil = time.Now().Add(previewWarmupDuration)
	m.session.previewHasSound = false
	m.session.previewSpeechSamples = 0
}

// OnPartial mirrors broadcast('recording-machine:partial'): each live partial
// transcript is forwarded with the owning session id. The returned function
// unsubscribes the listener.
func (m *Machine) OnPartial(fn func(sessionID, text string)) (unsubscribe func()) {
	m.partialMu.Lock()
	m.partialSeq++
	id := m.partialSeq
	m.partialListeners = append(m.partialListeners, partialListener{id: id, fn: fn})
	m.partialMu.Unlock()
	return func() {
		m.partialMu.Lock()
		defer m.partialMu.Unlock()
		for i, l := range m.partialListeners {
			if l.id == id {
				m.partialListeners = append(m.partialListeners[:i], m.partialListeners[i+1:]...)
				return
			}
		}
	}
}

// OnState subscribes to lifecycle and countdown snapshots. Notifications run
// after releasing the session lock so native views can read/update the scope.
func (m *Machine) OnState(fn func(State)) (unsubscribe func()) {
	m.stateMu.Lock()
	m.stateSeq++
	id := m.stateSeq
	m.stateListeners = append(m.stateListeners, stateListener{id: id, fn: fn})
	m.stateMu.Unlock()
	return func() {
		m.stateMu.Lock()
		defer m.stateMu.Unlock()
		for i, l := range m.stateListeners {
			if l.id == id {
				m.stateListeners = append(m.stateListeners[:i], m.stateListeners[i+1:]...)
				return
			}
		}
	}
}

func (m *Machine) emitState() {
	st := m.State()
	m.stateMu.Lock()
	listeners := append([]stateListener(nil), m.stateListeners...)
	m.stateMu.Unlock()
	for _, l := range listeners {
		l.fn(st)
	}
}

func (m *Machine) emitPartial(sessionID, text string) {
	// SayRel beginAsr drops partials after the owning session is replaced,
	// cancelled or stopped. A closed provider channel may still have buffered
	// values, so Abort/close alone does not provide this guarantee.
	// The optional preview also waits for sound from this session: provider
	// hypotheses received before audio or on digital silence are not captions.
	m.mu.Lock()
	active := m.session != nil && m.session.ID == sessionID && !m.session.Stopped && m.session.ctx.Err() == nil && previewReady(m.session) && m.session.previewHasSound
	m.mu.Unlock()
	if !active {
		return
	}
	m.partialMu.Lock()
	listeners := append([]partialListener(nil), m.partialListeners...)
	m.partialMu.Unlock()
	for _, l := range listeners {
		l.fn(sessionID, text)
	}
}

func (m *Machine) forwardPartials(sessionID string, partials <-chan string) {
	if partials == nil {
		return
	}
	for text := range partials {
		m.emitPartial(sessionID, text)
	}
}

// PushPCM appends audio frames during starting/recording/finishing and
// forwards them to the live session. Stale or stopped sessions are ignored,
// exactly like the original pushPcm.
func (m *Machine) PushPCM(chunk []float32, sessionID string) {
	m.mu.Lock()
	s := m.session
	if s == nil || sessionID != s.ID || s.Stopped {
		m.mu.Unlock()
		return
	}
	phase := m.state.Phase
	if phase != PhaseStarting && phase != PhaseRecording && phase != PhaseFinishing {
		m.mu.Unlock()
		return
	}
	s.Frames = append(s.Frames, chunk)
	s.samples += len(chunk)
	if !s.previewHasSound && previewReady(s) {
		if previewSpeechInWindow(chunk) {
			s.previewSpeechSamples += len(chunk)
		} else {
			// Do not carry isolated noise across chunks. A real utterance must
			// contribute enough energy within one or more adjacent audio blocks.
			s.previewSpeechSamples = 0
		}
		if s.previewSpeechSamples >= previewSpeechSamplesRequired {
			s.previewHasSound = true
		}
	}
	live := s.Live
	m.mu.Unlock()
	if live != nil {
		live.PushPCM(chunk)
	}
}

// previewWarmupDuration covers the record-start feedback sound. The audio
// engine is opened before that sound is played, so its tail can be present in
// the first PCM block and provoke a provider's speculative partial. Capture is
// retained for final transcription, but it cannot open or publish the live
// caption during this warmup window.
const previewWarmupDuration = 500 * time.Millisecond

func previewReady(s *Session) bool {
	return s == nil || s.previewWarmupUntil.IsZero() || !time.Now().Before(s.previewWarmupUntil)
}

// MarkStopped mirrors markStopped: the renderer acknowledges the microphone
// drained, which resolves the finish waiter.
func (m *Machine) MarkStopped(sessionID string) {
	m.mu.Lock()
	s := m.session
	if s == nil || sessionID != s.ID {
		m.mu.Unlock()
		return
	}
	s.Stopped = true
	s.StoppedAt = time.Now()
	live := s.Live
	m.mu.Unlock()
	if live != nil {
		live.Finish()
	}
	s.stopOnce.Do(func() { close(s.stopCh) })
}

// longPress mirrors setLongPressing: an active starting/recording session is
// cancelled and the machine enters long_pressing, whose release returns to
// idle.
func (m *Machine) longPress() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session == nil || (m.state.Phase != PhaseStarting && m.state.Phase != PhaseRecording) {
		return
	}
	mode := m.state.Context.Mode
	m.releaseSessionLocked()
	m.state = State{Phase: PhaseLongPressing, Context: Context{Mode: mode}}
}

// retry mirrors the original retry(): reuse the audio retained from a failed
// processing run. Without retained input it falls back to a fresh hands-free
// start, exactly like the original's dispatch(START).
func (m *Machine) retry() <-chan Completion {
	m.mu.Lock()
	if retained := m.refinementRetry; retained != nil {
		if m.session != nil || m.disabled || m.practiceOwner != 0 {
			m.mu.Unlock()
			return nil
		}
		s, err := m.newSession(retained.input.Mode)
		if err != nil {
			m.setInitializationError(retained.input.Mode, err, true)
			m.mu.Unlock()
			ch := make(chan Completion, 1)
			ch <- Completion{Err: err}
			return ch
		}
		s.ID, s.RefinementRetry = retained.id, true
		m.session = s
		m.state = State{Phase: PhaseFinishing, Context: Context{SessionID: s.ID, Mode: s.Mode}}
		ch := make(chan Completion, 1)
		s.finishCh = ch
		m.mu.Unlock()
		go m.runPreparedRetry(s, retained.input, ch)
		return ch
	}
	retained := m.retryInput
	if retained == nil {
		m.mu.Unlock()
		m.start("", true)
		return nil
	}
	if m.session != nil || m.disabled || m.practiceOwner != 0 {
		m.mu.Unlock()
		return nil
	}

	session, err := m.newSession(retained.Mode)
	if err != nil {
		m.setInitializationError(retained.Mode, err, true)
		m.mu.Unlock()
		ch := make(chan Completion, 1)
		ch <- Completion{Err: err}
		return ch
	}
	m.session = session
	m.retryInput = nil
	m.state = State{Phase: PhaseFinishing, Context: Context{SessionID: session.ID, Mode: session.Mode}}
	ch := make(chan Completion, 1)
	session.finishCh = ch
	m.mu.Unlock()

	go m.runPreparedRetry(session, *retained, ch)
	return ch
}

// runPreparedRetry applies the current privacy policy before reusing input.
func (m *Machine) runPreparedRetry(s *Session, input Input, ch chan Completion) {
	if h, ok := m.handler.(interface {
		PrepareRetry(context.Context, Input, any, bool) (Input, error)
	}); ok {
		var err error
		input, err = h.PrepareRetry(s.ctx, input, s.Config, s.RefinementRetry)
		if err != nil {
			m.fail(s, err)
			ch <- Completion{Err: err}
			return
		}
	}
	m.mu.Lock()
	if m.session != s || s.ctx.Err() != nil {
		m.mu.Unlock()
		ch <- Completion{Err: context.Canceled}
		return
	}
	s.Config = input.Config
	m.mu.Unlock()
	m.runRetry(s, input, ch)
}

// runRetry processes an already-captured input without waiting for the
// microphone to drain.
func (m *Machine) runRetry(s *Session, input Input, ch chan Completion) {
	// Keep an ordinary failed audio retry available for another attempt.
	// Refinement-only retries retain their separate transcript snapshot.
	m.mu.Lock()
	if m.session == s && !s.RefinementRetry && !s.HistoryRetry {
		copy := input
		m.retryInput = &copy
	}
	m.mu.Unlock()
	result, err := m.handler.Process(s.ctx, s, input)
	if !m.active(s) {
		ch <- Completion{Err: errors.New("recording: cancelled")}
		return
	}
	if err != nil {
		m.fail(s, err)
		ch <- Completion{Err: err}
		return
	}
	m.complete(s, result, input)
	ch <- Completion{Result: result}
}

// RetryHistory mirrors retryHistory: reserve the recording machine before
// loading saved input, use current settings, and never start a microphone.
func (m *Machine) RetryHistory(id string, refine bool) (<-chan Completion, error) {
	h, ok := m.handler.(interface {
		PrepareHistoryRetry(context.Context, string, bool, any) (Input, error)
	})
	if !ok {
		return nil, errors.New("History retry is unavailable")
	}
	m.mu.Lock()
	if m.session != nil || m.disabled {
		m.mu.Unlock()
		return nil, errors.New("Wait for the current recording to finish processing")
	}
	if m.practiceOwner != 0 {
		m.mu.Unlock()
		return nil, errors.New("Exit the practice before retrying history")
	}
	s, err := m.newSession(ModeVoiceTranscript)
	if err != nil {
		m.mu.Unlock()
		return nil, err
	}
	m.refinementRetry = nil
	s.ID, s.HistoryRetry, s.HistoryRefinement = id, true, refine
	m.session, m.retryInput = s, nil
	m.state = State{Phase: PhaseFinishing, Context: Context{SessionID: id, Mode: s.Mode}}
	ch := make(chan Completion, 1)
	s.finishCh = ch
	m.mu.Unlock()
	go func() {
		input, err := h.PrepareHistoryRetry(s.ctx, id, refine, s.Config)
		if err != nil {
			m.fail(s, err)
			ch <- Completion{Err: err}
			return
		}
		m.mu.Lock()
		if m.session != s || s.ctx.Err() != nil {
			m.mu.Unlock()
			ch <- Completion{Err: context.Canceled}
			return
		}
		s.Mode = input.Mode
		m.state.Context.Mode = input.Mode
		m.mu.Unlock()
		m.runRetry(s, input, ch)
	}()
	return ch, nil
}

// Finish transitions to finishing and runs the pipeline. It returns a
// channel that receives the completion, or nil when no session is active.
func (m *Machine) Finish() <-chan Completion {
	defer m.emitState()
	m.mu.Lock()
	s := m.session
	if s == nil {
		m.mu.Unlock()
		return nil
	}
	if s.finishCh != nil {
		ch := s.finishCh
		m.mu.Unlock()
		return ch
	}
	m.stopCountdownLocked()
	m.stopNoSpeechLocked() // Typeless stopping entry: cancelVolumeDetection
	m.state.Phase = PhaseFinishing
	m.state.Context.IsStartingMicrophone = false
	s.finishCh = make(chan Completion, 1)
	ch := s.finishCh
	m.mu.Unlock()

	go m.runFinish(s, ch)
	return ch
}

func (m *Machine) runFinish(s *Session, ch chan Completion) {
	select {
	case <-s.stopCh:
	case <-time.After(m.opts.StopTimeout):
		m.fail(s, errors.New("The microphone timed out while stopping. Check permissions and try again."))
		ch <- Completion{Err: errors.New("The microphone timed out while stopping. Check permissions and try again.")}
		return
	}

	if !m.active(s) {
		ch <- Completion{Err: errors.New("recording: cancelled")}
		return
	}

	m.mu.Lock()
	ctx := s.ctx
	pcm := mergeFrames(s.Frames)
	s.Frames = nil
	mode := s.Mode
	durationMs := int64(0)
	if !s.StoppedAt.IsZero() {
		durationMs = s.StoppedAt.Sub(s.StartedAt).Milliseconds()
	} else {
		durationMs = time.Since(s.StartedAt).Milliseconds()
	}
	config := s.Config
	m.mu.Unlock()

	input := Input{Kind: InputAudio, PCM: pcm, Mode: mode, DurationMs: durationMs, Config: config, Context: s.CapturedContext}
	if len(pcm) == 0 {
		m.Cancel()
		ch <- Completion{Err: errors.New("recording: no audio captured")}
		return
	}

	m.mu.Lock()
	if m.session == s {
		m.retryInput = &input
	}
	m.mu.Unlock()

	result, err := m.handler.Process(ctx, s, input)
	if !m.active(s) {
		ch <- Completion{Err: errors.New("recording: cancelled")}
		return
	}
	if err != nil {
		m.fail(s, err)
		ch <- Completion{Err: err}
		return
	}

	m.complete(s, result, input)
	ch <- Completion{Result: result}
}

// complete mirrors the idle-returning tail of the original complete().
func (m *Machine) complete(s *Session, result *Result, input Input) {
	defer m.emitState()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session != s {
		return
	}
	m.refinementRetry = nil
	if result != nil && result.RefinementKind == "fallback" && s.Practice == nil && !s.HistoryRetry {
		m.refinementRetry = &retainedRefinement{id: s.ID, input: Input{
			Kind: InputTranscript, Mode: input.Mode, DurationMs: result.DurationMs,
			Context: input.Context, Config: s.Config, Transcript: result.Transcript,
			DetectedLanguage: result.DetectedLanguage, Asr: result.Asr,
		}}
	}
	m.releaseSessionLocked()
	m.retryInput = nil
	m.state = idleState(s.Mode)
	if m.refinementRetry != nil {
		m.state.Context.Issue = &Issue{Kind: IssueRefinement, CanRetry: true, Message: "Text refinement failed. Your original transcript is available. Retry refinement to open the revised text in a card."}
	}
}

// Cancel aborts the active session and returns to idle.
func (m *Machine) Cancel() {
	defer m.emitState()
	m.mu.Lock()
	defer m.mu.Unlock()
	mode := m.state.Context.Mode
	m.stopLearningTracking()
	m.releaseSessionLocked()
	m.retryInput = nil
	m.refinementRetry = nil
	m.state = idleState(mode)
}

func (m *Machine) stopLearningTracking() {
	if h, ok := m.handler.(interface{ StopLearningTracking() }); ok {
		h.StopLearningTracking()
	}
}

// fail mirrors the original fail(): release the session and enter error with
// an issue whose kind depends on the phase where the failure happened.
func (m *Machine) fail(s *Session, err error) {
	defer m.emitState()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session != s {
		return
	}
	kind := IssueProcessing
	if m.state.Phase == PhaseStarting || m.state.Phase == PhaseRecording {
		kind = IssueMicrophone
	}
	mode := m.state.Context.Mode
	canRetry := kind == IssueProcessing && (m.retryInput != nil || m.refinementRetry != nil)
	m.releaseSessionLocked()
	m.state = State{Phase: PhaseError, Context: Context{
		Mode:  mode,
		Error: err.Error(),
		Issue: &Issue{Kind: kind, Message: err.Error(), CanRetry: canRetry},
	}}
}

// failLocked is fail assuming the caller holds m.mu.
func (m *Machine) failLocked(s *Session, err error) {
	if m.session != s {
		return
	}
	kind := IssueProcessing
	if m.state.Phase == PhaseStarting || m.state.Phase == PhaseRecording {
		kind = IssueMicrophone
	}
	mode := m.state.Context.Mode
	canRetry := kind == IssueProcessing && (m.retryInput != nil || m.refinementRetry != nil)
	m.releaseSessionLocked()
	m.state = State{Phase: PhaseError, Context: Context{
		Mode:  mode,
		Error: err.Error(),
		Issue: &Issue{Kind: kind, Message: err.Error(), CanRetry: canRetry},
	}}
}

func (m *Machine) newSession(mode Mode) (*Session, error) {
	var dictionary []string
	if h, ok := m.handler.(interface{ SnapshotDictionary() ([]string, error) }); ok {
		words, err := h.SnapshotDictionary()
		if err != nil {
			return nil, err
		}
		dictionary = append([]string(nil), words...)
	}
	ctx, cancel := context.WithCancel(context.Background())
	var practice *OwnedPracticeTarget
	config := m.handler.SnapshotConfig()
	if m.practiceTarget != nil {
		practice = &OwnedPracticeTarget{OwnerID: m.practiceOwner, Target: *m.practiceTarget}
		if h, ok := m.handler.(interface{ PracticeConfig(any) any }); ok {
			config = h.PracticeConfig(config)
		}
	}
	return &Session{
		Dictionary:   dictionary,
		Practice:     practice,
		ID:           m.handler.NewID(),
		AsrRequestID: m.handler.NewID(),
		StartedAt:    time.Now(),
		Mode:         mode,
		Frames:       [][]float32{},
		Config:       config,
		stopCh:       make(chan struct{}),
		ctx:          ctx,
		cancel:       cancel,
	}, nil
}

// Called while mu is held, before any microphone/live provider is started.
func (m *Machine) setInitializationError(mode Mode, err error, canRetry bool) {
	m.state = State{Phase: PhaseError, Context: Context{Mode: mode, Error: err.Error(), Issue: &Issue{Kind: IssueProcessing, Message: err.Error(), CanRetry: canRetry}}}
}

func (m *Machine) active(s *Session) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.session == s && s.ctx.Err() == nil
}

func (m *Machine) releaseSessionLocked() *Session {
	s := m.session
	m.session = nil
	m.stopCountdownLocked()
	m.stopNoSpeechLocked()
	if s != nil {
		s.cancel()
		if s.Live != nil {
			s.Live.Abort()
		}
		s.stopOnce.Do(func() { close(s.stopCh) })
		s.Frames = nil
	}
	return s
}

func (m *Machine) stopCountdownLocked() {
	if m.countdown != nil {
		m.countdown.Stop()
		m.countdown = nil
	}
	if m.countdownDone != nil {
		close(m.countdownDone)
		m.countdownDone = nil
	}
}

func idleState(mode Mode) State {
	return State{Phase: PhaseIdle, Context: Context{Mode: mode}}
}

// mergeFrames mirrors the original mergeFrames: one contiguous Float32Array.
func mergeFrames(frames [][]float32) []float32 {
	n := 0
	for _, f := range frames {
		n += len(f)
	}
	out := make([]float32, 0, n)
	for _, f := range frames {
		out = append(out, f...)
	}
	return out
}
