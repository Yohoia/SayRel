package recording

import (
	"context"
	"math"
	"time"
)

// No-speech detection ports Typeless 2.10.0 BHIm7wKJ.mjs:
//
//   - recording_active `after: { 1000: "startVolumeDetection" }` sends
//     VOLUME.START_DETECTION { stream: recorderState.mediaStream, duration: 5 }.
//     The 1s clock starts when recording_active is entered. That happens on
//     initializeRecording onDone (login/network/permission checks, which run
//     beside getUserMedia) when the key was already released or the start was
//     hands-free, and otherwise on KEY.UP from awaiting_long_press_or_tap. A
//     key still held after 600ms gets LONG_HOLD → long_pressing and never
//     enters recording_active. Here those points are Start(handsFree=true),
//     SetHandsFree and EnterPushToTalk.
//   - The delay belongs to the parent state, so substate changes (mode chord)
//     neither restart nor cancel it. `stopping` entry runs
//     cancelVolumeDetection; leaving recording_active drops the pending delay.
//   - recorderState.mediaStream is only published by the recorder's
//     notifyListeners on the first audio frame. Without it Co() throws
//     "Invalid media stream", VOLUME.DETECTION_ERROR is ignored, and that
//     recording is never checked.
//   - Co() connects a fresh AnalyserNode (fftSize 0x800) to the stream when
//     detection starts, so it sees only audio from that moment on (earlier
//     frames read as 128). It samples immediately and then every
//     cr.checkInterval (100ms) until sound is detected or the elapsed time
//     reaches the duration.
//   - guard hasDetectedSilence: VOLUME.DETECTION_COMPLETE with detected=false
//     moves to stopping → error with RECOVERABLE_NO_SPEECH_DETECTED.

// noSpeechWindowSamples is the AnalyserNode fftSize (0x800). Typeless's
// AudioContext runs at $t = 0x3e80 (16 kHz), the same rate as our PCM.
const noSpeechWindowSamples = 2048

// previewSpeechSamplesRequired prevents a single startup spike from opening
// the live-caption gate. The native recorder delivers 2048 samples at 16 kHz,
// so a normal speech block satisfies this when the first 128 ms audio block
// arrives from the native recorder.
const previewSpeechSamplesRequired = 1024

// previewSpeechRMS is deliberately stricter than soundInWindow. The latter
// mirrors Typeless's microphone-presence detector and treats one quantized
// sample as sound. Live captions need a speech-like energy level instead, or
// an idle microphone's noise floor can make an ASR provider's speculative
// first word visible.
const previewSpeechRMS = 0.015

// NoSpeechMessage is the Typeless alert description for this error
// (floating_bar__alert__microphone_access_denied__description).
const NoSpeechMessage = "Please check if your microphone is muted or try a different microphone."

// enterRecordingActiveLocked marks Typeless's recording_active entry and
// schedules its one-shot 1s detection. The caller holds m.mu.
func (m *Machine) enterRecordingActiveLocked() {
	s := m.session
	if s == nil || s.noSpeechArmed || (m.state.Phase != PhaseStarting && m.state.Phase != PhaseRecording) {
		return
	}
	s.noSpeechArmed = true
	m.stopNoSpeechLocked()
	done := make(chan struct{})
	m.noSpeechDone = done
	go m.runNoSpeech(s, done)
}

// stopNoSpeechLocked mirrors cancelVolumeDetection. The caller holds m.mu.
func (m *Machine) stopNoSpeechLocked() {
	if m.noSpeechDone != nil {
		close(m.noSpeechDone)
		m.noSpeechDone = nil
	}
}

func (m *Machine) runNoSpeech(s *Session, done <-chan struct{}) {
	select {
	case <-done:
		return
	case <-time.After(m.opts.NoSpeechDelay):
	}
	m.mu.Lock()
	if !m.noSpeechActiveLocked(s, done) || s.samples == 0 {
		// No first audio frame yet: no mediaStream, detection error ignored.
		m.mu.Unlock()
		return
	}
	connectedAt := s.samples // the analyser only hears samples after this
	m.mu.Unlock()
	started := time.Now()
	for {
		m.mu.Lock()
		if !m.noSpeechActiveLocked(s, done) {
			m.mu.Unlock()
			return
		}
		heard := min(noSpeechWindowSamples, s.samples-connectedAt)
		if soundInWindow(latestSamples(s.Frames, heard)) {
			m.mu.Unlock()
			return
		}
		if time.Since(started) >= m.opts.NoSpeechWindow {
			input, record := m.noSpeechLocked(s)
			m.mu.Unlock()
			m.emitState()
			if m.opts.OnNoSpeech != nil {
				m.opts.OnNoSpeech(s.ID)
			}
			if record {
				m.recordNoSpeech(s, input)
			}
			return
		}
		m.mu.Unlock()
		select {
		case <-done:
			return
		case <-time.After(m.opts.NoSpeechInterval):
		}
	}
}

func (m *Machine) noSpeechActiveLocked(s *Session, done <-chan struct{}) bool {
	select {
	case <-done:
		return false
	default:
	}
	phase := m.state.Phase
	return m.session == s && (phase == PhaseStarting || phase == PhaseRecording) && !s.Stopped && s.ctx.Err() == nil
}

// noSpeechLocked enters the recoverable error. Typeless stops the recorder
// with targetState "error": the audio is not transcribed, and there is no
// retained input to retry from the bar. The captured audio is returned for
// the history record. The caller holds m.mu.
func (m *Machine) noSpeechLocked(s *Session) (Input, bool) {
	mode := m.state.Context.Mode
	input := Input{
		Kind: InputAudio, PCM: mergeFrames(s.Frames), Mode: s.Mode,
		DurationMs: time.Since(s.StartedAt).Milliseconds(),
		Config:     s.Config, Context: s.CapturedContext,
	}
	record := s.Practice == nil
	m.releaseSessionLocked()
	m.retryInput, m.refinementRetry = nil, nil
	m.state = State{Phase: PhaseError, Context: Context{
		Mode:  mode,
		Error: NoSpeechMessage,
		Issue: &Issue{Kind: IssueNoSpeech, Message: NoSpeechMessage},
	}}
	return input, record
}

// recordNoSpeech ports the RECORD.STOP "error" branch: the history row gets
// status error and its duration, then the recording is saved. Typeless
// swallows failures here (try { ... } catch {}).
func (m *Machine) recordNoSpeech(s *Session, input Input) {
	h, ok := m.handler.(interface {
		RecordNoSpeech(context.Context, *Session, Input) error
	})
	if !ok {
		return
	}
	_ = h.RecordNoSpeech(context.Background(), s, input)
	if m.opts.OnNoSpeechRecorded != nil {
		m.opts.OnNoSpeechRecorded(s.ID)
	}
}

// latestSamples returns up to n of the most recent samples, oldest first,
// like AnalyserNode.getByteTimeDomainData's window.
func latestSamples(frames [][]float32, n int) []float32 {
	total := 0
	first := len(frames)
	for first > 0 && total < n {
		first--
		total += len(frames[first])
	}
	out := make([]float32, 0, total)
	for _, f := range frames[first:] {
		out = append(out, f...)
	}
	return out[max(0, len(out)-n):]
}

// soundInWindow mirrors Co's detection loop on getByteTimeDomainData:
// detected when any byte b satisfies |b - 128| >= silenceThreshold (1).
// Web Audio converts a float sample x to b = floor(128 * (1 + x)) clamped to
// [0, 255]. An empty window reads as 128 everywhere, i.e. silence.
func soundInWindow(samples []float32) bool {
	const silenceThreshold = 1 // cr.silenceThreshold
	for _, x := range samples {
		b := max(0, min(255, int(math.Floor(128*(1+float64(x))))))
		if b-128 >= silenceThreshold || 128-b >= silenceThreshold {
			return true
		}
	}
	return false
}

// previewSpeechInWindow detects meaningful audio energy for the optional live
// caption. Subtracting the mean rejects a constant device offset, then RMS
// avoids opening the gate on a single noisy sample.
func previewSpeechInWindow(samples []float32) bool {
	if len(samples) == 0 {
		return false
	}
	var mean float64
	for _, x := range samples {
		mean += float64(x)
	}
	mean /= float64(len(samples))
	var energy float64
	for _, x := range samples {
		delta := float64(x) - mean
		energy += delta * delta
	}
	rms := math.Sqrt(energy / float64(len(samples)))
	return rms >= previewSpeechRMS
}
