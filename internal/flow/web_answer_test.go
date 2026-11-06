package flow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

type groundingTransport func(*http.Request) (*http.Response, error)

func (f groundingTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGroundedFlowKeepsCardDeliveryAndHistorySources(t *testing.T) {
	oldTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = oldTransport }()
	searchCalls := 0
	http.DefaultTransport = groundingTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.firecrawl.dev" {
			return oldTransport.RoundTrip(r)
		}
		searchCalls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"success":true,"data":{"web":[{"url":"https://example.org/news","title":"公告","markdown":"新版本已发布。"}]}}`)), Header: http.Header{}}, nil
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []providers.ChatMessage `json:"messages"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		content := `{"delivery":"reply","refine_text":"","web_search":true}`
		if strings.Contains(body.Messages[0].Content, "retrieved pages as evidence") {
			content = `{"paragraphs":[{"text":"版本已发布。","sources":[1]}]}`
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": content}}}})
	}))
	defer server.Close()
	config := testConfig(server.URL, server.URL)
	config.HistoryEnabled = true
	config.WebSearch = websearch.Config{Enabled: true, Provider: "firecrawl", APIKey: "synthetic-key"}
	backend := &fakeInsertBackend{available: true}
	sink := &fakeHistorySink{}
	c := New(config, insertion.New(backend), sink)
	result, err := c.Process(context.Background(), &recording.Session{ID: "grounded"}, recording.Input{Kind: recording.InputTranscript, Transcript: "请查网页回答今天的版本公告", Mode: recording.ModeAskAnything, Context: &providers.ContextSnapshot{}, Config: config})
	if err != nil || result.Delivery != "card" || result.WebMetadata == nil || searchCalls != 1 || len(backend.clipboard) != 0 {
		t.Fatalf("flow result=%+v err=%v", result, err)
	}
	var meta history.Meta
	for _, update := range sink.upserts {
		if update.Status != nil && *update.Status == history.StatusCompleted {
			if err := json.Unmarshal(update.ModeMeta, &meta); err != nil {
				t.Fatal(err)
			}
		}
	}
	if meta.AIResult == nil || meta.AIResult.Delivery != "reply" || meta.AIResult.WebMetadata == nil || len(meta.AIResult.WebMetadata.Chunks) != 1 || meta.AIResult.WebMetadata.Chunks[0].Web.URI != "https://example.org/news" {
		t.Fatalf("history lost grounding: %+v", meta.AIResult)
	}
}
