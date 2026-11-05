package flow

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/audio"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

func retryStore(t *testing.T) *history.Store {
	t.Helper()
	s, err := history.Open(context.Background(), filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}
func savedRow(t *testing.T, s *history.Store, meta history.Meta, audioPath string) *history.Record {
	t.Helper()
	raw, _ := json.Marshal(meta)
	if err := s.Upsert(context.Background(), history.UpsertInput{ID: "saved", Status: history.Str(history.StatusCompleted), Mode: history.Str("voice_transcript"), RefinedText: history.Str("previous writing"), ModeMeta: raw, AudioLocalPath: &audioPath}); err != nil {
		t.Fatal(err)
	}
	r, _ := s.Get(context.Background(), "saved")
	return r
}
func retryCompletion(t *testing.T, m *recording.Machine, refine bool) recording.Completion {
	t.Helper()
	ch, err := m.RetryHistory("saved", refine)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case out := <-ch:
		return out
	case <-time.After(5 * time.Second):
		m.Cancel()
		t.Fatal("history retry timed out")
		return recording.Completion{}
	}
}

func TestHistoryRefinementUsesSavedTranscriptWithoutASROrInsertion(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		t.Run(map[bool]string{false: "fallback", true: "explicit"}[explicit], func(t *testing.T) {
			s := retryStore(t)
			before := savedRow(t, s, history.Meta{Transcript: "saved raw", Asr: &history.Asr{Kind: "final", ProviderID: "original-asr", Path: "live"}, Refinement: &history.Refinement{Kind: "fallback"}}, "")
			var calls atomic.Int32
			rf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				raw, _ := io.ReadAll(r.Body)
				if !bytes.Contains(raw, []byte("saved raw")) {
					t.Error("saved transcript not sent")
				}
				io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"new writing"}}]}`)
			}))
			defer rf.Close()
			cfg := testConfig("", rf.URL)
			cfg.Providers.Transcription = nil
			cfg.HistoryEnabled = false
			backend := &fakeInsertBackend{}
			c := New(cfg, insertion.New(backend), s)
			m := recording.New(c, recording.Options{})
			defer m.Cancel()
			out := retryCompletion(t, m, explicit)
			if out.Err != nil || out.Result == nil || out.Result.Refined != "new writing" || out.Result.Delivery != "card" {
				t.Fatalf("result=%+v", out)
			}
			after, _ := s.Get(context.Background(), "saved")
			var meta history.Meta
			json.Unmarshal(after.ModeMeta, &meta)
			if calls.Load() != 1 || len(backend.clipboard) != 0 || after.CreatedAt != before.CreatedAt || meta.Asr.ProviderID != "original-asr" || meta.Asr.Path != "live" || meta.Insertion != nil {
				t.Fatalf("retry changed identity or inserted: %+v", meta)
			}
		})
	}
}

func TestHistoryExplicitRefinementFailurePreservesPreviousResult(t *testing.T) {
	s := retryStore(t)
	before := savedRow(t, s, history.Meta{Transcript: "raw", Refinement: &history.Refinement{Kind: "completed"}}, "")
	rf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "fixture failure", 500) }))
	defer rf.Close()
	c := New(testConfig("", rf.URL), insertion.New(&fakeInsertBackend{}), s)
	m := recording.New(c, recording.Options{})
	defer m.Cancel()
	if out := retryCompletion(t, m, true); out.Err == nil {
		t.Fatal("refinement failure was hidden")
	}
	after, _ := s.Get(context.Background(), "saved")
	if after.RefinedText != before.RefinedText || after.Status != before.Status || !bytes.Equal(after.ModeMeta, before.ModeMeta) {
		t.Fatal("failed refinement overwrote prior result")
	}
}

func TestHistoryAudioRetryKeepsOriginalFileAndUsesSavedPrivacyContext(t *testing.T) {
	s := retryStore(t)
	ogg, err := audio.EncodeOpus(make([]float32, 1600), 16000, 1, 32000)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "saved.ogg")
	os.WriteFile(file, ogg, 0600)
	before := savedRow(t, s, history.Meta{}, file)
	s.Upsert(context.Background(), history.UpsertInput{ID: "saved", AudioContext: history.Str(`{"focusedApp":{"appName":"saved-app"},"visibleText":"private-screen"}`)})
	var asrCalls atomic.Int32
	asr := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asrCalls.Add(1)
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"new raw"}]}}]}}`)
	}))
	defer asr.Close()
	rf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), "saved-app") || strings.Contains(string(raw), "private-screen") {
			t.Error("saved context/privacy switches not honored")
		}
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"new writing"}}]}`)
	}))
	defer rf.Close()
	cfg := testConfig(asr.URL, rf.URL)
	cfg.SaveAudio = true
	cfg.SendFocusedAppContext = true
	cfg.SendScreenContext = false
	sink := &fakeAudioSink{}
	backend := &fakeInsertBackend{}
	c := NewWithAudio(cfg, insertion.New(backend), sink, s)
	m := recording.New(c, recording.Options{})
	defer m.Cancel()
	if out := retryCompletion(t, m, false); out.Err != nil {
		t.Fatal(out.Err)
	}
	after, _ := s.Get(context.Background(), "saved")
	rows, _ := s.List(context.Background(), 100, 0)
	raw, _ := os.ReadFile(file)
	if after.RefinedText != "new writing" || asrCalls.Load() != 1 || len(rows) != 1 || after.CreatedAt != before.CreatedAt || !bytes.Equal(raw, ogg) || len(sink.writes) != 0 || len(backend.clipboard) != 0 {
		t.Fatal("audio retry replaced the source, duplicated history or inserted")
	}
}

func TestHistoryRetryDoesNotResurrectDeletedRecord(t *testing.T) {
	s := retryStore(t)
	savedRow(t, s, history.Meta{Transcript: "raw"}, "")
	entered, release := make(chan struct{}), make(chan struct{})
	rf := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"new"}}]}`)
	}))
	defer rf.Close()
	c := New(testConfig("", rf.URL), insertion.New(&fakeInsertBackend{}), s)
	m := recording.New(c, recording.Options{})
	defer m.Cancel()
	ch, err := m.RetryHistory("saved", true)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		close(release)
		t.Fatal("request never started")
	}
	s.Delete(context.Background(), "saved")
	close(release)
	select {
	case out := <-ch:
		if out.Err == nil {
			t.Fatal("deleted record returned success")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("request never finished")
	}
	row, _ := s.Get(context.Background(), "saved")
	if row != nil {
		t.Fatal("deleted record recreated")
	}
}
