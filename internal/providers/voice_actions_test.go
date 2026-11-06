package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAskAnythingUsesTypelessResultContract(t *testing.T) {
	var messages []ChatMessage
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []ChatMessage `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		messages = request.Messages
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": `{"delivery":"replace","refine_text":"改写🙂"}`}}}})
	}))
	defer server.Close()
	editable := true
	p := Profile{Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: server.URL}
	result, err := AskAnything(context.Background(), p, "test", "请把这段话写得简洁些", &ContextSnapshot{FocusedInput: &FocusedInput{SelectedText: "原始文本", IsEditable: &editable}})
	if err != nil || result.Delivery != "replace" || result.Text != "改写🙂" {
		t.Fatalf("%+v %v", result, err)
	}
	if len(messages) != 3 || !strings.Contains(messages[1].Content, `"input_editable":"true"`) || !strings.Contains(messages[1].Content, "原始文本") || messages[2].Content != "请把这段话写得简洁些" {
		t.Fatalf("unexpected context/messages: %+v", messages)
	}
}

func TestAskResultRejectsUnstructuredAndUnsupportedDelivery(t *testing.T) {
	for _, raw := range []string{"plain answer", `null`, `{"refine_text":"answer"}`, `{"delivery":"replace"}`, `{"delivery":"external","refine_text":"open"}`, `{"delivery":"reply","refine_text":"answer"} {"delivery":"replace"}`, `{"delivery":"replace","refine_text":42}`} {
		if _, err := parseAskResult(raw); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
	result, err := parseAskResult("```json\n{\"delivery\":\"reply\",\"refine_text\":\"answer\"}\n```")
	if err != nil || result.Text != "answer" {
		t.Fatalf("%+v %v", result, err)
	}
}

func TestAskAnythingValidatesExternalActionAgainstSpokenRequest(t *testing.T) {
	for _, test := range []struct {
		target string
		valid  bool
	}{
		{"https://www.youtube.com/results?search_query=Go%E6%95%99%E7%A8%8B", true},
		{"https://www.youtube.com/results?search_query=private+selected+text", false},
		{"javascript:alert(1)", false},
		{"https://unknown.example/?q=Go", false},
	} {
		t.Run(test.target, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := json.Marshal(map[string]any{"delivery": "external", "refine_text": "Search YouTube", "external_action": map[string]any{"target": test.target}})
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": string(body)}}}})
			}))
			defer server.Close()
			result, err := AskAnything(context.Background(), Profile{Service: ServiceRefinement, Protocol: "openai-chat", Endpoint: server.URL}, "test", "在YouTube搜索Go教程", &ContextSnapshot{FocusedInput: &FocusedInput{SelectedText: "private selected text"}})
			if test.valid {
				if err != nil || result.Delivery != "external" || result.ExternalAction == nil {
					t.Fatalf("%+v %v", result, err)
				}
			} else if err == nil {
				t.Fatal("unsafe external action accepted")
			}
		})
	}
}
