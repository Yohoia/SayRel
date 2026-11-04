package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestTestProviderRefinement(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"OK"}}]}`)
	}))
	defer server.Close()

	p := Profile{
		ID: "ds", Service: ServiceRefinement, Protocol: "openai-chat",
		Endpoint: server.URL, Models: []string{"deepseek-flash"},
	}
	result := TestProvider(context.Background(), p, "deepseek-flash")
	if !result.OK {
		t.Fatalf("OK = false, message = %q", result.Message)
	}
	if result.LatencyMs < 0 {
		t.Errorf("latency = %d", result.LatencyMs)
	}
}

func TestTestProviderTranscription(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"hi"}],"annotations":[{"type":"audio_info","language":"en"}]}}]}}`)
	}))
	defer server.Close()

	p := Profile{
		ID: "qwen", Service: ServiceTranscription, Protocol: "qwen-asr",
		Endpoint: server.URL, Models: []string{"qwen3-asr-flash"},
	}
	result := TestProvider(context.Background(), p, "qwen3-asr-flash")
	if !result.OK {
		t.Fatalf("OK = false, message = %q", result.Message)
	}
}

func TestTestProviderMissingModel(t *testing.T) {
	p := Profile{ID: "ds", Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: "http://example.invalid", Models: []string{"other"}}
	result := TestProvider(context.Background(), p, "deepseek-flash")
	if result.OK {
		t.Fatal("expected missing model to fail")
	}
}

func TestListProviderModels(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path = %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer key" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"id":"b"},{"id":"a"},{"id":"b"}]}`)
	}))
	defer server.Close()

	p := Profile{
		ID: "ds", Service: ServiceRefinement, Protocol: "openai-chat",
		Endpoint: server.URL + "/v1", APIKey: "key",
	}
	got, err := ListProviderModels(context.Background(), p)
	if err != nil {
		t.Fatalf("ListProviderModels: %v", err)
	}
	if want := []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("models = %v, want %v", got, want)
	}
}

func TestListProviderModelsTranscriptionUsesConfigured(t *testing.T) {
	p := Profile{ID: "qwen", Service: ServiceTranscription, Protocol: "qwen-asr", Models: []string{"qwen3-asr-flash"}}
	got, err := ListProviderModels(context.Background(), p)
	if err != nil {
		t.Fatalf("ListProviderModels: %v", err)
	}
	if !reflect.DeepEqual(got, []string{"qwen3-asr-flash"}) {
		t.Errorf("models = %v", got)
	}
}
