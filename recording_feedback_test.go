package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

func TestRecordingFeedbackRestoresOnlyItsOwnMute(t *testing.T) {
	var pending func()
	muted := false
	muteCalls, unmuteCalls := 0, 0
	played := []string{}
	f := &recordingFeedback{ops: feedbackOps{
		play: func(kind string) { played = append(played, kind) }, isMuted: func() bool { return muted },
		mute: func() int32 { muteCalls++; muted = true; return 0 }, unmute: func() int32 { unmuteCalls++; muted = false; return 0 },
		after: func(delay time.Duration, fn func()) func() {
			if delay != 500*time.Millisecond {
				t.Fatal(delay)
			}
			pending = fn
			return func() {}
		},
	}}
	cfg := settings.Defaults()
	f.Start(cfg)
	pending()
	f.Stop(true)
	f.Stop(true)
	if muteCalls != 1 || unmuteCalls != 1 || !slices.Equal(played, []string{"record-start", "record-end"}) {
		t.Fatal(muteCalls, unmuteCalls, played)
	}
	muted = true
	f.Start(cfg)
	pending()
	f.Stop(true)
	if !muted || muteCalls != 1 || unmuteCalls != 1 {
		t.Fatal("changed user's original mute")
	}
	muted = false
	f.Start(cfg)
	stale := pending
	f.Stop(false)
	stale()
	if muted || muteCalls != 1 {
		t.Fatal("late timer muted after recording ended")
	}
	cfg.PlaySoundOnRecord = false
	cfg.MuteWhileDictating = false
	played = nil
	f.Start(cfg)
	f.Stop(true)
	if len(played) != 0 || muteCalls != 1 {
		t.Fatal("disabled preferences were ignored")
	}
}
func TestOriginalRecordingSoundsDecode(t *testing.T) {
	for _, name := range []string{"record-start", "record-end"} {
		raw, err := recordingSounds.ReadFile("resources/sounds/" + name + ".wav")
		if err != nil {
			t.Fatal(err)
		}
		sound, err := audio.DecodeSound(raw)
		if err != nil || sound.Duration() <= 0 {
			t.Fatal(name, err)
		}
	}
}
