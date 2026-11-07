package flow

import (
	"context"
	"github.com/yohoia/mygo-sayrel/internal/audio"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"os"
	"path/filepath"
	"testing"
)

func TestTranslationRequiresExplicitTargetBeforeProviderSetup(t *testing.T) {
	cfg := ConfigFromSettings(settings.Defaults())
	c := New(cfg, nil, nil)
	if got := c.StartIssue(recording.ModeTranslation); got == nil || got.Kind != recording.IssueTranslationTarget {
		t.Fatalf("unset target: %+v", got)
	}
	cfg.TranslationTargetLanguage = "ja"
	if got := c.StartIssueWithConfig(recording.ModeTranslation, cfg); got == nil || got.Kind != recording.IssueProvider {
		t.Fatalf("configured target should continue to provider check: %+v", got)
	}
}

func TestHistoryOriginalModesReachTheCorrectProcessingMode(t *testing.T) {
	store := retryStore(t)
	ogg, err := audio.EncodeOpus(make([]float32, 1600), 16000, 1, 32000)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "saved.ogg")
	if err := os.WriteFile(file, ogg, 0600); err != nil {
		t.Fatal(err)
	}
	c := New(ConfigFromSettings(settings.Defaults()), nil, store)
	for _, mode := range []struct {
		stored     string
		processing recording.Mode
	}{{"voice_command", recording.ModeAskAnything}, {"voice_translation", recording.ModeTranslation}, {"voice_transcript", recording.ModeVoiceTranscript}} {
		if err := store.Upsert(context.Background(), history.UpsertInput{ID: mode.stored, Mode: history.Str(mode.stored), AudioLocalPath: history.Str(file)}); err != nil {
			t.Fatal(err)
		}
		input, err := c.PrepareHistoryRetry(context.Background(), mode.stored, false, nil)
		if err != nil || input.Mode != mode.processing || input.Kind != recording.InputAudio {
			t.Fatalf("%s retry=%+v, %v", mode.stored, input, err)
		}
	}
}
