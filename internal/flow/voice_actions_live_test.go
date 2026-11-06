package flow

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/credentials"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

// Opt in with a private copy prepared by scripts/check_voice_actions.py.
// This never records audio, opens a browser or writes production history.
func TestVoiceActionsLiveRouting(t *testing.T) {
	dir := os.Getenv("SAYREL_LIVE_TEST_CONFIG")
	if dir == "" {
		t.Skip("opt-in current-model routing check")
	}
	vault, err := credentials.Open(filepath.Join(dir, "credentials"), nil)
	if err != nil {
		t.Fatal("private test credentials unavailable")
	}
	defer vault.Close()
	config := settings.NewStoreWithCredentials(filepath.Join(dir, "settings.json"), vault).Get()
	profile, model, ok, err := providers.SelectedProvider(config.ServiceProviders, providers.ServiceRefinement)
	if err != nil || !ok {
		t.Fatal("no writing model configured")
	}
	for _, test := range []struct{ name, spoken, delivery, host string }{
		{"youtube", "在 YouTube 搜索 Go 语言教程。", "external", "www.youtube.com"},
		{"github", "在 GitHub 搜索 go sqlite。", "external", "github.com"},
		{"amazon", "在 Amazon 搜索 Patagonia jackets。", "external", "www.amazon.com"},
		{"google", "搜索 Go 泛型教程。", "external", "www.google.com"},
		{"open-url", "打开 https://example.org/guide?lang=zh", "external", "example.org"},
		{"search-question", "如何在YouTube搜索Go教程？", "reply", ""},
		{"rewrite", "请把选中的句子改得更礼貌。", "replace", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			editable := true
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()
			answer, err := providers.AskAnything(ctx, profile, model, test.spoken, &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{SelectedText: "周五之前把报告发给我。", IsEditable: &editable}})
			if err != nil {
				t.Fatal("model request or structured response validation failed")
			}
			if answer.Delivery != test.delivery {
				t.Fatalf("delivery=%s, expected=%s", answer.Delivery, test.delivery)
			}
			if test.host != "" {
				if answer.ExternalAction == nil {
					t.Fatal("missing external target")
				}
				target, err := url.Parse(answer.ExternalAction.Target)
				if err != nil || target.Hostname() != test.host {
					t.Fatal("search was routed to the wrong site")
				}
				t.Log("validated search action")
			} else if answer.ExternalAction != nil {
				t.Fatal("ordinary text action returned a web target")
			}
		})
	}
}

// Live writing model with deterministic synthetic retrieval evidence. This
// does not use a Firecrawl account and is not a live retrieval acceptance.
func TestWebAnswersLiveModel(t *testing.T) {
	dir := os.Getenv("SAYREL_LIVE_TEST_CONFIG")
	if dir == "" {
		t.Skip("opt-in grounded answer model check")
	}
	vault, err := credentials.Open(filepath.Join(dir, "credentials"), nil)
	if err != nil {
		t.Fatal("private test credentials unavailable")
	}
	defer vault.Close()
	config := settings.NewStoreWithCredentials(filepath.Join(dir, "settings.json"), vault).Get()
	profile, model, ok, err := providers.SelectedProvider(config.ServiceProviders, providers.ServiceRefinement)
	if err != nil || !ok {
		t.Fatal("no writing model configured")
	}
	oldTransport := http.DefaultTransport
	defer func() { http.DefaultTransport = oldTransport }()
	searchCalls := 0
	http.DefaultTransport = groundingTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.firecrawl.dev" {
			return oldTransport.RoundTrip(r)
		}
		searchCalls++
		var query struct {
			Query string `json:"query"`
		}
		json.NewDecoder(r.Body).Decode(&query)
		if strings.Contains(query.Query, "周五之前") {
			t.Error("selected text sent to retrieval")
		}
		body := `{"success":true,"data":{"web":[{"url":"https://example.org/harbor-release","title":"HarborNote 发布公告","markdown":"HarborNote 2026 年 11 月 6 日发布 2.4 版本。新增离线导出功能，导出为 Markdown 格式。"}]}}`
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
	})
	for _, test := range []struct {
		name, spoken, delivery string
		search                 bool
	}{
		{"research", "请联网查一下 HarborNote 今天发布了什么版本，有哪些新功能，并告诉我答案和来源。", "reply", true},
		{"site-results", "在 GitHub 搜索 go sqlite。", "external", false},
		{"rewrite", "请把选中的句子改得更礼貌。", "replace", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := searchCalls
			editable := true
			ctx, cancel := context.WithTimeout(context.Background(), 80*time.Second)
			defer cancel()
			answer, err := providers.AskAnything(ctx, profile, model, test.spoken, &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{SelectedText: "周五之前把报告发给我。", IsEditable: &editable}}, websearch.Config{Enabled: true, Provider: "firecrawl", APIKey: "synthetic-test-key"})
			if err != nil {
				t.Fatal("live model grounded response or routing validation failed")
			}
			if answer.Delivery != test.delivery {
				t.Fatalf("delivery=%s expected=%s", answer.Delivery, test.delivery)
			}
			if test.search {
				if searchCalls != before+1 || answer.WebMetadata == nil || len(answer.WebMetadata.Supports) == 0 || !strings.Contains(answer.Text, "2.4") {
					t.Fatal("grounded answer did not use supplied evidence and citations")
				}
			} else if searchCalls != before || answer.WebMetadata != nil {
				t.Fatal("ordinary action unexpectedly searched")
			}
		})
	}
}

// Opt-in one public, non-sensitive query against the configured DeepSeek
// account. Production settings, history and the browser are untouched.
func TestWebAnswersLiveSearch(t *testing.T) {
	dir := os.Getenv("SAYREL_LIVE_TEST_CONFIG")
	if dir == "" || os.Getenv("SAYREL_LIVE_SEARCH") != "1" {
		t.Skip("opt-in live search acceptance")
	}
	vault, err := credentials.Open(filepath.Join(dir, "credentials"), nil)
	if err != nil {
		t.Fatal("private test credentials unavailable")
	}
	defer vault.Close()
	config := settings.NewStoreWithCredentials(filepath.Join(dir, "settings.json"), vault).Get()
	p, model, ok, err := providers.SelectedProvider(config.ServiceProviders, providers.ServiceRefinement)
	if err != nil || !ok || !providers.SupportsDeepSeekSearch(p) {
		t.Fatal("configured writing model is not an official DeepSeek provider")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	result, err := providers.AskAnything(ctx, p, model, "请联网查询 Go 编程语言官方发布记录，回答最新稳定版版本号并附来源。", nil, websearch.Config{Enabled: true, Provider: "deepseek"})
	if err != nil {
		t.Fatal("live DeepSeek search and grounded answer validation failed: " + err.Error())
	}
	if result.Delivery != "reply" || result.WebMetadata == nil || len(result.WebMetadata.Chunks) == 0 || len(result.WebMetadata.Supports) == 0 || result.Text == "" {
		t.Fatal("live search returned no grounded answer")
	}
	for _, chunk := range result.WebMetadata.Chunks {
		if chunk.Web == nil {
			t.Fatal("missing live source")
		}
		u, err := url.Parse(chunk.Web.URI)
		if err != nil || u.Hostname() == "example.org" {
			t.Fatal("live response contained a fixture or invalid source")
		}
	}
	t.Log("validated live DeepSeek search, current writing model and grounded sources")
}
