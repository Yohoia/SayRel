package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func strptr(s string) *string { return &s }

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEndpointURL(t *testing.T) {
	tests := []struct {
		base    string
		suffix  string
		want    string
		wantErr bool
	}{
		{"https://api.openai.com/v1", "/chat/completions", "https://api.openai.com/v1/chat/completions", false},
		{"https://api.openai.com/v1/", "/chat/completions", "https://api.openai.com/v1/chat/completions", false},
		{"https://api.openai.com/v1/chat/completions", "/chat/completions", "https://api.openai.com/v1/chat/completions", false},
		{"https://api.openai.com/v1/audio/transcriptions", "/chat/completions", "https://api.openai.com/v1/audio/transcriptions", false},
		{"https://api.openai.com/v1/models/gemini-2.0-flash:generateContent", "/chat/completions", "https://api.openai.com/v1/models/gemini-2.0-flash:generateContent", false},
		{"ftp://api.openai.com/v1", "/chat/completions", "", true},
		{"https://user:pass@api.openai.com/v1", "/chat/completions", "", true},
	}
	for _, tt := range tests {
		got, err := endpointURL(tt.base, tt.suffix)
		if tt.wantErr {
			if err == nil {
				t.Errorf("endpointURL(%q) expected error", tt.base)
			}
			continue
		}
		if err != nil {
			t.Errorf("endpointURL(%q) error: %v", tt.base, err)
			continue
		}
		if got != tt.want {
			t.Errorf("endpointURL(%q) = %q, want %q", tt.base, got, tt.want)
		}
	}
}

func TestQwenAsrRoute(t *testing.T) {
	tests := map[string]string{
		"qwen-audio-2.5-asr-flash-message":     "message",
		"qwen-audio-2.5-asr-flash-streaming":   "streaming",
		"qwen-audio-2.5-asr-flash":             "batch",
		"fun-asr-flash":                        "batch",
		"fun-asr-2.5":                          "task",
		"qwen3-asr-flash":                      "realtime",
		"qwen-audio-2.5-asr-flash-realtime":    "realtime",
		"qwen-audio-2.5-asr-flash-message-abc": "batch",
	}
	for model, want := range tests {
		if got := QwenAsrRoute(model); got != want {
			t.Errorf("QwenAsrRoute(%q) = %q, want %q", model, got, want)
		}
	}
}

func TestQwenBatchURL(t *testing.T) {
	generation := "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	tests := []struct{ endpoint, want string }{
		{"https://dashscope.aliyuncs.com", generation},
		{"https://dashscope.aliyuncs.com/api-ws/v1/inference", generation},
		{"https://dashscope.aliyuncs.com/api-ws/v1/realtime", generation},
		{"https://dashscope.aliyuncs.com/api/v1/", generation},
		{"https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation?model=old", generation},
	}
	for _, tt := range tests {
		got, err := qwenBatchURL(tt.endpoint)
		if err != nil {
			t.Errorf("qwenBatchURL(%q) error: %v", tt.endpoint, err)
			continue
		}
		if got != tt.want {
			t.Errorf("qwenBatchURL(%q) = %q, want %q", tt.endpoint, got, tt.want)
		}
	}
}

func TestFunFlashURL(t *testing.T) {
	generation := "https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation"
	tests := []struct{ endpoint, want string }{
		{"https://dashscope.aliyuncs.com", generation},
		{"https://dashscope.aliyuncs.com/api-ws/v1/inference", generation},
		{"https://dashscope.aliyuncs.com/api/v1/", "https://dashscope.aliyuncs.com/api/v1/"},
		{"https://dashscope.aliyuncs.com/api/v1/services/aigc/multimodal-generation/generation?model=old", generation},
	}
	for _, tt := range tests {
		got, err := funFlashURL(tt.endpoint)
		if err != nil {
			t.Errorf("funFlashURL(%q) error: %v", tt.endpoint, err)
			continue
		}
		if got != tt.want {
			t.Errorf("funFlashURL(%q) = %q, want %q", tt.endpoint, got, tt.want)
		}
	}
}

func TestResponseJSON(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `{"text":"hi"}`)
	}))
	defer ok.Close()
	resp, err := http.Get(ok.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, err := responseJSON(resp)
	if err != nil {
		t.Fatalf("responseJSON success: %v", err)
	}
	if string(body) != `{"text":"hi"}` {
		t.Fatalf("body = %q", body)
	}

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer bad.Close()
	resp, err = http.Get(bad.URL)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := responseJSON(resp); err == nil {
		t.Fatal("responseJSON expected error for non-2xx")
	}
}

func TestQwenBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-DashScope-SSE"); got != "disable" {
			t.Errorf("X-DashScope-SSE = %q", got)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer key-123" {
			t.Errorf("Authorization = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body["model"] != "qwen3-asr-flash" {
			t.Errorf("model = %v", body["model"])
		}
		params := body["parameters"].(map[string]any)
		asr := params["asr_options"].(map[string]any)
		if asr["enable_itn"] != false {
			t.Errorf("enable_itn = %v", asr["enable_itn"])
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"choices":[{"finish_reason":"stop","message":{"content":[{"text":"你好"},{"text":"世界"}],"annotations":[{"type":"audio_info","language":"zh"}]}}]}}`)
	}))
	defer server.Close()

	p := Profile{ID: "qwen", Protocol: "qwen-asr", Endpoint: server.URL, APIKey: "key-123"}
	text, lang, err := qwenBatch(context.Background(), p, "qwen3-asr-flash", TranscriptionRequest{}, []byte{0, 0, 0, 0})
	if err != nil {
		t.Fatalf("qwenBatch: %v", err)
	}
	if text != "你好世界" {
		t.Errorf("text = %q", text)
	}
	if lang == nil || *lang != "zh" {
		t.Errorf("lang = %v", lang)
	}
}

func TestFunFlash(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"output":{"output":{"sentence":{"text":"嵌套结果"}}}}`)
	}))
	defer server.Close()

	p := Profile{ID: "fun", Protocol: "qwen-asr", Endpoint: server.URL}
	req := TranscriptionRequest{PCM: []float32{0, 0.5, -0.5}, SampleRate: 16000}
	text, err := funFlash(context.Background(), p, "fun-asr-flash", req)
	if err != nil {
		t.Fatalf("funFlash: %v", err)
	}
	if text != "嵌套结果" {
		t.Errorf("text = %q", text)
	}
}

func TestCompleteChat(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"改好的文本"}}]}`)
	}))
	defer server.Close()

	p := Profile{ID: "llm", Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: server.URL}
	text, err := CompleteChat(context.Background(), p, "gpt-4o-mini", []ChatMessage{{Role: "user", Content: "hi"}}, "general")
	if err != nil {
		t.Fatalf("CompleteChat: %v", err)
	}
	if text != "改好的文本" {
		t.Errorf("text = %q", text)
	}
}

func TestCompleteChatDeepSeekThinking(t *testing.T) {
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"ok"}}]}`)
	}))
	defer server.Close()
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	oldTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		u := *r.URL
		u.Scheme = "http"
		u.Host = target.Host
		clone := r.Clone(r.Context())
		clone.URL = &u
		clone.RequestURI = ""
		return http.DefaultTransport.RoundTrip(clone)
	})
	defer func() { http.DefaultClient.Transport = oldTransport }()

	p := Profile{ID: "ds", Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: "https://api.deepseek.com/v1", APIKey: "k"}
	_, err = CompleteChat(context.Background(), p, "deepseek-flash", []ChatMessage{{Role: "user", Content: "hi"}}, "dictation")
	if err != nil {
		t.Fatalf("CompleteChat: %v", err)
	}
	thinking, ok := captured["thinking"].(map[string]any)
	if !ok {
		t.Fatalf("thinking not present: %v", captured)
	}
	if thinking["type"] != "enabled" {
		t.Errorf("thinking.type = %v", thinking["type"])
	}
	if captured["reasoning_effort"] != "low" {
		t.Errorf("reasoning_effort = %v", captured["reasoning_effort"])
	}
}

func TestBuildRefinementPrompts(t *testing.T) {
	req := RefineRequest{
		Transcript:   "你好",
		Mode:         "voice_transcript",
		Language:     "zh-CN",
		Languages:    []string{"zh-CN"},
		Dictionary:   []string{"SayRel"},
		PolishLevel:  "strong",
		WritingStyle: "concise",
		Instructions: "不要加表情",
	}
	system := buildRefinementSystemPrompt(req)
	for _, want := range []string{
		"You edit dictated text",
		"STRONG",
		"不要加表情",
	} {
		if !strings.Contains(system, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}
	user := buildRefinementUserPrompt(req)
	var obj map[string]any
	if err := json.Unmarshal([]byte(user), &obj); err != nil {
		t.Fatalf("user prompt not JSON: %v", err)
	}
	if obj["transcript"] != "你好" {
		t.Errorf("transcript = %v", obj["transcript"])
	}
	if _, ok := obj["preferred_spellings"]; !ok {
		t.Error("missing preferred_spellings")
	}
}

func TestSupportsDeepSeekThinking(t *testing.T) {
	if !supportsDeepSeekThinking(Profile{Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: "https://api.deepseek.com/v1"}, "deepseek-flash") {
		t.Error("expected deepseek thinking support")
	}
	if supportsDeepSeekThinking(Profile{Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: "https://example.com/v1"}, "deepseek-flash") {
		t.Error("unexpected deepseek thinking on other host")
	}
	if supportsDeepSeekThinking(Profile{Service: ServiceTranscription, Protocol: "openai-chat", Endpoint: "https://api.deepseek.com/v1"}, "deepseek-flash") {
		t.Error("transcription must not support deepseek thinking")
	}
}

func TestPCM16AndWAV(t *testing.T) {
	pcm := []float32{0, 0.5, -0.5, 1.0, -1.0}
	data := pcm16(pcm)
	if len(data) != 10 {
		t.Fatalf("pcm16 len = %d", len(data))
	}
	wav := wavAudio(pcm, 16000)
	if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" {
		t.Fatalf("bad WAV header: %q", wav[:12])
	}
	if len(wav) != 44+len(pcm)*2 {
		t.Fatalf("wav len = %d", len(wav))
	}
	round := pcm16ToFloat32(data)
	for i, want := range []float32{0, 0.5, -0.5, 32767.0 / 32768.0, -1.0} {
		diff := round[i] - want
		if diff < 0 {
			diff = -diff
		}
		if diff > 1e-4 {
			t.Errorf("round[%d] = %v, want %v", i, round[i], want)
		}
	}
}

func TestAudioSamples(t *testing.T) {
	pcm := []float32{0.1, -0.1, 0.2, -0.2}
	same, err := audioSamples(pcm, 16000, 16000)
	if err != nil {
		t.Fatal(err)
	}
	if len(same) != len(pcm)*2 {
		t.Fatalf("same-rate len = %d", len(same))
	}
	down, err := audioSamples(pcm, 32000, 16000)
	if err != nil {
		t.Fatal(err)
	}
	if len(down) != 2*2 {
		t.Fatalf("downsample len = %d", len(down))
	}
}

func TestOutputTextAndNormalize(t *testing.T) {
	if got := normalizeText("  a\r\nb  "); got != "a\nb" {
		t.Errorf("normalizeText = %q", got)
	}
	if got := EnsureTrailingSpace("abc", true); got != "abc " {
		t.Errorf("EnsureTrailingSpace = %q", got)
	}
	if got := EnsureTrailingSpace("abc ", true); got != "abc " {
		t.Errorf("EnsureTrailingSpace(space) = %q", got)
	}
	if _, err := outputText("   "); err == nil {
		t.Error("outputText expected empty error")
	}
	if got, err := outputText("  hi  "); err != nil || got != "hi" {
		t.Errorf("outputText = %q, %v", got, err)
	}
}
