package websearch

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDeepSeekSearchUsesDocumentedContract(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		var body struct {
			Query       string `json:"query"`
			Count       int    `json:"count"`
			NeedContent bool   `json:"need_content"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		if body.Query != "请查最新公告" || body.Count != 5 || !body.NeedContent || r.Header.Get("Authorization") != "Bearer same-provider-key" {
			t.Error("incorrect DeepSeek search contract")
		}
		_, _ = w.Write([]byte(`{"results":[{"url":"https://example.org/news","title":"公告","content":"网页正文"},{"url":"https://example.org/news","content":"重复"},{"url":"https://example.org/summary","summary":"摘要而非正文"},{"url":"file:///private/data","content":"invalid"}]}`))
	}))
	defer server.Close()
	pages, err := deepSeek(context.Background(), "same-provider-key", "请查最新公告", server.URL, server.Client())
	if err != nil || len(pages) != 1 || pages[0].Markdown != "网页正文" {
		t.Fatalf("pages=%+v err=%v", pages, err)
	}
	_, err = deepSeek(context.Background(), "same-provider-key", strings.Repeat("字", 129), server.URL, server.Client())
	if err == nil || requests != 1 {
		t.Fatal("overlong question was sent or silently truncated")
	}
}

func TestDeepSeekRejectsEmptyMalformedAndFailedResponses(t *testing.T) {
	for _, body := range []string{`{}`, `{"results":null}`, `{"results":[]}`, `{"results":{}}`, `error`} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(body)) }))
		_, err := deepSeek(context.Background(), "key", "query", server.URL, server.Client())
		server.Close()
		if err == nil {
			t.Errorf("accepted %s", body)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(402)
		_, _ = w.Write([]byte("same-provider-key"))
	}))
	defer server.Close()
	_, err := deepSeek(context.Background(), "same-provider-key", "query", server.URL, server.Client())
	if err == nil || strings.Contains(err.Error(), "same-provider-key") {
		t.Fatal("payment failure missing or leaked credentials")
	}
}
