package websearch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTavilySearchContractAndEvidence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer tavily-synthetic-key" || body["query"] != "用户口述" || body["include_answer"] != false || body["include_raw_content"] != "markdown" || body["max_results"] != float64(5) {
			t.Error("incorrect Tavily contract")
		}
		_, _ = w.Write([]byte(`{"results":[{"url":"https://example.org/a","title":"正文","content":"摘要","raw_content":"网页正文🙂"},{"url":"https://example.org/b","content":"可用检索片段","raw_content":null},{"url":"https://example.org/a","content":"重复"},{"url":"file:///private","content":"无效来源"}]}`))
	}))
	defer server.Close()
	pages, err := tavily(context.Background(), "tavily-synthetic-key", " 用户口述 ", server.URL, server.Client())
	if err != nil || len(pages) != 2 || pages[0].Markdown != "网页正文🙂" || pages[1].Markdown != "可用检索片段" {
		t.Fatalf("pages=%v err=%v", pages, err)
	}
}
func TestTavilyFailureDoesNotLeakKeyOrQuery(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{{401, "secret-key private-query"}, {200, `{"error":"private-query"}`}, {200, `{"results":[]}`}, {200, `{"results":[{"url":"https://example.org","content":" "}]}`}} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(tc.body))
		}))
		_, err := tavily(context.Background(), "secret-key", "private-query", server.URL, server.Client())
		server.Close()
		if err == nil || strings.Contains(err.Error(), "secret-key") || strings.Contains(err.Error(), "private-query") {
			t.Fatal("unreadable response accepted or echoed")
		}
	}
}
func TestSearchSelectionAndConfigIsolation(t *testing.T) {
	if _, err := Search(context.Background(), Config{Enabled: true, Provider: "deepseek"}, "query"); err == nil {
		t.Fatal("removed provider accepted")
	}
	p := DefaultProfile("tavily")
	p.APIKey = "synthetic"
	p.Enabled = true
	c := Config{Enabled: true, Provider: "tavily", Profiles: []Profile{p}}
	copy := c.Clone()
	copy.Profiles[0].APIKey = "other"
	if c.Profile("tavily").APIKey != "synthetic" {
		t.Fatal("clone shares credentials")
	}
	for _, endpoint := range []string{"http://api.tavily.com", "https://user:secret@api.tavily.com", "https://api.tavily.com?key=secret", "https://api.tavily.com#fragment"} {
		p.Endpoint = endpoint
		if _, err := Validate(p, true); err == nil {
			t.Fatal("invalid endpoint accepted")
		}
	}
}
