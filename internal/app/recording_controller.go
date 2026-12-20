package app

import (
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/native"
	"github.com/yohoia/mygo-sayrel/ui/floating"
)

func int16ToFloat32(samples []int16) []float32 {
	out := make([]float32, len(samples))
	for i, v := range samples {
		out[i] = float32(v) / 32768
	}
	return out
}

// recordingIssueToFloating maps the machine's recording.Issue onto the
// floating bar's alert model.
func recordingIssueToFloating(in *recording.Issue) *floating.Issue {
	if in == nil {
		// Qs() falls back to its own description when there is no error text.
		return &floating.Issue{Kind: floating.IssueProcessing}
	}
	out := &floating.Issue{
		Kind:     floating.IssueKind(in.Kind),
		Service:  floating.IssueService(in.Service),
		Message:  in.Message,
		CanRetry: in.CanRetry,
	}
	if out.Kind == floating.IssueMicrophone {
		// ho() runs permission:diagnose-microphone before choosing its copy.
		d := diagnoseMicrophone()
		out.MicrophoneUnavailable = d == native.MicrophoneGrantedButDeviceUnavailable || d == native.MicrophonePermissionRestricted
	}
	return out
}

// diagnoseMicrophone is replaceable in tests.
var diagnoseMicrophone = native.AudioDiagnosePermission

// recordingController drives one active session from the Fn hotkey (press to
// talk) and the floating capsule (click to start hands-free, plus its
// cancel/finish actions). It owns the native microphone and the machine's
// stop acknowledgement, exactly like the original renderer session controller.
type recordingController struct {
	machine             *recording.Machine
	floatUI             *floatingUI
	micDevice           func() string
	feedback            *recordingFeedback
	feedbackConfig      func() settings.Settings
	onResult            func(*recording.Result, uint64)
	configureFloating   func(recording.Mode)
	beforeCapture       func()
	onMicrophoneStarted func(string)
	generation          atomic.Uint64

	sessionMu sync.Mutex
	sessionID string

	longPress shortcutHold
}

// start begins a session. handsFree mirrors the original START event
// (start(undefined, { handsFree: true })); false mirrors PRESS.
func (rc *recordingController) start(handsFree bool) {
	rc.startMode("", handsFree)
}

func (rc *recordingController) startMode(mode recording.Mode, handsFree bool) {
	pressedAt := time.Now()
	// sessionController.sync opens audio only for a newly starting session.
	// A rejected start must not reuse a saved/finishing session's ID.
	id := rc.machine.Start(mode, handsFree)
	if id == "" {
		if state := rc.machine.State(); state.Phase == recording.PhaseError {
			rc.floatUI.showIssue(recordingIssueToFloating(state.Context.Issue))
		}
		return
	}
	state := rc.machine.State()
	if state.Phase != recording.PhaseStarting || state.Context.SessionID != id {
		return
	}
	rc.generation.Add(1)
	if rc.beforeCapture != nil {
		rc.beforeCapture()
	}
	rc.sessionMu.Lock()
	rc.sessionID = id
	rc.sessionMu.Unlock()

	rc.floatUI.showStarting()
	if rc.configureFloating != nil {
		rc.configureFloating(rc.machine.State().Context.Mode)
	}
	device := ""
	if rc.micDevice != nil {
		device = rc.micDevice()
	}
	if err := native.AudioStart(device, func(data []int16, _ float32) {
		rc.machine.PushPCM(int16ToFloat32(data), id)
	}); err != nil {
		log.Println("audio:", err)
		rc.machine.Dispatch(recording.Event{Type: recording.EventError, Error: err.Error()})
		rc.clearSession()
		rc.floatUI.showIssue(recordingIssueToFloating(rc.machine.State().Context.Issue))
		return
	}
	if rc.onMicrophoneStarted != nil {
		rc.onMicrophoneStarted(device)
	}
	rc.machine.MarkStreaming()
	if rc.feedback != nil && rc.feedbackConfig != nil {
		config := rc.feedbackConfig()
		if config.PlaySoundOnRecord {
			rc.machine.ArmPreviewWarmup()
		}
		rc.feedback.Start(config)
	}
	rc.floatUI.showRecording(handsFree)
	if !handsFree {
		rc.armLongPress(pressedAt)
	}
}

// armLongPress mirrors the original 600ms native long-press timer: holding Fn
// while starting/recording cancels the session and shows the long-press hint.
func (rc *recordingController) armLongPress(pressedAt time.Time) {
	id := rc.machine.State().Context.SessionID
	rc.longPress.arm(shortcutLongHold-time.Since(pressedAt), mygo.RunOnMain, func() {
		if id != "" && rc.machine.State().Context.SessionID == id {
			rc.triggerLongPress()
		}
	})
}

func (rc *recordingController) stopLongPress() {
	rc.longPress.cancel()
}

func (rc *recordingController) triggerLongPress() {
	rc.machine.Dispatch(recording.Event{Type: recording.EventLongPress})
	if rc.machine.State().Phase != recording.PhaseLongPressing {
		return
	}
	rc.stopAudio()
	rc.clearSession()
	rc.floatUI.showLongPressing()
}

// release mirrors RELEASE: finish the current session when starting or
// recording, and otherwise leave the state untouched.
func (rc *recordingController) release() {
	rc.stopLongPress()
	id := rc.takeSession()
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventRelease})
	rc.stopAudio()
	if id != "" {
		rc.machine.MarkStopped(id)
	}
	rc.handleCompletion(completion)
}

// finish mirrors FINISH and the hands-free finish button.
func (rc *recordingController) finish() {
	rc.stopLongPress()
	id := rc.takeSession()
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventFinish})
	rc.stopAudio()
	if id != "" {
		rc.machine.MarkStopped(id)
	}
	rc.handleCompletion(completion)
}

// cancel mirrors CANCEL and the hands-free cancel button.
func (rc *recordingController) cancel() {
	rc.generation.Add(1)
	rc.stopLongPress()
	rc.machine.Dispatch(recording.Event{Type: recording.EventCancel})
	rc.stopAudio()
	rc.clearSession()
	rc.floatUI.hide()
}

// retry re-runs a failed processing with the retained audio. Without a
// retryable failure it falls back to a fresh hands-free start.
func (rc *recordingController) retry() {
	rc.generation.Add(1)
	rc.stopLongPress()
	st := rc.machine.State()
	if st.Context.Issue == nil || !st.Context.Issue.CanRetry {
		rc.start(true)
		return
	}
	completion := rc.machine.Dispatch(recording.Event{Type: recording.EventRetry})
	if completion != nil {
		rc.handleCompletion(completion)
	}
}

// noSpeech handles the machine's RECOVERABLE_NO_SPEECH_DETECTED stop:
// Typeless stops the recorder (targetState "error", audio not processed) and
// handleRecoverableError shows so() for kt.MEDIUM.
func (rc *recordingController) noSpeech(sessionID string) {
	rc.sessionMu.Lock()
	current := rc.sessionID == sessionID
	if current {
		rc.sessionID = ""
	}
	rc.sessionMu.Unlock()
	if !current {
		return
	}
	rc.generation.Add(1)
	rc.stopLongPress()
	rc.stopAudio()
	rc.floatUI.showIssue(recordingIssueToFloating(rc.machine.State().Context.Issue))
}

func (rc *recordingController) takeSession() string {
	rc.sessionMu.Lock()
	id := rc.sessionID
	rc.sessionID = ""
	rc.sessionMu.Unlock()
	return id
}

func (rc *recordingController) clearSession() {
	rc.sessionMu.Lock()
	rc.sessionID = ""
	rc.sessionMu.Unlock()
}

func (rc *recordingController) handleCompletion(completion <-chan recording.Completion) {
	if completion == nil {
		rc.floatUI.hide()
		return
	}
	rc.floatUI.showProcessing()
	rc.floatUI.startProgress()
	gen := rc.generation.Load()
	go func() {
		c := <-completion
		if rc.generation.Load() != gen {
			return
		}
		rc.floatUI.stopProgress()
		if c.Err != nil {
			log.Println("process error:", c.Err)
			rc.floatUI.showIssue(recordingIssueToFloating(rc.machine.State().Context.Issue))
			return
		}
		if c.Result == nil {
			log.Println("process: no speech content")
			rc.floatUI.finishProcessing()
			return
		}
		log.Printf("done: session=%s mode=%s", c.Result.ID, c.Result.Mode)
		if rc.onResult != nil {
			rc.onResult(c.Result, gen)
		}
		if rc.generation.Load() != gen {
			return
		}
		if issue := rc.machine.State().Context.Issue; issue != nil && issue.Kind == recording.IssueRefinement {
			rc.floatUI.showIssue(recordingIssueToFloating(issue))
			return
		}
		rc.floatUI.finishProcessing()
	}()
}
