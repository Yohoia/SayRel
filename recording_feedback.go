package main

import (
	"embed"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/native"
)

// Typeless DOsqn1Op.js Cd: original record-start/end files, volume 0.4,
// stopping the previous effect before playing the next. Its muteAudio
// waits 500ms and only restores a mute introduced by this recording.
//
//go:embed resources/sounds/record-*.wav
var recordingSounds embed.FS

type feedbackOps struct {
	play         func(string)
	isMuted      func() bool
	mute, unmute func() int32
	after        func(time.Duration, func()) func()
}
type recordingFeedback struct {
	mu                    sync.Mutex
	ops                   feedbackOps
	active, muted, sounds bool
	generation            uint64
	cancel                func()
}

func newRecordingFeedback() *recordingFeedback {
	clips := map[string]*audio.Sound{}
	for _, name := range []string{"record-start", "record-end"} {
		raw, err := recordingSounds.ReadFile("resources/sounds/" + name + ".wav")
		if err != nil {
			panic(err)
		}
		clip, err := audio.DecodeSound(raw)
		if err != nil {
			panic(err)
		}
		clips[name] = clip
	}
	var player *audio.Player
	return &recordingFeedback{ops: feedbackOps{
		play: func(name string) {
			if player != nil {
				player.Stop()
			}
			player = clips[name].NewPlayer().SetVolume(0.4)
			player.Play()
		},
		isMuted: native.IsAudioMuted, mute: native.MuteAudio, unmute: native.UnmuteAudio,
		after: func(delay time.Duration, fn func()) func() {
			timer := time.AfterFunc(delay, fn)
			return func() { timer.Stop() }
		},
	}}
}
func (f *recordingFeedback) Start(config settings.Settings) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopLocked(false)
	f.active = true
	f.sounds = config.PlaySoundOnRecord
	f.generation++
	generation := f.generation
	if f.sounds {
		f.ops.play("record-start")
	}
	if config.MuteWhileDictating {
		f.cancel = f.ops.after(500*time.Millisecond, func() {
			f.mu.Lock()
			defer f.mu.Unlock()
			if !f.active || f.generation != generation {
				return
			}
			if !f.ops.isMuted() && f.ops.mute() == 0 {
				f.muted = true
			}
		})
	}
}
func (f *recordingFeedback) Stop(playEnd bool) {
	if f == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopLocked(playEnd)
}
func (f *recordingFeedback) stopLocked(playEnd bool) {
	wasActive := f.active
	f.active = false
	f.generation++
	if f.cancel != nil {
		f.cancel()
		f.cancel = nil
	}
	if f.muted {
		f.ops.unmute()
		f.muted = false
	}
	if wasActive && playEnd && f.sounds {
		f.ops.play("record-end")
	}
}
func (rc *recordingController) stopAudio() { native.AudioStop(); rc.feedback.Stop(true) }
