package flow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

func TestPracticeProcessesWithoutInsertionHistoryOrAudio(t *testing.T) {
	for _, kind := range []string{"dictation", "translation", "rewrite", "question"} {
		t.Run(kind, func(t *testing.T) {
			var requestText string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "chat/completions") {
					raw, _ := io.ReadAll(r.Body)
					requestText = string(raw)
					io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"练习结果"}}]}`)
				} else {
					io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"请润写选中文字"}]}}]}}`)
				}
			}))
			defer server.Close()
			config := testConfig(server.URL, server.URL)
			config.HistoryEnabled, config.SaveAudio, config.DictionaryLearning = true, true, true
			config.SendFocusedAppContext, config.SendScreenContext = true, true
			config.TranslationTargetLanguage = "en"
			backend := &fakeInsertBackend{}
			historySink, audioSink, learner := &fakeHistorySink{}, &fakeAudioSink{}, &fakeLearning{}
			c := NewWithAudio(config, insertion.New(backend), audioSink, historySink)
			c.SetLearning(learner)
			mode := recording.ModeVoiceTranscript
			if kind == "translation" {
				mode = recording.ModeTranslation
			}
			if kind == "rewrite" || kind == "question" {
				mode = recording.ModeAskAnything
			}
			target := recording.PracticeTarget{ID: kind, Kind: kind, Mode: mode, SelectedText: "仅属于练习的文字🙂", Destination: "email"}
			session := &recording.Session{ID: "practice", Practice: &recording.OwnedPracticeTarget{OwnerID: 1, Target: target}}
			result, err := c.Process(context.Background(), session, recording.Input{Kind: recording.InputAudio, Mode: mode, PCM: []float32{.1, -.1}, Config: config})
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || result.Refined != "练习结果" || result.Practice.Target.ID != kind || result.RefinementKind != "completed" {
				t.Fatalf("missing routed practice result: %+v", result)
			}
			if len(backend.clipboard) > 0 || len(historySink.upserts) > 0 || len(audioSink.writes) > 0 || learner.captured > 0 || len(learner.tracked) > 0 {
				t.Fatal("practice escaped to insertion, storage or learning")
			}
			if kind == "rewrite" && !strings.Contains(requestText, "Rewrite the selected text according") {
				t.Fatal("rewrite practice used the question prompt")
			}
			if kind == "rewrite" || kind == "question" {
				var body map[string]any
				if json.Unmarshal([]byte(requestText), &body) != nil {
					t.Fatal("invalid model request")
				}
				if !strings.Contains(requestText, "仅属于练习的文字") {
					t.Fatal("practice context missing")
				}
			}
		})
	}
}

func TestDictationPracticeRequiresWritingModel(t *testing.T) {
	config := testConfig("http://localhost", "http://localhost")
	config.Providers.Refinement = nil
	c := New(config, nil)
	if c.StartIssue(recording.ModeVoiceTranscript) != nil {
		t.Fatal("ordinary dictation should allow no writing model")
	}
	if issue := c.StartPracticeIssue(recording.ModeVoiceTranscript, config); issue == nil || issue.Service != recording.IssueServiceRefinement {
		t.Fatal("dictation practice must require refinement")
	}
}

func TestPracticeSnapshotDisablesPersistenceWithoutChangingSettings(t *testing.T) {
	config := testConfig("http://localhost", "http://localhost")
	config.HistoryEnabled, config.SaveAudio, config.DictionaryLearning = true, true, true
	c := New(config, nil)
	snapshot := c.PracticeConfig(c.SnapshotConfig()).(Config)
	if snapshot.HistoryEnabled || snapshot.SaveAudio || snapshot.DictionaryLearning {
		t.Fatal("practice snapshot retained persistence")
	}
	current := c.SnapshotConfig().(Config)
	if !current.HistoryEnabled || !current.SaveAudio || !current.DictionaryLearning {
		t.Fatal("practice changed ordinary recording preferences")
	}
}

func TestFailedAndCancelledPracticeDoesNotPersist(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "transcription unavailable", http.StatusBadRequest)
	}))
	defer server.Close()
	for _, cancelled := range []bool{false, true} {
		config := testConfig(server.URL, server.URL)
		config.HistoryEnabled, config.SaveAudio, config.DictionaryLearning = true, true, true
		backend := &fakeInsertBackend{}
		historySink, audioSink := &fakeHistorySink{}, &fakeAudioSink{}
		c := NewWithAudio(config, insertion.New(backend), audioSink, historySink)
		target := recording.PracticeTarget{ID: "failed", Kind: "dictation", Mode: recording.ModeVoiceTranscript}
		session := &recording.Session{ID: "practice", Practice: &recording.OwnedPracticeTarget{OwnerID: 1, Target: target}}
		ctx, cancel := context.WithCancel(context.Background())
		if cancelled {
			cancel()
		}
		result, err := c.Process(ctx, session, recording.Input{Kind: recording.InputAudio, Mode: target.Mode, PCM: []float32{.1, -.1}, Config: config})
		cancel()
		if err == nil || result != nil {
			t.Fatal("failed practice was accepted")
		}
		if len(backend.clipboard) != 0 || len(historySink.upserts) != 0 || len(audioSink.writes) != 0 {
			t.Fatal("failed practice escaped to insertion or persistence")
		}
	}
}
