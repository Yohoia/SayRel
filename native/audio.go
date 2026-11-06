package native

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var audioOnce sync.Once
var audioErr error

var (
	audioStartC             func(deviceID string, cb uintptr) int32
	audioStopC              func() int32
	audioLevelC             func() float32
	audioBandC              func() float32
	audioPermissionStatusC  func() int32
	audioRequestPermissionC func() int32
	audioDiagnoseC          func() int32
)

var (
	// Serialize device lifecycle calls independently of PCM dispatch. Native
	// start/stop may wait for an in-flight callback to return.
	audioLifecycleMu sync.Mutex
	audioMu          sync.Mutex
	audioCallback    uintptr
	audioOnPCM       func(data []int16, level float32)
	audioStarted     bool
)

func loadAudio() error {
	audioOnce.Do(func() {
		l, err := load("AudioHelper")
		if err != nil {
			audioErr = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"audioStart", &audioStartC},
			{"audioStop", &audioStopC},
			{"audioLevel", &audioLevelC},
			{"audioBand", &audioBandC},
			{"audioPermissionStatus", &audioPermissionStatusC},
			{"audioRequestPermission", &audioRequestPermissionC},
			{"audioDiagnosePermission", &audioDiagnoseC},
		} {
			if err := l.sym(bind.fn, bind.name); err != nil {
				audioErr = err
				return
			}
		}
	})
	return audioErr
}

// AudioStart begins capturing the selected input device. The PCM callback
// fires on AVAudioEngine's thread with 16 kHz mono int16 chunks and an RMS
// level in 0..1. The callback is copied into a fresh slice before returning.
func AudioStart(deviceID string, onPCM func(data []int16, level float32)) error {
	if err := loadAudio(); err != nil {
		return err
	}
	audioLifecycleMu.Lock()
	defer audioLifecycleMu.Unlock()
	if audioStarted {
		return nil
	}
	if audioCallback == 0 {
		audioCallback = purego.NewCallback(func(data *int16, frames int32, level float32) {
			dispatchAudio(data, frames, level)
		})
	}
	audioMu.Lock()
	audioOnPCM = onPCM
	audioMu.Unlock()
	if ret := audioStartC(deviceID, audioCallback); ret != 0 {
		audioMu.Lock()
		audioOnPCM = nil
		audioMu.Unlock()
		return fmt.Errorf("native: audioStart failed (%d)", ret)
	}
	audioStarted = true
	return nil
}

// AudioStop stops capture.
func AudioStop() {
	if loadAudio() != nil {
		return
	}
	audioLifecycleMu.Lock()
	defer audioLifecycleMu.Unlock()
	if !audioStarted {
		return
	}
	_ = audioStopC()
	audioStarted = false
	audioMu.Lock()
	audioOnPCM = nil
	audioMu.Unlock()
}

// AudioLevel returns the last computed RMS level in 0..1.
func AudioLevel() float32 {
	if loadAudio() != nil {
		return 0
	}
	return audioLevelC()
}

// AudioBand returns the smoothed AnalyserNode-equivalent byte average (0..255)
// over FFT bins 14..140. The floating-bar waveform derives its input from it.
func AudioBand() float32 {
	if loadAudio() != nil {
		return 0
	}
	return audioBandC()
}

// AudioPermissionStatus returns the macOS microphone authorization status as
// the original permission:check('microphone') does: 0 not-determined,
// 1 granted, 2 denied/restricted.
func AudioPermissionStatus() int32 {
	if loadAudio() != nil {
		return 2
	}
	return audioPermissionStatusC()
}

// MicrophoneDiagnosis mirrors Typeless permission:diagnose-microphone.
type MicrophoneDiagnosis int32

const (
	MicrophoneGrantedButDeviceUnavailable MicrophoneDiagnosis = 0
	MicrophonePermissionDenied            MicrophoneDiagnosis = 1
	MicrophonePermissionRestricted        MicrophoneDiagnosis = 2
)

// AudioDiagnosePermission reports why the microphone could not start. When
// the helper is unavailable it reports denied, matching ho()'s fallback to the
// permission variant when the diagnosis fails.
func AudioDiagnosePermission() MicrophoneDiagnosis {
	if loadAudio() != nil {
		return MicrophonePermissionDenied
	}
	return MicrophoneDiagnosis(audioDiagnoseC())
}

// AudioRequestPermission mirrors requestPermission('microphone'): it returns
// the current grant immediately when the status is already granted or denied,
// and otherwise asks macOS for microphone access once and waits for the
// user's answer (1 granted, 2 denied).
func AudioRequestPermission() int32 {
	if loadAudio() != nil {
		return 2
	}
	return audioRequestPermissionC()
}

func dispatchAudio(data *int16, frames int32, level float32) {
	if data == nil || frames <= 0 {
		return
	}
	raw := unsafe.Slice(data, int(frames))
	buf := make([]int16, int(frames))
	copy(buf, raw)
	audioMu.Lock()
	onPCM := audioOnPCM
	audioMu.Unlock()
	if onPCM != nil {
		onPCM(buf, level)
	}
}
