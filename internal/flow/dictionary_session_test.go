package flow

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

func TestManualDictionaryIsFrozenAndSentToASRAndWriting(t *testing.T) {
	store := retryStore(t)
	entry, err := store.AddDictionary(context.Background(), "OriginalBrand", "manual", nil)
	if err != nil {
		t.Fatal(err)
	}
	var asr, writing atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		call := int32(0)
		if strings.HasSuffix(r.URL.Path, "chat/completions") {
			call = writing.Add(1)
		} else {
			call = asr.Add(1)
		}
		want, unexpected := "OriginalBrand", "UpdatedBrand"
		if call > 1 {
			want, unexpected = "UpdatedBrand", "OriginalBrand"
		}
		if !strings.Contains(string(raw), want) || strings.Contains(string(raw), unexpected) {
			t.Errorf("request %d did not use the session's frozen dictionary", call)
		}
		if strings.HasSuffix(r.URL.Path, "chat/completions") {
			_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"结果"}}]}`))
		} else {
			_, _ = w.Write([]byte(`{"text":"转写","language":"zh"}`))
		}
	}))
	defer server.Close()
	config := testConfig(server.URL, server.URL)
	config.HistoryEnabled = false
	config.Providers.Profiles[0].Protocol = "openai-transcription"
	config.Providers.Profiles[0].PresetID = "asr-openai"
	config.Providers.Profiles[0].Models = []string{"whisper-1"}
	config.Providers.Transcription.Model = "whisper-1"
	controller := New(config, insertion.New(&fakeInsertBackend{}), store)
	m := recording.New(controller, recording.Options{})
	defer m.Cancel()
	for i := range 2 {
		id := m.Start(recording.ModeVoiceTranscript, true)
		m.MarkStreaming()
		if i == 0 {
			if _, err := store.UpdateDictionary(context.Background(), entry.ID, "UpdatedBrand"); err != nil {
				t.Fatal(err)
			}
		}
		m.PushPCM([]float32{.1}, id)
		ch := m.Finish()
		m.MarkStopped(id)
		if out := awaitRefinement(t, ch); out.Err != nil {
			t.Fatal(out.Err)
		}
	}
	if asr.Load() != 2 || writing.Load() != 2 {
		t.Fatal("dictionary test did not cover both ASR and writing")
	}
}

type failedDictionarySink struct{ fakeHistorySink }

func (*failedDictionarySink) ListDictionary(context.Context) ([]history.DictionaryEntry, error) {
	return nil, errors.New("synthetic database failure")
}

func TestDictionaryReadFailureStopsBeforeRecording(t *testing.T) {
	controller := New(testConfig("https://asr.example", "https://writing.example"), nil, &failedDictionarySink{})
	m := recording.New(controller, recording.Options{})
	defer m.Cancel()
	if id := m.Start(recording.ModeVoiceTranscript, true); id != "" {
		t.Fatal("recording started with an unreadable dictionary")
	}
	state := m.State()
	if state.Phase != recording.PhaseError || state.Context.Issue == nil || state.Context.Issue.Kind != recording.IssueProcessing || state.Context.Issue.Message != "Could not read your dictionary. Please try again." {
		t.Fatal("dictionary failure was silently ignored")
	}
}
