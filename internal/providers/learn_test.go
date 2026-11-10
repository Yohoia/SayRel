package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestLearnHotwordsUsesIndependentTaskAndSelectedProtocol(t *testing.T) {
	for _, protocol := range []string{"openai-chat", "ollama"} {
		t.Run(protocol, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Model       string        `json:"model"`
					MaxTokens   int           `json:"max_tokens"`
					Temperature float64       `json:"temperature"`
					Messages    []ChatMessage `json:"messages"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if body.Model != "test-model" || len(body.Messages) != 2 || body.Messages[0].Content != HotwordLearningPrompt || !strings.Contains(body.Messages[1].Content, "<before>\n去青南书店\n</before>") || !strings.Contains(body.Messages[1].Content, "<after>\n去青煵书店\n</after>") {
					t.Errorf("wrong learning task: %+v", body)
				}
				if protocol == "openai-chat" && (body.MaxTokens != 2048 || body.Temperature != .2) {
					t.Errorf("wrong learning budget: %+v", body)
				}
				if protocol == "ollama" {
					_, _ = w.Write([]byte(`{"done":true,"done_reason":"stop","message":{"content":"[\"青煵书店\"]"}}`))
				} else {
					_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"content":"[\"青煵书店\"]"}}]}`))
				}
			}))
			defer server.Close()
			terms, err := LearnHotwords(context.Background(), Profile{Service: ServiceRefinement, Protocol: protocol, Endpoint: server.URL}, "test-model", "去青南书店", "去青煵书店")
			if err != nil || len(terms) != 1 || terms[0] != "青煵书店" {
				t.Fatal(terms, err)
			}
		})
	}
}

func TestLearningOutputUsesLiquidTypeArrayParser(t *testing.T) {
	cases := []struct {
		input string
		want  []string
	}{
		{`null`, nil}, {`[invalid]`, nil}, {`{"words":["word"]}`, []string{"word"}},
		{`[" word ",null,3,"", "Pipecat"]`, []string{"word", "Pipecat"}},
		{`Here are words: ["word"] trailing`, []string{"word"}},
		{"```json\n[\"青煵书店\"]\n```", []string{"青煵书店"}},
		{`["a","b","c","d","e","f"]`, []string{"a", "b", "c", "d", "e", "f"}},
	}
	for _, c := range cases {
		got, err := parseLearnedTerms(c.input)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s = %q/%v, want %q", c.input, got, err, c.want)
		}
	}
}
