package flow

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

// Exercise the real provider failure and SQLite write path: new sessions,
// just like history retries, must leave processing when their request ends.
func TestNewSessionFailureFinalizesHistory(t *testing.T) {
	for _, scenario := range []string{"asr-failed", "ask-failed", "cancelled", "deleted", "history-disabled"} {
		t.Run(scenario, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			store, err := history.Open(context.Background(), ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer store.Close()
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if scenario == "cancelled" {
					cancel()
				}
				if scenario == "deleted" {
					if err := store.Delete(context.Background(), "failed-session"); err != nil {
						t.Error(err)
					}
				}
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":{"message":"synthetic provider failure"}}`))
			}))
			defer server.Close()
			config := testConfig(server.URL, server.URL)
			config.HistoryEnabled = scenario != "history-disabled"
			config.SaveAudio = false
			controller := New(config, nil, store)
			input := recording.Input{Kind: recording.InputTranscript, Mode: recording.ModeAskAnything, Transcript: "公开测试问题", Context: &providers.ContextSnapshot{}, Config: config}
			if scenario == "asr-failed" {
				input.Kind = recording.InputAudio
				input.PCM = []float32{.1}
			}
			_, err = controller.Process(ctx, &recording.Session{ID: "failed-session"}, input)
			if err == nil {
				t.Fatal("fixture did not fail")
			}
			row, err := store.Get(context.Background(), "failed-session")
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "deleted" || scenario == "history-disabled" {
				if row != nil {
					t.Fatal("failure created/recreated a deleted or disabled history record")
				}
				return
			}
			want := history.StatusFailed
			if scenario == "cancelled" {
				want = history.StatusCancelled
			}
			if row == nil || row.Status != want {
				t.Fatalf("history status=%v, want %s", row, want)
			}
		})
	}
}
