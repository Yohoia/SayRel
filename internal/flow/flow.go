// Package flow wires the recording state machine to the provider and
// insertion services. It mirrors the transcribe → refine → insert tail of the
// original RecordingMachine.process() for the first-version modes.
package flow

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/audio"
	appcontext "github.com/yohoia/mygo-sayrel/internal/context"
	"github.com/yohoia/mygo-sayrel/internal/grounding"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

// sampleRate mirrors AUDIO.SAMPLE_RATE.
const sampleRate = 16000

// Config mirrors the subset of Settings the first-version flow consumes.
type Config struct {
	DictationMode             recording.Mode
	AutoDetectLanguage        bool
	TranslationTargetLanguage string
	TranscriptionLanguage     string // "" mirrors null
	PreferredLanguages        []string
	PolishLevel               string // raw | light | strong
	WritingStyle              string // neutral | formal | casual | concise
	AutoPunctuation           bool
	AddTrailingSpace          bool
	CustomInstructions        string
	SendFocusedAppContext     bool
	SendScreenContext         bool
	HistoryEnabled            bool
	SaveAudio                 bool
	DictionaryLearning        bool
	Providers                 providers.ServiceProviders
	WebSearch                 websearch.Config
}

// Clone returns a deep copy of the config slices so sessions do not share
// mutable state with the live settings.
func (c Config) Clone() Config {
	c.WebSearch = c.WebSearch.Clone()
	out := c
	out.PreferredLanguages = append([]string(nil), c.PreferredLanguages...)
	out.Providers = providers.ServiceProviders{
		Profiles:      append([]providers.Profile(nil), c.Providers.Profiles...),
		Transcription: cloneSelection(c.Providers.Transcription),
		Refinement:    cloneSelection(c.Providers.Refinement),
	}
	for i := range out.Providers.Profiles {
		out.Providers.Profiles[i].Models = append([]string(nil), c.Providers.Profiles[i].Models...)
	}
	return out
}

func cloneSelection(s *providers.Selection) *providers.Selection {
	if s == nil {
		return nil
	}
	copy := *s
	return &copy
}

// ProviderPresets mirrors the first-version provider presets (DeepSeek
// refinement, Qwen ASR transcription). Profiles are enabled only when their
// API key is present, matching how an enabled preset plus a configured key
// would look in the persisted state.
func ProviderPresets(qwenAPIKey, deepseekAPIKey string) providers.ServiceProviders {
	qwen := providers.Profile{
		ID:         "asr-aliyun_qwen",
		PresetID:   "asr-aliyun_qwen",
		Name:       "Alibaba Cloud",
		Enabled:    qwenAPIKey != "",
		Endpoint:   "wss://dashscope.aliyuncs.com/api-ws/v1/realtime",
		APIKey:     qwenAPIKey,
		Models:     []string{"qwen-audio-3.1-asr-flash-message", "qwen-audio-3.1-asr-flash-streaming", "fun-asr-realtime", "qwen3-asr-flash", "fun-asr-flash-2026-06-15"},
		Service:    providers.ServiceTranscription,
		Protocol:   "qwen-asr",
		ResourceID: "volc.bigasr.sauc.duration",
		APIVersion: "2024-10-21",
	}
	deepseek := providers.Profile{
		ID:           "llm-deepseek",
		PresetID:     "llm-deepseek",
		Name:         "DeepSeek",
		Enabled:      deepseekAPIKey != "",
		Endpoint:     "https://api.deepseek.com/v1",
		APIKey:       deepseekAPIKey,
		Models:       []string{"deepseek-flash", "deepseek-v4-pro"},
		Service:      providers.ServiceRefinement,
		Protocol:     "openai-chat",
		ThinkingMode: "auto",
		ResourceID:   "volc.bigasr.sauc.duration",
		APIVersion:   "2024-10-21",
	}
	state := providers.ServiceProviders{Profiles: []providers.Profile{qwen, deepseek}}
	if qwen.Enabled && providers.ProviderConfigurationIssue(qwen) == "" {
		state.Transcription = &providers.Selection{ProviderID: qwen.ID, Model: "qwen3-asr-flash"}
	}
	if deepseek.Enabled && providers.ProviderConfigurationIssue(deepseek) == "" {
		state.Refinement = &providers.Selection{ProviderID: deepseek.ID, Model: "deepseek-flash"}
	}
	return state
}

// DefaultConfig mirrors the original defaults plus the first-version
// provider presets, for the pre-settings bootstrap used by tests.
func DefaultConfig(qwenAPIKey, deepseekAPIKey string) Config {
	return Config{
		DictationMode:         recording.ModeVoiceTranscript,
		AutoDetectLanguage:    false,
		PolishLevel:           "light",
		WritingStyle:          "neutral",
		AutoPunctuation:       true,
		AddTrailingSpace:      true,
		SendFocusedAppContext: true,
		SendScreenContext:     true,
		HistoryEnabled:        true,
		SaveAudio:             true,
		DictionaryLearning:    false,
		Providers:             ProviderPresets(qwenAPIKey, deepseekAPIKey),
	}
}

// ConfigFromSettings maps a persisted settings object onto the subset of
// settings the first-version flow consumes. It is the single bridge between
// the settings store and the recording controller.
func ConfigFromSettings(s settings.Settings) Config {
	return Config{
		DictationMode:             s.DictationMode,
		AutoDetectLanguage:        s.AutoDetectLanguage,
		TranscriptionLanguage:     s.TranscriptionLanguage,
		TranslationTargetLanguage: s.TranslationTargetLanguage,
		PreferredLanguages:        s.PreferredLanguages,
		PolishLevel:               "light", // Fixed local provider adaptation; Typeless has no level setting.
		WritingStyle:              "neutral",
		AutoPunctuation:           s.AutoPunctuation,
		AddTrailingSpace:          s.AddTrailingSpace,
		SendFocusedAppContext:     s.SendFocusedAppContext,
		SendScreenContext:         s.SendScreenContext,
		HistoryEnabled:            s.HistoryEnabled,
		SaveAudio:                 s.SaveAudio,
		DictionaryLearning:        s.DictionaryModelLearning, // LiquidType learning is the only learning path.
		Providers:                 s.ServiceProviders,
		WebSearch:                 s.WebSearch,
	}
}

// AudioSink persists an encoded Ogg/Opus recording and returns the path it
// was written to, mirroring the onAudioEncoded callback in recordingMachine.ts.
// Keeping it as a small interface lets the flow stay free of filesystem and
// app concerns.
type AudioSink interface {
	WriteAudio(id string, ogg []byte) (string, error)
}

// Learning is the dictionary-learning dependency. The concrete
// *learning.Manager implements it; flow keeps the interface to stay testable.
type Learning interface {
	CaptureSnapshot() *insertion.InputSnapshot
	TrackInsertedDictation(input learning.TrackInput)
}

// Controller implements recording.Handler with the first-version providers.
type Controller struct {
	config         Config
	configSource   func() Config
	insert         *insertion.Service
	history        history.Sink
	audio          AudioSink
	learning       Learning
	captureContext func(Config) *providers.ContextSnapshot
	// readSelection replaces the native getSelectedText fallback in tests.
	readSelection func(disableSimulateCopy bool) string
	seq           uint64
}

// New returns a Controller bound to config and the insertion service.
func New(config Config, insert *insertion.Service, sinks ...history.Sink) *Controller {
	return NewWithAudio(config, insert, nil, sinks...)
}

// NewWithAudio returns a Controller bound to config, the insertion service,
// an optional audio sink, and optional history sinks. It mirrors New and is
// used by main to wire the recordings directory.
func NewWithAudio(config Config, insert *insertion.Service, audioSink AudioSink, sinks ...history.Sink) *Controller {
	c := &Controller{config: config, insert: insert}
	if len(sinks) > 0 {
		c.history = sinks[0]
	}
	c.audio = audioSink
	return c
}

// SetLearning binds the dictionary-learning manager. It is optional; without
// it Process never captures snapshots or tracks edits.
func (c *Controller) SetLearning(l Learning) { c.learning = l }

// StopLearningTracking mirrors recordingMachine.ts's start/cancel cleanup.
func (c *Controller) StopLearningTracking() {
	if tracker, ok := c.learning.(interface{ StopTracking() }); ok {
		tracker.StopTracking()
	}
}

func (c *Controller) FinishLearningTracking() {
	if tracker, ok := c.learning.(interface{ FinishTracking() }); ok {
		tracker.FinishTracking()
	} else {
		c.StopLearningTracking()
	}
}

func (c *Controller) NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		c.seq++
		return fmt.Sprintf("sayrel-%d", c.seq)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// SetConfigSource refreshes the snapshot for each new session. Active
// sessions retain their captured Config, as in the original state machine.
func (c *Controller) SetConfigSource(source func() Config) { c.configSource = source }
func (c *Controller) currentConfig() Config {
	if c.configSource != nil {
		return c.configSource().Clone()
	}
	return c.config.Clone()
}
func (c *Controller) SnapshotConfig() any { return c.currentConfig() }

// SayRel newSession snapshots listDictionary().map(entry => entry.word).
// Dictionary use is independent of whether the user saves recording history.
func (c *Controller) SnapshotDictionary() ([]string, error) {
	reader, ok := c.history.(interface {
		ListDictionary(context.Context) ([]history.DictionaryEntry, error)
	})
	if !ok {
		return nil, nil
	}
	entries, err := reader.ListDictionary(context.Background())
	if err != nil {
		return nil, errors.New("Could not read your dictionary. Please try again.")
	}
	words := make([]string, len(entries))
	for i, entry := range entries {
		words[i] = entry.Word
	}
	return words, nil
}

func (c *Controller) DefaultMode() recording.Mode {
	config := c.currentConfig()
	if config.DictationMode == "" {
		return recording.ModeVoiceTranscript
	}
	return config.DictationMode
}

// StartIssue mirrors recordingSetupIssue for the wired modes.
func (c *Controller) StartIssue(mode recording.Mode) *recording.Issue {
	return c.StartIssueWithConfig(mode, c.currentConfig())
}

// Practice requires a writing model even for dictation, like requireRefinement
// in SayRel recordingMachine.start. A raw fallback must not look like a
// successfully refined practice.
func (c *Controller) StartPracticeIssue(mode recording.Mode, snapshot any) *recording.Issue {
	if mode == recording.ModeTranslation {
		return c.StartIssueWithConfig(mode, snapshot)
	}
	return c.StartIssueWithConfig(recording.ModeAskAnything, snapshot)
}

// PracticeConfig freezes the same no-history/no-audio policy as SayRel's
// practice session snapshot, before live transcription or retry can start.
func (c *Controller) PracticeConfig(snapshot any) any {
	config, ok := snapshot.(Config)
	if !ok {
		config = c.currentConfig()
	}
	config.HistoryEnabled, config.SaveAudio, config.DictionaryLearning = false, false, false
	return config
}

func (c *Controller) StartIssueWithConfig(mode recording.Mode, snapshot any) *recording.Issue {
	config, ok := snapshot.(Config)
	if !ok {
		config = c.currentConfig()
	}

	// Typeless checkTranslationModeAvailable rejects an unset target instead
	// of silently translating into English.
	if mode == recording.ModeTranslation && config.TranslationTargetLanguage == "" {
		return &recording.Issue{Kind: recording.IssueTranslationTarget, Message: "No target language selected"}
	}

	services := []providers.Service{providers.ServiceTranscription}
	if mode == recording.ModeTranslation || mode == recording.ModeAskAnything {
		services = append(services, providers.ServiceRefinement)
	}
	for _, service := range services {
		message := "Choose a default transcription model in Providers before recording."
		if service == providers.ServiceRefinement {
			message = "Choose a default writing model in Providers before using this mode."
		}
		issueService := recording.IssueServiceTranscription
		if service == providers.ServiceRefinement {
			issueService = recording.IssueServiceRefinement
		}
		profile, _, ok, err := providers.SelectedProvider(config.Providers, service)
		if err == nil && ok && providers.ProviderConfigurationIssue(profile) == "" {
			continue
		}
		return &recording.Issue{Kind: recording.IssueProvider, Service: issueService, Message: message}
	}
	return nil
}

func recognitionLanguage(c Config) *string {
	if c.AutoDetectLanguage {
		return nil
	}
	if c.TranscriptionLanguage != "" {
		return &c.TranscriptionLanguage
	}
	if len(c.PreferredLanguages) > 0 {
		return &c.PreferredLanguages[0]
	}
	en := "en"
	return &en
}

// liveAdapter adapts a providers live session to the recording.LiveSession
// interface, translating the result channel.
type liveAdapter struct {
	live *providers.LiveSession
}

func (a *liveAdapter) PushPCM(chunk []float32) { a.live.PushPCM(chunk) }
func (a *liveAdapter) Finish()                 { a.live.Finish() }
func (a *liveAdapter) Abort()                  { a.live.Abort() }
func (a *liveAdapter) Partials() <-chan string { return a.live.Partials() }

func (a *liveAdapter) Result() <-chan recording.LiveOutcome {
	ch := make(chan recording.LiveOutcome, 1)
	go func() {
		out := <-a.live.Result()
		lo := recording.LiveOutcome{Err: out.Err}
		if out.Err == nil {
			lo.Transcript = out.Result.Text
			lo.DetectedLanguage = out.Result.DetectedLanguage
			lo.Provider = out.Result.Provider
		}
		ch <- lo
	}()
	return ch
}

// BeginLive mirrors beginAsr: start a live transcription session when the
// selected provider supports it, otherwise return nil.
func (c *Controller) BeginLive(session *recording.Session) recording.LiveSession {
	config := c.currentConfig()
	if snap, ok := session.Config.(Config); ok {
		config = snap
	}
	profile, model, ok, err := providers.SelectedProvider(config.Providers, providers.ServiceTranscription)
	if err != nil || !ok {
		return nil
	}
	if !providers.SupportsLiveTranscription(profile, model) {
		return nil
	}
	req := providers.TranscriptionRequest{
		SampleRate:     sampleRate,
		Language:       recognitionLanguage(config),
		Languages:      config.PreferredLanguages,
		Dictionary:     session.Dictionary,
		Mode:           string(session.Mode),
		ProviderPolish: session.Mode == recording.ModeVoiceTranscript && config.PolishLevel != "raw",
	}
	live, err := providers.StartLiveTranscription(context.Background(), profile, model, req, sampleRate, nil, nil)
	if err != nil {
		return nil
	}
	return &liveAdapter{live: live}
}

// Process mirrors the transcribe → refine → insert tail of the original
// process() for voice_transcript and voice_command. Empty transcripts yield a
// nil result with no error, matching the original's null return.
func (c *Controller) Process(ctx context.Context, session *recording.Session, input recording.Input) (result *recording.Result, processErr error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	config := c.currentConfig()
	if snap, ok := input.Config.(Config); ok {
		config = snap
	}
	if session.Practice != nil {
		config.HistoryEnabled, config.SaveAudio, config.DictionaryLearning = false, false, false
	}
	contextValue := input.Context
	if contextValue == nil {
		contextValue = session.CapturedContext
	}
	appContext, origin, err := resolveSessionContext(ctx, contextValue)
	if err != nil {
		return nil, err
	}

	if input.Mode == recording.ModeDesktopCommand {
		return nil, fmt.Errorf("mode %s is not available in this build", input.Mode)
	}

	historyEnabled := (config.HistoryEnabled || session.HistoryRetry) && c.history != nil
	wroteProcessing := false
	defer func() {
		if processErr == nil || !wroteProcessing || session.HistoryRefinement || session.RefinementRetry {
			return
		}
		cleanup := context.Background()
		if c.requireHistory(cleanup, session.ID) != nil {
			return
		}
		status := history.StatusFailed
		if ctx.Err() != nil {
			status = history.StatusCancelled
		}
		update := history.UpsertInput{ID: session.ID, Status: history.Str(status)}
		// Match SayRel fail/cancel for newly written history too. Cleanup
		// must use an update so concurrent deletion cannot recreate a row.
		if writer, ok := c.history.(interface {
			UpdateExisting(context.Context, history.UpsertInput) error
		}); ok {
			_ = writer.UpdateExisting(cleanup, update)
		} else {
			_ = c.writeHistory(cleanup, session, update)
		}
	}()

	if historyEnabled && !session.HistoryRefinement && !session.RefinementRetry {
		mode := string(input.Mode)
		duration := float64(input.DurationMs)
		if err := c.writeHistory(ctx, session, history.UpsertInput{
			ID:       session.ID,
			Status:   history.Str(history.StatusProcessing),
			Mode:     &mode,
			Duration: &duration,
		}); err != nil {
			return nil, err
		}
		wroteProcessing = true
	}

	// Save the recording before transcription, mirroring the original's
	// transcribe(): encode when there is audio and (history + saveAudio) is
	// enabled, then persist through the audio sink and record its path.
	if historyEnabled && config.SaveAudio && !session.HistoryRetry && len(input.PCM) > 0 && c.audio != nil {
		ogg, err := audio.EncodeOpus(input.PCM, sampleRate, 1, 32000)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		file, err := c.audio.WriteAudio(session.ID, ogg)
		if err != nil {
			return nil, err
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		_ = c.writeHistory(ctx, session, history.UpsertInput{ID: session.ID, AudioLocalPath: &file})
	}

	transcript := providers.TranscriptionResult{Text: input.Transcript, DetectedLanguage: input.DetectedLanguage, Provider: "saved-transcript"}
	txProfile, txModel := providers.Profile{}, "saved-transcript"
	liveOK := false
	if input.Kind != recording.InputTranscript {
		inputRate := input.SampleRate
		if inputRate <= 0 {
			inputRate = sampleRate
		}
		var ok bool
		txProfile, txModel, ok, err = providers.SelectedProvider(config.Providers, providers.ServiceTranscription)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errors.New("Configure and select a default transcription model in Providers first")
		}

		txReq := providers.TranscriptionRequest{
			PCM:            input.PCM,
			SampleRate:     inputRate,
			DurationMs:     input.DurationMs,
			Language:       recognitionLanguage(config),
			Languages:      config.PreferredLanguages,
			Dictionary:     session.Dictionary,
			Mode:           string(input.Mode),
			ProviderPolish: input.Mode == recording.ModeVoiceTranscript && config.PolishLevel != "raw",
		}
		if session.Live != nil {
			select {
			case out := <-session.Live.Result():
				if out.Err == nil {
					transcript = providers.TranscriptionResult{Text: out.Transcript, DetectedLanguage: out.DetectedLanguage, Provider: out.Provider}
					liveOK = true
				}
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		if !liveOK {
			var err error
			transcript, err = providers.TranscribeProfile(ctx, txProfile, txModel, txReq, true)
			if err != nil {
				return nil, err
			}
		}

	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	asrPath := "batch"
	if liveOK {
		asrPath = "live"
	} else if session.Live != nil {
		asrPath = "batch-fallback"
	}
	asrKind := "final"
	if transcript.Text == "" {
		asrKind = "empty"
	}
	asr := &history.Asr{
		Kind:             asrKind,
		AsrText:          transcript.Text,
		DetectedLanguage: transcript.DetectedLanguage,
		ProviderID:       txProfile.ID,
		Model:            txModel,
		Path:             asrPath,
		ProviderPolish:   transcript.ProviderPolish,
	}

	if saved, ok := input.Asr.(*history.Asr); input.Kind == recording.InputTranscript && ok && saved != nil {
		asr = saved
	} else if input.Kind == recording.InputTranscript {
		asr.Path = "saved"
	}
	if historyEnabled && input.Kind != recording.InputTranscript {
		interim := transcript.Text
		if err := c.writeHistory(ctx, session, history.UpsertInput{
			ID:          session.ID,
			RefinedText: &interim,
			ModeMeta:    marshalMeta(history.Meta{Transcript: transcript.Text, DetectedLanguage: transcript.DetectedLanguage, Asr: asr}),
		}); err != nil {
			return nil, err
		}
	}

	if transcript.Text == "" {
		if historyEnabled {
			empty := ""
			_ = c.writeHistory(ctx, session, history.UpsertInput{
				ID:          session.ID,
				Status:      history.Str(history.StatusCompleted),
				RefinedText: &empty,
				DebugInfo:   &empty,
				ModeMeta:    marshalMeta(history.Meta{Transcript: "", DetectedLanguage: transcript.DetectedLanguage, Asr: asr}),
			})
		}
		return nil, nil
	}

	refined := transcript.Text
	refinement := &history.Refinement{Kind: "skipped"}
	rfProfile, rfModel, rfOK, rfErr := providers.SelectedProvider(config.Providers, providers.ServiceRefinement)
	if rfErr != nil {
		return nil, rfErr
	}
	if session.Practice != nil {
		target := session.Practice.Target
		role := "AXStaticText"
		if target.Kind == "rewrite" || target.Kind == "dictation" {
			role = "AXTextArea"
		}
		appContext = &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{Role: role, SelectedText: target.SelectedText, ValuePreview: target.SelectedText}}
		if name := map[string]string{"chat": "Chat", "email": "Email", "notes": "Notes", "tasks": "Tasks"}[target.Destination]; name != "" {
			appContext.FocusedApp = &providers.FocusedApp{AppName: name}
		}
	} else if !session.HistoryRetry && !session.RefinementRetry && contextValue == nil {
		appContext = appcontext.Capture(appcontext.Config{
			SendFocusedAppContext: config.SendFocusedAppContext,
			SendScreenContext:     config.SendScreenContext,
		})
	}

	if input.Kind == recording.InputTranscript && !rfOK {
		return nil, errors.New("Choose a default writing model in Providers before retrying refinement.")
	}
	askDelivery := "reply"
	var externalAction *webaction.Action
	var webMetadata *grounding.Metadata
	if input.Mode == recording.ModeAskAnything && session.Practice == nil {
		if !rfOK {
			return nil, errors.New("Ask anything and translation require an available language model provider")
		}
		answer, askErr := providers.AskAnything(ctx, rfProfile, rfModel, transcript.Text, appContext, config.WebSearch)
		if askErr != nil {
			return nil, askErr
		}
		refined, askDelivery = answer.Text, answer.Delivery
		externalAction = answer.ExternalAction
		webMetadata = answer.WebMetadata
		refinement = &history.Refinement{Kind: "completed", ProviderID: rfProfile.ID, Model: rfModel, PromptVersion: providers.AskRoutingPromptVersion, Changed: refined != transcript.Text}
	} else if input.Mode == recording.ModeTranslation || input.Mode == recording.ModeAskAnything {
		if !rfOK {
			return nil, errors.New("Ask anything and translation require an available language model provider")
		}
		target := config.TranslationTargetLanguage
		action := "question"
		if session.Practice != nil && session.Practice.Target.Kind == "rewrite" {
			action = "rewrite"
			if session.Practice.Target.SelectedText == "" {
				action = "write"
			}
		}
		refined, err = providers.VoiceAction(ctx, rfProfile, rfModel, string(input.Mode), transcript.Text, target, appContext, action)
		if err != nil {
			return nil, err
		}
		refinement = &history.Refinement{Kind: "completed", ProviderID: rfProfile.ID, Model: rfModel, Changed: refined != transcript.Text}
	} else if rfOK {
		refinement = &history.Refinement{Kind: "completed", ProviderID: rfProfile.ID, Model: rfModel}
		autoPunctuation := config.AutoPunctuation

		refineReq := providers.RefineRequest{
			Transcript:      transcript.Text,
			Mode:            string(input.Mode),
			Language:        transcript.DetectedLanguage,
			Languages:       config.PreferredLanguages,
			Dictionary:      session.Dictionary,
			Context:         appContext,
			Instructions:    config.CustomInstructions,
			PolishLevel:     config.PolishLevel,
			WritingStyle:    config.WritingStyle,
			AutoPunctuation: &autoPunctuation,
		}
		if text, refineErr := providers.Refine(ctx, rfProfile, rfModel, refineReq); refineErr == nil {
			refined = text
			refinement.Changed = refined != transcript.Text
		} else if ctx.Err() != nil || session.HistoryRefinement || session.RefinementRetry {
			return nil, refineErr
		} else {
			refinement.Kind = "fallback"
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var insertionOutcome *insertion.Outcome
	delivery := insertion.DeliveryCard
	if askDelivery == "external" && !session.HistoryRetry && session.Practice == nil {
		delivery = insertion.DeliveryExternal
	}
	addTrailingSpace := config.AddTrailingSpace
	if session.Practice == nil && input.Mode == recording.ModeAskAnything && askDelivery == "replace" && !session.HistoryRetry && c.insert != nil && refined != "" {
		outcome := c.insert.ReplaceText(refined, origin, func() bool { return ctx.Err() != nil })
		insertionOutcome = &outcome
		delivery = insertion.DeliveryFor(outcome)
	}
	if session.Practice == nil && input.Mode != recording.ModeAskAnything && !session.HistoryRetry && !session.RefinementRetry {
		learningEnabled := config.DictionaryLearning && c.learning != nil &&
			input.Mode == recording.ModeVoiceTranscript && asr.Kind == "final"
		var learningBefore *insertion.InputSnapshot
		if learningEnabled {
			learningBefore = c.learning.CaptureSnapshot()
		}
		// recordingMachine.ts passes !active(session) through insertText so
		// cancellation during an AX read also prevents dispatch/fallback.
		outcome := c.insert.InsertText(refined, insertion.InsertOptions{
			AddTrailingSpace: &addTrailingSpace,
			IsCancelled:      func() bool { return ctx.Err() != nil },
		})
		insertionOutcome = &outcome
		delivery = insertion.DeliveryFor(outcome)
		learnableInsert := outcome.OK || learningBefore != nil && learningBefore.TrackingHandle != 0 && outcome.Method == insertion.MethodNative && outcome.Verification == insertion.VerificationUnknown && (outcome.Error == "unreadable-input" || outcome.Error == "text-mismatch")
		if learnableInsert && learningBefore != nil && ctx.Err() == nil {
			var historyID *string
			if config.HistoryEnabled && c.history != nil {
				id := session.ID
				historyID = &id
			}
			c.learning.TrackInsertedDictation(learning.TrackInput{
				RequestID: session.AsrRequestID,
				HistoryID: historyID,
				Before:    *learningBefore,
				Inserted:  refined,
			})
		} else if discard, ok := c.learning.(interface {
			DiscardSnapshot(*insertion.InputSnapshot)
		}); ok {
			discard.DiscardSnapshot(learningBefore)
		}
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if session.HistoryRetry {
		if err := c.requireHistory(ctx, session.ID); err != nil {
			return nil, err
		}
	}
	selectedText := ""
	if appContext != nil && appContext.FocusedInput != nil && !appContext.FocusedInput.IsSecure {
		selectedText = appContext.FocusedInput.SelectedText
	}
	if historyEnabled {
		aiDelivery := string(delivery)
		if input.Mode == recording.ModeAskAnything {
			aiDelivery = askDelivery
		}
		finalMeta := history.Meta{
			Transcript:       transcript.Text,
			DetectedLanguage: transcript.DetectedLanguage,
			Asr:              asr,
			Refinement:       refinement,
			DeliveryTiming:   &history.DeliveryTiming{CompletedAt: time.Now().UnixMilli()},
			AIResult:         &history.AIResult{Text: refined, UserPrompt: transcript.Text, Delivery: aiDelivery, ExternalAction: externalAction, WebMetadata: webMetadata},
		}
		if input.Mode == recording.ModeAskAnything {
			finalMeta.SelectedText = selectedText
		}
		if insertionOutcome != nil {
			finalMeta.Insertion = &history.Insertion{
				Verification: string(insertionOutcome.Verification),
				Method:       string(insertionOutcome.Method),
				OK:           insertionOutcome.OK,
				Error:        insertionOutcome.Error,
				Diagnostics:  insertionOutcome.Diagnostics,
			}
		}
		contextJSON, _ := json.Marshal(appContext)
		var storedContext *string
		if !session.HistoryRefinement {
			storedContext = history.Str(string(contextJSON))
		}
		if err := c.writeHistory(ctx, session, history.UpsertInput{
			AudioContext: storedContext, ID: session.ID, Status: history.Str(history.StatusCompleted), RefinedText: &refined, ModeMeta: marshalMeta(finalMeta), DebugInfo: history.Str(""),
		}); err != nil {
			return nil, err
		}
	}

	return &recording.Result{
		Insertion:        insertionOutcome,
		DetectedLanguage: transcript.DetectedLanguage,
		Asr:              asr,
		WebMetadata:      webMetadata,
		ExternalAction:   externalAction,
		Practice:         session.Practice,
		RefinementKind:   refinement.Kind,
		ID:               session.ID,
		Transcript:       transcript.Text,
		SelectedText:     selectedText,
		Refined:          refined,
		Mode:             input.Mode,
		DurationMs:       input.DurationMs,
		Delivery:         string(delivery),
	}, nil
}

func marshalMeta(meta history.Meta) []byte {
	raw, err := json.Marshal(meta)
	if err != nil {
		return nil
	}
	return raw
}
