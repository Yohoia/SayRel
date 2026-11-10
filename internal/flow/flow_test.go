package flow

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/learning"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

type fakeInsertBackend struct {
	available    bool
	clipboard    []string
	clipboardErr error
}

func (f *fakeInsertBackend) InputAvailable() bool                       { return f.available }
func (f *fakeInsertBackend) InsertText(string) int32                    { return 0 }
func (f *fakeInsertBackend) InsertRichText(string, string) int32        { return 0 }
func (f *fakeInsertBackend) DeleteBackward(int32) int32                 { return 0 }
func (f *fakeInsertBackend) SelectedText(int32) (string, error)         { return "", nil }
func (f *fakeInsertBackend) SelectedTextAccessibility() (string, error) { return "", nil }
func (f *fakeInsertBackend) CurrentInputState(int32) (string, error)    { return "", errors.New("none") }
func (f *fakeInsertBackend) ClipboardWriteText(text string) error {
	f.clipboard = append(f.clipboard, text)
	return f.clipboardErr
}

type fakeHistorySink struct {
	upserts []history.UpsertInput
}

func (f *fakeHistorySink) Upsert(_ context.Context, in history.UpsertInput) error {
	f.upserts = append(f.upserts, in)
	return nil
}

type fakeAudioSink struct {
	writes map[string][]byte
}

func (f *fakeAudioSink) WriteAudio(id string, ogg []byte) (string, error) {
	if f.writes == nil {
		f.writes = map[string][]byte{}
	}
	f.writes[id] = append([]byte(nil), ogg...)
	return "/tmp/" + id + ".ogg", nil
}

type fakeLearning struct {
	snapshot  *insertion.InputSnapshot
	captured  int
	discarded int
	tracked   []learning.TrackInput
}

func (f *fakeLearning) CaptureSnapshot() *insertion.InputSnapshot {
	f.captured++
	return f.snapshot
}

func (f *fakeLearning) DiscardSnapshot(*insertion.InputSnapshot) { f.discarded++ }

func (f *fakeLearning) TrackInsertedDictation(in learning.TrackInput) {
	f.tracked = append(f.tracked, in)
}

type verifiedBackend struct {
	inserted   []string
	gaveBefore bool
}

func (v *verifiedBackend) InputAvailable() bool { return true }
func (v *verifiedBackend) InsertText(text string) int32 {
	v.inserted = append(v.inserted, text)
	return 0
}
func (v *verifiedBackend) InsertRichText(string, string) int32        { return 0 }
func (v *verifiedBackend) DeleteBackward(int32) int32                 { return 0 }
func (v *verifiedBackend) SelectedText(int32) (string, error)         { return "", nil }
func (v *verifiedBackend) SelectedTextAccessibility() (string, error) { return "", nil }
func (v *verifiedBackend) ClipboardWriteText(string) error            { return nil }
func (v *verifiedBackend) CurrentInputState(int32) (string, error) {
	if !v.gaveBefore {
		v.gaveBefore = true
		return stateJSON("", 0), nil
	}
	return stateJSON("改好的文本 ", 6), nil
}

func stateJSON(value string, caret int) string {
	b, _ := json.Marshal(map[string]any{
		"targetId":        "t1",
		"hasFocus":        true,
		"secureInput":     false,
		"value":           value,
		"caretLocation":   caret,
		"selectionLength": 0,
		"hasMarkedText":   false,
	})
	return string(b)
}

func testConfig(qwenURL, deepseekURL string) Config {
	return Config{
		DictationMode:      recording.ModeVoiceTranscript,
		AutoDetectLanguage: true,
		PolishLevel:        "light",
		WritingStyle:       "neutral",
		AutoPunctuation:    true,
		AddTrailingSpace:   true,
		Providers: providers.ServiceProviders{
			Profiles: []providers.Profile{
				{ID: "qwen", PresetID: "asr-aliyun_qwen", Name: "Alibaba Cloud", Enabled: true, Endpoint: qwenURL, APIKey: "k", Models: []string{"qwen3-asr-flash"}, Service: providers.ServiceTranscription, Protocol: "qwen-asr"},
				{ID: "ds", PresetID: "llm-deepseek", Name: "DeepSeek", Enabled: true, Endpoint: deepseekURL, APIKey: "k", Models: []string{"deepseek-flash"}, Service: providers.ServiceRefinement, Protocol: "openai-chat"},
			},
			Transcription: &providers.Selection{ProviderID: "qwen", Model: "qwen3-asr-flash"},
			Refinement:    &providers.Selection{ProviderID: "ds", Model: "deepseek-flash"},
		},
	}
}

func TestProcessTranscribeRefineInsert(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"你好"},{"text":"世界"}],"annotations":[{"type":"audio_info","language":"zh"}]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer deepseek.Close()

	backend := &fakeInsertBackend{}
	c := New(testConfig(qwen.URL, deepseek.URL), insertion.New(backend))
	ctx := context.Background()
	session := &recording.Session{ID: "s1"}
	input := recording.Input{Kind: recording.InputAudio, PCM: []float32{0.1, -0.1, 0.2}, Mode: recording.ModeVoiceTranscript, DurationMs: 200}

	result, err := c.Process(ctx, session, input)
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if result == nil {
		t.Fatal("expected a result")
	}
	if result.Transcript != "你好世界" {
		t.Errorf("transcript = %q", result.Transcript)
	}
	if result.Refined != "改好的文本" {
		t.Errorf("refined = %q", result.Refined)
	}
	if len(backend.clipboard) != 1 || backend.clipboard[0] != "改好的文本 " {
		t.Errorf("clipboard = %v", backend.clipboard)
	}
}

// Cancellation can arrive while AX reads the insertion target, after the
// provider has already returned. SayRel passes active(session) to insertText.
type cancelAtInputBackend struct {
	verifiedBackend
	cancel          context.CancelFunc
	clipboardWrites int
}

func (b *cancelAtInputBackend) CurrentInputState(timeout int32) (string, error) {
	b.cancel()
	return b.verifiedBackend.CurrentInputState(timeout)
}

func (b *cancelAtInputBackend) ClipboardWriteText(string) error {
	b.clipboardWrites++
	return nil
}

func TestProcessCancellationDuringTargetReadDoesNotInsertOrComplete(t *testing.T) {
	asr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"测试"}]}}]}}`)
	}))
	defer asr.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	backend := &cancelAtInputBackend{cancel: cancel}
	config := testConfig(asr.URL, "")
	config.Providers.Refinement = nil
	config.HistoryEnabled = true
	sink := &fakeHistorySink{}
	controller := New(config, insertion.New(backend), sink)
	result, err := controller.Process(ctx, &recording.Session{ID: "cancel-before-insert"}, recording.Input{
		Kind: recording.InputAudio, PCM: []float32{.1}, Mode: recording.ModeVoiceTranscript,
	})
	if !errors.Is(err, context.Canceled) || result != nil {
		t.Fatalf("canceled flow returned result=%v, err=%v", result, err)
	}
	if len(backend.inserted) != 0 || backend.clipboardWrites != 0 {
		t.Fatalf("canceled flow inserted %q, clipboard writes=%d", backend.inserted, backend.clipboardWrites)
	}
	for _, row := range sink.upserts {
		if row.Status != nil && *row.Status == history.StatusCompleted {
			t.Fatal("canceled flow marked history completed")
		}
	}
}

func TestProcessEmptyTranscript(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"choices":[]}`)
	}))
	defer deepseek.Close()

	backend := &fakeInsertBackend{}
	c := New(testConfig(qwen.URL, deepseek.URL), insertion.New(backend))
	result, err := c.Process(context.Background(), &recording.Session{ID: "s1"}, recording.Input{Kind: recording.InputAudio, PCM: []float32{0.1}, Mode: recording.ModeVoiceTranscript})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if result != nil {
		t.Fatalf("expected nil result, got %+v", result)
	}
	if len(backend.clipboard) != 0 {
		t.Errorf("expected no insert, got %v", backend.clipboard)
	}
}

func TestProcessRefineFallback(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"原始文本"}]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer deepseek.Close()

	backend := &fakeInsertBackend{}
	c := New(testConfig(qwen.URL, deepseek.URL), insertion.New(backend))
	result, err := c.Process(context.Background(), &recording.Session{ID: "s1"}, recording.Input{Kind: recording.InputAudio, PCM: []float32{0.1}, Mode: recording.ModeVoiceTranscript})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if result.Refined != "原始文本" {
		t.Errorf("refined = %q, want fallback transcript", result.Refined)
	}
	if len(backend.clipboard) != 1 || backend.clipboard[0] != "原始文本 " {
		t.Errorf("clipboard = %v", backend.clipboard)
	}
}

func TestProcessWritesHistory(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"你好世界"}]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer deepseek.Close()

	cfg := testConfig(qwen.URL, deepseek.URL)
	cfg.HistoryEnabled = true
	sink := &fakeHistorySink{}
	c := New(cfg, insertion.New(&fakeInsertBackend{}), sink)
	result, err := c.Process(context.Background(), &recording.Session{ID: "s1"}, recording.Input{
		Kind: recording.InputAudio, PCM: []float32{0.1, -0.1}, Mode: recording.ModeVoiceTranscript, DurationMs: 150,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if result == nil || result.Refined != "改好的文本" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if len(sink.upserts) != 3 {
		t.Fatalf("upserts = %d, want 3 (processing, interim, completed)", len(sink.upserts))
	}
	first := sink.upserts[0]
	if first.Status == nil || *first.Status != history.StatusProcessing {
		t.Fatalf("first status = %v, want processing", first.Status)
	}
	last := sink.upserts[2]
	if last.Status == nil || *last.Status != history.StatusCompleted {
		t.Fatalf("last status = %v, want completed", last.Status)
	}
	var meta history.Meta
	if err := json.Unmarshal(last.ModeMeta, &meta); err != nil {
		t.Fatalf("unmarshal mode_meta: %v", err)
	}
	if meta.Transcript != "你好世界" {
		t.Errorf("meta transcript = %q", meta.Transcript)
	}
	if meta.Asr == nil || meta.Asr.Path != "batch" {
		t.Errorf("meta asr = %+v", meta.Asr)
	}
	if meta.Refinement == nil || meta.Refinement.Kind != "completed" || !meta.Refinement.Changed {
		t.Errorf("meta refinement = %+v", meta.Refinement)
	}
	if meta.Insertion == nil || meta.Insertion.OK || meta.Insertion.Method != "clipboard" {
		t.Errorf("meta insertion = %+v", meta.Insertion)
	}
	if meta.AIResult == nil || meta.AIResult.Text != "改好的文本" || meta.AIResult.Delivery != "clipboard" {
		t.Errorf("meta aiResult = %+v", meta.AIResult)
	}
}

func TestProcessSavesAudio(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"你好世界"}]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer deepseek.Close()

	cfg := testConfig(qwen.URL, deepseek.URL)
	cfg.HistoryEnabled = true
	cfg.SaveAudio = true
	sink := &fakeHistorySink{}
	audioSink := &fakeAudioSink{}
	c := NewWithAudio(cfg, insertion.New(&fakeInsertBackend{}), audioSink, sink)

	pcm := make([]float32, 16000)
	result, err := c.Process(context.Background(), &recording.Session{ID: "s1"}, recording.Input{
		Kind: recording.InputAudio, PCM: pcm, Mode: recording.ModeVoiceTranscript, DurationMs: 1000,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if result == nil {
		t.Fatal("expected a result")
	}
	if len(audioSink.writes) != 1 || audioSink.writes["s1"] == nil {
		t.Fatalf("audio writes = %d, want one for s1", len(audioSink.writes))
	}
	ogg := audioSink.writes["s1"]
	if len(ogg) < 4 || string(ogg[:4]) != "OggS" {
		t.Fatalf("saved audio does not start with OggS: %q", ogg[:4])
	}

	var savedPath string
	for _, in := range sink.upserts {
		if in.AudioLocalPath != nil {
			savedPath = *in.AudioLocalPath
		}
	}
	if savedPath != "/tmp/s1.ogg" {
		t.Fatalf("audio_local_path = %q, want /tmp/s1.ogg", savedPath)
	}
}

func TestProcessDoesNotSaveAudioWhenDisabled(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"你好世界"}]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer deepseek.Close()

	cfg := testConfig(qwen.URL, deepseek.URL)
	cfg.HistoryEnabled = true
	cfg.SaveAudio = false
	sink := &fakeHistorySink{}
	audioSink := &fakeAudioSink{}
	c := NewWithAudio(cfg, insertion.New(&fakeInsertBackend{}), audioSink, sink)

	_, err := c.Process(context.Background(), &recording.Session{ID: "s1"}, recording.Input{
		Kind: recording.InputAudio, PCM: []float32{0.1, -0.1}, Mode: recording.ModeVoiceTranscript, DurationMs: 100,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if len(audioSink.writes) != 0 {
		t.Fatalf("audio writes = %d, want none when saveAudio is disabled", len(audioSink.writes))
	}
	for _, in := range sink.upserts {
		if in.AudioLocalPath != nil {
			t.Fatalf("unexpected audio_local_path: %q", *in.AudioLocalPath)
		}
	}
}

func TestProcessTracksDictionaryLearning(t *testing.T) {
	qwen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"你好"},{"text":"世界"}],"annotations":[{"type":"audio_info","language":"zh"}]}}]}}`)
	}))
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer deepseek.Close()

	// Exercise the persisted setting bridge, not a directly enabled Config:
	// disconnecting ConfigFromSettings used to silently disable this chain.
	path := t.TempDir() + "/settings.json"
	store := settings.NewStore(path)
	prefs := store.Get()
	prefs.DictionaryModelLearning = true
	prefs.HistoryEnabled = false
	if err := store.Save(prefs); err != nil {
		t.Fatal(err)
	}
	loaded := settings.NewStore(path).Get()
	loaded.ServiceProviders = testConfig(qwen.URL, deepseek.URL).Providers
	cfg := ConfigFromSettings(loaded)
	learningSink := &fakeLearning{snapshot: &insertion.InputSnapshot{TargetID: "t1", HasFocus: true}}
	c := New(cfg, insertion.New(&verifiedBackend{}))
	c.SetLearning(learningSink)

	session := &recording.Session{ID: "s1", AsrRequestID: "ar1"}
	_, err := c.Process(context.Background(), session, recording.Input{
		Kind: recording.InputAudio, PCM: []float32{0.1}, Mode: recording.ModeVoiceTranscript, DurationMs: 100,
	})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if learningSink.captured != 1 {
		t.Fatalf("captured = %d, want 1", learningSink.captured)
	}
	if len(learningSink.tracked) != 1 {
		t.Fatalf("tracked = %d, want 1", len(learningSink.tracked))
	}
	tracked := learningSink.tracked[0]
	if tracked.RequestID != "ar1" || tracked.Inserted != "改好的文本" {
		t.Fatalf("tracked = %+v", tracked)
	}
	if tracked.HistoryID != nil {
		t.Fatalf("history id = %v, want nil when history disabled", tracked.HistoryID)
	}
	// A native paste may succeed in an editor that cannot expose a caret.
	// The retained learner must still get a chance to locate the inserted
	// passage; the paste result itself remains explicitly unverified.
	for _, handle := range []uint64{0, 9} {
		sink := &fakeLearning{snapshot: &insertion.InputSnapshot{TrackingHandle: handle, TargetID: "retained", CaretUnavailable: true}}
		ctl := New(cfg, insertion.New(&fakeInsertBackend{available: true}))
		ctl.SetLearning(sink)
		_, err := ctl.Process(context.Background(), &recording.Session{ID: "optional-caret", AsrRequestID: "retained"}, recording.Input{Kind: recording.InputAudio, PCM: []float32{.1}, Mode: recording.ModeVoiceTranscript, DurationMs: 100})
		if err != nil {
			t.Fatal(err)
		}
		if handle != 0 && len(sink.tracked) != 1 {
			t.Fatal("retained field was gated by insertion caret validation")
		}
		if handle == 0 && (len(sink.tracked) != 0 || sink.discarded != 1) {
			t.Fatal("unverified ordinary snapshot started learning or was not discarded")
		}
	}
	prefs.DictionaryModelLearning = false
	if err := store.Save(prefs); err != nil {
		t.Fatal(err)
	}
	c.SetConfigSource(func() Config {
		current := settings.NewStore(path).Get()
		current.ServiceProviders = cfg.Providers
		return ConfigFromSettings(current)
	})
	_, err = c.Process(context.Background(), &recording.Session{ID: "s2", AsrRequestID: "ar2"}, recording.Input{
		Kind: recording.InputAudio, PCM: []float32{0.1}, Mode: recording.ModeVoiceTranscript, DurationMs: 100,
	})
	if err != nil || learningSink.captured != 1 || len(learningSink.tracked) != 1 {
		t.Fatalf("disabled preference still started learning: captures=%d, tracks=%d, err=%v", learningSink.captured, len(learningSink.tracked), err)
	}
}

func TestStartIssue(t *testing.T) {
	c := New(Config{DictationMode: recording.ModeVoiceTranscript}, insertion.New(&fakeInsertBackend{}))
	issue := c.StartIssue(recording.ModeVoiceTranscript)
	if issue == nil || issue.Kind != recording.IssueProvider || issue.Message != "Choose a default transcription model in Providers before recording." {
		t.Fatalf("issue = %+v", issue)
	}
}

func TestDefaultConfig(t *testing.T) {
	empty := DefaultConfig("", "")
	if empty.Providers.Transcription != nil || empty.Providers.Refinement != nil {
		t.Fatalf("expected no selections without keys: %+v", empty.Providers)
	}
	cfg := DefaultConfig("qwen-key", "ds-key")
	if cfg.Providers.Transcription == nil || cfg.Providers.Transcription.Model != "qwen3-asr-flash" {
		t.Errorf("transcription selection = %+v", cfg.Providers.Transcription)
	}
	if cfg.Providers.Refinement == nil || cfg.Providers.Refinement.Model != "deepseek-flash" {
		t.Errorf("refinement selection = %+v", cfg.Providers.Refinement)
	}
}

func TestConfigFromSettings(t *testing.T) {
	s := settings.Defaults()
	s.DictationMode = recording.ModeTranslation
	s.AutoPunctuation = false
	s.ServiceProviders = providers.ServiceProviders{
		Profiles: []providers.Profile{{ID: "asr-aliyun_qwen", Enabled: true}},
	}

	got := ConfigFromSettings(s)
	if got.DictationMode != recording.ModeTranslation {
		t.Fatalf("DictationMode = %q", got.DictationMode)
	}
	if got.PolishLevel != "light" || got.WritingStyle != "neutral" || got.CustomInstructions != "" || got.AutoPunctuation {
		t.Fatalf("mapped settings = %+v", got)
	}
	if len(got.Providers.Profiles) != 1 || got.Providers.Profiles[0].ID != "asr-aliyun_qwen" {
		t.Fatalf("Providers = %+v", got.Providers)
	}
}

func qwenRealtimeServer(t *testing.T, transcript string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")
		ctx := context.Background()
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var msg map[string]any
			json.Unmarshal(data, &msg)
			switch msg["type"] {
			case "session.update":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.updated"}`))
			case "input_audio_buffer.append":
			case "input_audio_buffer.commit":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"conversation.item.input_audio_transcription.completed","item_id":"recording","transcript":"`+transcript+`"}`))
			case "session.finish":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.finished"}`))
				return
			}
		}
	}))
}

func liveConfig(qwenURL, deepseekURL string) Config {
	return Config{
		DictationMode:      recording.ModeVoiceTranscript,
		AutoDetectLanguage: true,
		PolishLevel:        "light",
		WritingStyle:       "neutral",
		AutoPunctuation:    true,
		AddTrailingSpace:   true,
		Providers: providers.ServiceProviders{
			Profiles: []providers.Profile{
				{ID: "qwen", PresetID: "asr-aliyun_qwen", Name: "Alibaba Cloud", Enabled: true, Endpoint: qwenURL, APIKey: "k", Models: []string{"qwen3-asr-flash-realtime"}, Service: providers.ServiceTranscription, Protocol: "qwen-asr"},
				{ID: "ds", PresetID: "llm-deepseek", Name: "DeepSeek", Enabled: true, Endpoint: deepseekURL, APIKey: "k", Models: []string{"deepseek-flash"}, Service: providers.ServiceRefinement, Protocol: "openai-chat"},
			},
			Transcription: &providers.Selection{ProviderID: "qwen", Model: "qwen3-asr-flash-realtime"},
			Refinement:    &providers.Selection{ProviderID: "ds", Model: "deepseek-flash"},
		},
	}
}

func TestProcessLiveTranscription(t *testing.T) {
	qwen := qwenRealtimeServer(t, "实时文本")
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer deepseek.Close()

	backend := &fakeInsertBackend{}
	c := New(liveConfig(qwen.URL, deepseek.URL), insertion.New(backend))
	session := &recording.Session{ID: "s1", Config: liveConfig(qwen.URL, deepseek.URL).Clone()}
	live := c.BeginLive(session)
	if live == nil {
		t.Fatal("expected a live session")
	}
	session.Live = live
	live.PushPCM([]float32{0.1, -0.1, 0.2, -0.2})
	live.Finish()

	result, err := c.Process(context.Background(), session, recording.Input{Kind: recording.InputAudio, PCM: []float32{0.1}, Mode: recording.ModeVoiceTranscript})
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if result == nil {
		t.Fatal("expected a result")
	}
	if result.Transcript != "实时文本" {
		t.Errorf("transcript = %q", result.Transcript)
	}
	if result.Refined != "改好的文本" {
		t.Errorf("refined = %q", result.Refined)
	}
}

func TestBeginLiveReturnsNilForBatchModel(t *testing.T) {
	qwen := qwenRealtimeServer(t, "ignored")
	defer qwen.Close()
	deepseek := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer deepseek.Close()

	cfg := liveConfig(qwen.URL, deepseek.URL)
	cfg.Providers.Profiles[0].Models = []string{"qwen3-asr-flash"}
	cfg.Providers.Transcription.Model = "qwen3-asr-flash"
	c := New(cfg, insertion.New(&fakeInsertBackend{}))
	session := &recording.Session{ID: "s1", Config: cfg.Clone()}
	if live := c.BeginLive(session); live != nil {
		t.Fatalf("expected nil live session for batch model, got %T", live)
	}
}

func TestNewSessionUsesLatestConfigurationAndKeepsItsSnapshot(t *testing.T) {
	current := testConfig("https://example.test/asr", "https://example.test/refine")
	c := New(current, insertion.New(&fakeInsertBackend{}))
	c.SetConfigSource(func() Config { return current })
	first := c.SnapshotConfig().(Config)
	current.Providers.Profiles[0].Models[0] = "changed-model"
	current.Providers.Transcription.Model = "changed-model"
	second := c.SnapshotConfig().(Config)
	if first.Providers.Profiles[0].Models[0] == "changed-model" || first.Providers.Transcription.Model == "changed-model" {
		t.Fatal("active snapshot changed")
	}
	if second.Providers.Transcription.Model != "changed-model" {
		t.Fatal("new snapshot missed saved provider")
	}
	current.Providers.Transcription = nil
	if c.StartIssue(recording.ModeVoiceTranscript) == nil {
		t.Fatal("removed default still used")
	}
}

func TestTranslationAndQuestionUseSelectedModelAndDelivery(t *testing.T) {
	for _, mode := range []recording.Mode{recording.ModeTranslation, recording.ModeAskAnything} {
		t.Run(string(mode), func(t *testing.T) {
			asr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"spoken words"}]}}]}}`)
			}))
			defer asr.Close()
			var messages []providers.ChatMessage
			llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Messages []providers.ChatMessage `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				messages = body.Messages
				content := "model answer"
				if mode == recording.ModeAskAnything {
					content = `{"delivery":"reply","refine_text":"model answer"}`
				}
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": content}}}})
			}))
			defer llm.Close()
			cfg := testConfig(asr.URL, llm.URL)
			cfg.TranslationTargetLanguage = "Japanese"
			cfg.HistoryEnabled = true
			backend := &fakeInsertBackend{}
			hist := &fakeHistorySink{}
			c := New(cfg, insertion.New(backend), hist)
			result, err := c.Process(context.Background(), &recording.Session{ID: "voice-action"}, recording.Input{Kind: recording.InputAudio, PCM: []float32{.1}, Mode: mode, Config: cfg})
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || result.Refined != "model answer" || len(messages) < 2 || messages[len(messages)-1].Content != "spoken words" {
				t.Fatalf("voice action result/request: %+v %+v", result, messages)
			}
			if mode == recording.ModeTranslation {
				if !strings.Contains(messages[0].Content, "Japanese") || len(backend.clipboard) != 1 {
					t.Fatal("translation did not use target/insert output")
				}
			} else if len(backend.clipboard) != 0 || result.Delivery != string(insertion.DeliveryCard) {
				t.Fatal("question did not use result card")
			}
			if len(hist.upserts) < 2 || hist.upserts[len(hist.upserts)-1].ModeMeta == nil || !strings.Contains(string(hist.upserts[len(hist.upserts)-1].ModeMeta), `"kind":"completed"`) {
				t.Fatal("voice action not recorded as completed")
			}
		})
	}
}
