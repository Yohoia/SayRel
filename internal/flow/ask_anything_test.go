package flow

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
)

type askBackend struct {
	fakeInsertBackend
	mu               sync.Mutex
	value, target    string
	caret, selection int
	editable         bool
	inserted         []string
}

func (b *askBackend) CurrentInputState(int32) (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	raw, _ := json.Marshal(map[string]any{"targetId": b.target, "hasFocus": true, "secureInput": false, "hasMarkedText": false, "value": b.value, "caretLocation": b.caret, "selectionLength": b.selection, "isEditable": b.editable})
	return string(raw), nil
}
func (b *askBackend) InsertText(text string) int32 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.inserted = append(b.inserted, text)
	b.value = textutil.UTF16Substring(b.value, 0, b.caret) + text + textutil.UTF16Substring(b.value, b.caret+b.selection, textutil.UTF16Len(b.value))
	b.caret += textutil.UTF16Len(text)
	b.selection = 0
	return 0
}

func TestAskAnythingRoutesModelIntentAndProtectsTarget(t *testing.T) {
	for _, scenario := range []string{"rewrite", "compose", "question", "read-only", "changed-focus", "changed-selection", "history-retry", "external", "external-history", "invalid-result"} {
		t.Run(scenario, func(t *testing.T) {
			backend := &askBackend{fakeInsertBackend: fakeInsertBackend{available: true}, value: "前🙂旧文本后", target: "original", caret: 3, selection: 3, editable: scenario != "read-only"}
			if scenario == "compose" {
				backend.selection = 0
			}
			var requestMessages []providers.ChatMessage
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.HasSuffix(r.URL.Path, "chat/completions") {
					spoken := "请改写选文"
					if strings.HasPrefix(scenario, "external") {
						spoken = "在YouTube搜索Go教程"
					}
					json.NewEncoder(w).Encode(map[string]any{"output": map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": []any{map[string]any{"text": spoken}}}}}}})
					return
				}
				var body struct {
					Messages []providers.ChatMessage `json:"messages"`
				}
				json.NewDecoder(r.Body).Decode(&body)
				requestMessages = body.Messages
				backend.mu.Lock()
				if scenario == "changed-focus" {
					backend.target = "other-app"
				}
				if scenario == "changed-selection" {
					backend.selection = 1
				}
				backend.mu.Unlock()
				delivery := "replace"
				if scenario == "question" {
					delivery = "reply"
				}
				answer := providers.AskResult{Delivery: delivery, Text: "新文本"}
				if strings.HasPrefix(scenario, "external") {
					answer.Delivery = "external"
					answer.ExternalAction = &webaction.Action{Target: "https://www.youtube.com/results?search_query=Go%E6%95%99%E7%A8%8B"}
				}
				content, _ := json.Marshal(answer)
				if scenario == "invalid-result" {
					content = []byte("not a structured result")
				}
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"content": string(content)}}}})
			}))
			defer server.Close()
			config := testConfig(server.URL, server.URL)
			config.SendFocusedAppContext = true
			config.HistoryEnabled = true
			hist := &fakeHistorySink{}
			c := New(config, insertion.New(backend), hist)
			c.captureContext = func(Config) *providers.ContextSnapshot {
				return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{Role: "AXTextArea"}}
			}
			ctx := context.Background()
			pending := c.BeginSessionContext(ctx, config)
			if _, _, err := resolveSessionContext(ctx, pending); err != nil {
				t.Fatal(err)
			}
			session := &recording.Session{ID: "ask", CapturedContext: pending}
			if scenario == "history-retry" || scenario == "external-history" {
				session.HistoryRetry = true
				// A retry must never insert even if a legacy caller supplies an origin.
				repo := &askHistorySink{fakeHistorySink: hist}
				c.history = repo
			}
			result, err := c.Process(ctx, session, recording.Input{Kind: recording.InputAudio, Mode: recording.ModeAskAnything, PCM: []float32{.1}, Config: config, Context: pending})
			if scenario == "invalid-result" {
				if err == nil || len(backend.inserted) != 0 {
					t.Fatal("invalid model output was executed")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result == nil || result.Refined != "新文本" {
				t.Fatalf("missing result: %+v", result)
			}
			if scenario == "rewrite" || scenario == "compose" {
				want := "前🙂新文本后"
				if scenario == "compose" {
					want = "前🙂新文本旧文本后"
				}
				if result.Delivery != string(insertion.DeliveryInsert) || len(backend.inserted) != 1 || backend.value != want {
					t.Fatalf("delivery=%s text=%q inserted=%q", result.Delivery, backend.value, backend.inserted)
				}
			} else if scenario == "external" {
				if result.Delivery != "external" || result.ExternalAction == nil || len(backend.inserted) != 0 || len(backend.clipboard) != 0 {
					t.Fatal("external search was not isolated from insertion")
				}
			} else if result.Delivery != string(insertion.DeliveryCard) || len(backend.inserted) != 0 || len(backend.clipboard) != 0 {
				t.Fatalf("result escaped to input: %+v", result)
			}
			if scenario != "compose" && !strings.Contains(requestMessages[1].Content, "旧文本") {
				t.Fatal("model did not receive the original selected text")
			}
			var meta history.Meta
			last := hist.upserts[len(hist.upserts)-1]
			if last.ModeMeta == nil || json.Unmarshal(last.ModeMeta, &meta) != nil || meta.AIResult == nil || meta.AIResult.Text != "新文本" || meta.Refinement.PromptVersion != providers.AskRoutingPromptVersion {
				t.Fatal("Ask anything result missing from history")
			}
			if meta.SelectedText != result.SelectedText || scenario == "question" && meta.SelectedText != "旧文本" {
				t.Fatal("history did not retain the original Ask anything selection")
			}
		})
	}
}

type askHistorySink struct{ *fakeHistorySink }

func (*askHistorySink) Get(context.Context, string) (*history.Record, error) {
	return &history.Record{ID: "ask"}, nil
}
func (s *askHistorySink) UpdateExisting(ctx context.Context, in history.UpsertInput) error {
	return s.Upsert(ctx, in)
}

func TestSessionContextCaptureCanBeCancelledWithoutWaitingForNative(t *testing.T) {
	config := Config{SendFocusedAppContext: true}
	c := New(config, nil)
	entered, release := make(chan struct{}), make(chan struct{})
	c.captureContext = func(Config) *providers.ContextSnapshot {
		close(entered)
		<-release
		return &providers.ContextSnapshot{}
	}
	ctx, cancel := context.WithCancel(context.Background())
	pending := c.BeginSessionContext(ctx, config)
	<-entered
	cancel()
	defer close(release)
	finished := make(chan error, 1)
	go func() { _, _, err := resolveSessionContext(ctx, pending); finished <- err }()
	select {
	case err := <-finished:
		if err != context.Canceled {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel waited for native context")
	}
}
