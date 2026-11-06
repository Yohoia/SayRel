package flow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

func awaitRefinement(t *testing.T, ch <-chan recording.Completion) recording.Completion {
	t.Helper()
	if ch == nil {
		t.Fatal("missing completion")
	}
	select {
	case out := <-ch:
		return out
	case <-time.After(5 * time.Second):
		t.Fatal("refinement timed out")
		return recording.Completion{}
	}
}

func TestRefinementRetryUsesOriginalTextCurrentModelAndNoSecondInsertion(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "history-off", true: "history-on"}[enabled], func(t *testing.T) {
			var asr, writing atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "chat/completions") {
					asr.Add(1)
					_, _ = w.Write([]byte(`{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"原始转写🙂"}],"annotations":[{"type":"audio_info","language":"zh"}]}}]}}`))
					return
				}
				call := writing.Add(1)
				var body struct {
					Messages []providers.ChatMessage `json:"messages"`
				}
				json.NewDecoder(r.Body).Decode(&body)
				if call > 1 {
					if strings.Contains(body.Messages[1].Content, "private reference") || !strings.Contains(body.Messages[1].Content, "原始转写🙂") || !strings.Contains(body.Messages[0].Content, "current writing preference") {
						t.Error("retry lost original text, used stale writing settings or ignored privacy")
					}
				}
				if call < 3 {
					w.WriteHeader(503)
					return
				}
				_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"润写结果🙂"}}]}`))
			}))
			defer server.Close()
			config := testConfig(server.URL, server.URL)
			config.HistoryEnabled = enabled
			config.SaveAudio = false
			config.SendFocusedAppContext = true
			store := retryStore(t)
			backend := &fakeInsertBackend{}
			controller := New(config, insertion.New(backend), store)
			controller.SetConfigSource(func() Config { return config.Clone() })
			controller.captureContext = func(Config) *providers.ContextSnapshot {
				return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{SelectedText: "private reference"}}
			}
			machine := recording.New(controller, recording.Options{})
			defer machine.Cancel()
			id := machine.Start(recording.ModeVoiceTranscript, true)
			machine.MarkStreaming()
			machine.PushPCM([]float32{.1}, id)
			ch := machine.Finish()
			machine.MarkStopped(id)
			first := awaitRefinement(t, ch)
			if first.Err != nil || first.Result.RefinementKind != "fallback" || first.Result.Asr == nil || machine.State().Context.Issue == nil {
				t.Fatalf("initial fallback: %+v", first)
			}
			config.SendFocusedAppContext = false
			config.CustomInstructions = "current writing preference"
			config.PolishLevel = "strong"
			failed := awaitRefinement(t, machine.Dispatch(recording.Event{Type: recording.EventRetry}))
			if failed.Err == nil || !machine.State().Context.Issue.CanRetry {
				t.Fatal("retry failure lost recovery")
			}
			if enabled {
				row, _ := store.Get(context.Background(), id)
				if row.Status != history.StatusCompleted || row.RefinedText != "原始转写🙂" {
					t.Fatal("failed retry overwrote the successful original transcript")
				}
			}
			last := awaitRefinement(t, machine.Dispatch(recording.Event{Type: recording.EventRetry}))
			if last.Err != nil || last.Result.Delivery != "card" || last.Result.Refined != "润写结果🙂" || last.Result.ID != id || asr.Load() != 1 || len(backend.clipboard) != 1 {
				t.Fatalf("retry duplicated ASR/insertion or failed: %+v asr=%d copies=%d", last, asr.Load(), len(backend.clipboard))
			}
			rows, err := store.List(context.Background(), 100, 0)
			if err != nil {
				t.Fatal(err)
			}
			if enabled && (len(rows) != 1 || rows[0].RefinedText != "润写结果🙂") || !enabled && len(rows) != 0 {
				t.Fatal("refinement retry created unwanted history")
			}
		})
	}
}

func TestRetryContextAppliesCurrentPrivacyWithoutMutatingCapturedInput(t *testing.T) {
	c := New(Config{}, nil)
	old := testConfig("https://old-asr.example", "https://old-writing.example")
	old.SendFocusedAppContext = true
	old.SendScreenContext = true
	now := old.Clone()
	now.SendScreenContext = false
	now.CustomInstructions = "new preference"
	now.Providers.Profiles[1].Endpoint = "https://new-writing.example"
	reference := &providers.ContextSnapshot{VisibleText: "private screen", FocusedInput: &providers.FocusedInput{SelectedText: "selected"}}
	for _, refinementOnly := range []bool{false, true} {
		prepared, err := c.PrepareRetry(context.Background(), recording.Input{Config: old, Context: reference}, now, refinementOnly)
		if err != nil {
			t.Fatal(err)
		}
		snapshot := prepared.Context.(*providers.ContextSnapshot)
		merged := prepared.Config.(Config)
		if snapshot.VisibleText != "" || snapshot.FocusedInput.SelectedText != "selected" || reference.VisibleText != "private screen" {
			t.Fatal("privacy was ignored or original capture mutated")
		}
		if refinementOnly && merged.CustomInstructions != "new preference" || !refinementOnly && merged.CustomInstructions != "" {
			t.Fatal("retry used the wrong writing snapshot")
		}
	}
}
