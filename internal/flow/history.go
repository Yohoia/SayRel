package flow

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"

	"github.com/yohoia/mygo-sayrel/internal/audio"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

type historyReader interface {
	Get(context.Context, string) (*history.Record, error)
}

func (c *Controller) writeHistory(ctx context.Context, session *recording.Session, in history.UpsertInput) error {
	if session.HistoryRetry || session.RefinementRetry {
		writer, ok := c.history.(interface {
			UpdateExisting(context.Context, history.UpsertInput) error
		})
		if !ok {
			return errors.New("History retry is unavailable")
		}
		return writer.UpdateExisting(ctx, in)
	}
	return c.history.Upsert(ctx, in)
}

// PrepareRetry ports both branches of SayRel retry. Keep
// the original session's retention/audio settings, use the current writing
// configuration, and apply current privacy switches to the captured context.
func (c *Controller) PrepareRetry(ctx context.Context, retained recording.Input, current any, refinementOnly bool) (recording.Input, error) {
	previous, ok := retained.Config.(Config)
	if !ok {
		previous = c.currentConfig()
	}
	now, ok := current.(Config)
	if !ok {
		now = c.currentConfig()
	}
	merged := previous.Clone()
	if refinementOnly {
		merged.Providers = now.Clone().Providers
		merged.PolishLevel, merged.WritingStyle = now.PolishLevel, now.WritingStyle
		merged.AutoPunctuation, merged.CustomInstructions = now.AutoPunctuation, now.CustomInstructions
		merged.PreferredLanguages = append([]string(nil), now.PreferredLanguages...)
	}
	merged.SendFocusedAppContext, merged.SendScreenContext = now.SendFocusedAppContext, now.SendScreenContext
	snapshot, _, err := resolveSessionContext(ctx, retained.Context)
	if err != nil {
		return recording.Input{}, err
	}
	raw, _ := json.Marshal(snapshot)
	retained.Config, retained.Context = merged, savedRetryContext(string(raw), merged)
	return retained, nil
}

func (c *Controller) requireHistory(ctx context.Context, id string) error {
	reader, ok := c.history.(historyReader)
	if !ok {
		return errors.New("History is unavailable")
	}
	row, err := reader.Get(ctx, id)
	if err != nil {
		return err
	}
	if row == nil {
		return errors.New("This recording is no longer available")
	}
	return nil
}

// PrepareHistoryRetry ports recordingMachine.retryHistory. Metadata and
// context come from the original recording, models from the current snapshot.
func (c *Controller) PrepareHistoryRetry(ctx context.Context, id string, refine bool, snapshot any) (recording.Input, error) {
	reader, ok := c.history.(historyReader)
	if !ok {
		return recording.Input{}, errors.New("History is unavailable")
	}
	row, err := reader.Get(ctx, id)
	if err != nil {
		return recording.Input{}, err
	}
	if row == nil {
		return recording.Input{}, errors.New("This recording is no longer available")
	}
	config, ok := snapshot.(Config)
	if !ok {
		config = c.currentConfig()
	}
	var meta history.Meta
	_ = json.Unmarshal(row.ModeMeta, &meta)
	if refine && row.Mode != string(recording.ModeVoiceTranscript) {
		return recording.Input{}, errors.New("Only saved dictations can be refined again")
	}
	if refine && strings.TrimSpace(meta.Transcript) == "" {
		return recording.Input{}, errors.New("No original transcript is available for this dictation")
	}
	mode := recording.Mode(row.Mode)
	switch row.Mode {
	case "voice_command":
		mode = recording.ModeAskAnything
	case "voice_translation":
		mode = recording.ModeTranslation
	}
	input := recording.Input{Kind: recording.InputAudio, Mode: mode, DurationMs: int64(row.Duration), Config: config, Context: savedRetryContext(row.AudioContext, config)}
	// History's original Retry always reprocesses saved audio. The local
	// refinement-only adapter is reserved for an explicit internal request.
	refinementOnly := refine && strings.TrimSpace(meta.Transcript) != ""
	if refinementOnly {
		p, _, selected, err := providers.SelectedProvider(config.Providers, providers.ServiceRefinement)
		if err != nil || !selected || providers.ProviderConfigurationIssue(p) != "" {
			return recording.Input{}, errors.New("Choose a default writing model in Providers before retrying refinement.")
		}
		input.Kind, input.Transcript, input.DetectedLanguage, input.Asr = recording.InputTranscript, meta.Transcript, meta.DetectedLanguage, meta.Asr
		return input, nil
	}
	if row.AudioLocalPath == "" {
		return recording.Input{}, errors.New("No audio was saved for this recording, so it cannot be retried")
	}
	f, err := os.Open(row.AudioLocalPath)
	if err != nil {
		return recording.Input{}, errors.New("The saved audio file is no longer available")
	}
	defer f.Close()
	input.PCM, input.SampleRate, err = audio.DecodeOpusMono(ctx, f)
	if err != nil {
		return recording.Input{}, err
	}
	return input, nil
}

// Source retryContext honors current privacy switches and never captures
// whatever happens to be focused while the user is browsing history.
func savedRetryContext(raw string, config Config) *providers.ContextSnapshot {
	if !config.SendFocusedAppContext {
		return nil
	}
	var saved *providers.ContextSnapshot
	if json.Unmarshal([]byte(raw), &saved) != nil || saved == nil {
		return nil
	}
	secure := saved.FocusedInput != nil && saved.FocusedInput.IsSecure
	if secure {
		saved.FocusedInput.SelectedText = ""
		saved.FocusedInput.ValuePreview = ""
	}
	if !config.SendScreenContext || secure {
		saved.VisibleText = ""
		saved.ScreenContent = ""
	}
	return saved
}

// RecordNoSpeech ports Typeless's RECORD.STOP targetState "error" branch for
// RECOVERABLE_NO_SPEECH_DETECTED: the recording_active placeholder row ends
// with status error and its duration, and the captured audio is saved. The
// local history/audio switches gate it exactly like Process, and Typeless's
// "error" status is stored as this port's failed status.
func (c *Controller) RecordNoSpeech(ctx context.Context, session *recording.Session, input recording.Input) error {
	config := c.currentConfig()
	if snap, ok := input.Config.(Config); ok {
		config = snap
	}
	if session.Practice != nil || !config.HistoryEnabled || c.history == nil {
		return nil
	}
	mode := string(input.Mode)
	duration := float64(input.DurationMs)
	if err := c.history.Upsert(ctx, history.UpsertInput{
		ID:       session.ID,
		Status:   history.Str(history.StatusFailed),
		Mode:     &mode,
		Duration: &duration,
	}); err != nil {
		return err
	}
	if !config.SaveAudio || len(input.PCM) == 0 || c.audio == nil {
		return nil
	}
	ogg, err := audio.EncodeOpus(input.PCM, sampleRate, 1, 32000)
	if err != nil {
		return err
	}
	file, err := c.audio.WriteAudio(session.ID, ogg)
	if err != nil {
		return err
	}
	return c.history.Upsert(ctx, history.UpsertInput{ID: session.ID, AudioLocalPath: &file})
}
