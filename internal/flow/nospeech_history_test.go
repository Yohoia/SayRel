package flow

import (
	"context"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

// Typeless RECORD.STOP with targetState "error": the recording_active
// placeholder row ends as status error with its duration, and the captured
// audio is saved for history download/retry.
func TestRecordNoSpeechStoresFailedRowAndAudio(t *testing.T) {
	for _, tc := range []struct {
		name               string
		history, saveAudio bool
		practice           bool
		wantRow, wantAudio bool
	}{
		{name: "history+audio", history: true, saveAudio: true, wantRow: true, wantAudio: true},
		{name: "history only", history: true, wantRow: true},
		{name: "history disabled", saveAudio: true},
		{name: "practice", history: true, saveAudio: true, practice: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, err := history.Open(context.Background(), ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			sink := &fakeAudioSink{}
			config := testConfig("http://unused", "http://unused")
			config.HistoryEnabled, config.SaveAudio = tc.history, tc.saveAudio
			controller := NewWithAudio(config, nil, sink, store)
			session := &recording.Session{ID: "silent"}
			if tc.practice {
				session.Practice = &recording.OwnedPracticeTarget{OwnerID: 1}
			}
			input := recording.Input{Kind: recording.InputAudio, Mode: recording.ModeAskAnything,
				PCM: make([]float32, 16000), DurationMs: 6000, Config: config}
			if err := controller.RecordNoSpeech(context.Background(), session, input); err != nil {
				t.Fatal(err)
			}
			row, err := store.Get(context.Background(), "silent")
			if err != nil {
				t.Fatal(err)
			}
			if !tc.wantRow {
				if row != nil || len(sink.writes) != 0 {
					t.Fatalf("row = %+v, audio writes = %d", row, len(sink.writes))
				}
				return
			}
			if row == nil || row.Status != history.StatusFailed || row.Mode != string(recording.ModeAskAnything) || row.Duration != 6000 {
				t.Fatalf("row = %+v, want failed ask_anything 6000ms", row)
			}
			if gotAudio := len(sink.writes["silent"]) > 0; gotAudio != tc.wantAudio {
				t.Fatalf("audio saved = %v, want %v", gotAudio, tc.wantAudio)
			}
			if tc.wantAudio && row.AudioLocalPath != "/tmp/silent.ogg" {
				t.Fatalf("audio_local_path = %q", row.AudioLocalPath)
			}
			if !tc.wantAudio && row.AudioLocalPath != "" {
				t.Fatalf("audio_local_path = %q without saveAudio", row.AudioLocalPath)
			}
		})
	}
}
