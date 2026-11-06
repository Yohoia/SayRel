package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearchContractAndReadableSources(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Query         string `json:"query"`
			Limit         int    `json:"limit"`
			DomainTools   bool   `json:"domainTools"`
			ScrapeOptions struct {
				Formats []string `json:"formats"`
			} `json:"scrapeOptions"`
		}
		if json.NewDecoder(r.Body).Decode(&body) != nil || r.Method != "POST" || r.Header.Get("Authorization") != "Bearer synthetic-key" || body.Query != "今天的发布公告" || body.Limit != 5 || body.DomainTools || len(body.ScrapeOptions.Formats) != 1 || body.ScrapeOptions.Formats[0] != "markdown" {
			t.Error("wrong Firecrawl search contract")
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"web":[{"url":"https://example.org/a","title":"公告","markdown":"网页正文"},{"url":"https://example.org/a","markdown":"重复"},{"url":"file:///private/data","markdown":"invalid"},{"url":"https://example.org/empty","description":"snippet only"},{"url":"https://example.org/error","markdown":"error page","metadata":{"statusCode":403}},{"url":"https://example.org/b","markdown":"第二个页面"}]}}`))
	}))
	defer server.Close()
	pages, err := search(context.Background(), "synthetic-key", "今天的发布公告", server.URL, server.Client())
	if err != nil || len(pages) != 2 || pages[0].Markdown != "网页正文" || pages[1].URL != "https://example.org/b" {
		t.Fatalf("pages=%+v err=%v", pages, err)
	}
}

func TestSearchFailureAndCancellation(t *testing.T) {
	for _, test := range []struct {
		name, body string
		status     int
	}{
		{"unauthorized", "synthetic-key upstream secret", 401},
		{"rate-limit", "quota", 429},
		{"bad-json", "{", 200},
		{"unsuccessful", `{"success":false}`, 200},
		{"empty", `{"success":true,"data":{"web":[]}}`, 200},
		{"oversized", strings.Repeat("x", 2*1024*1024+1), 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			}))
			defer server.Close()
			_, err := search(context.Background(), "synthetic-key", "query", server.URL, server.Client())
			if err == nil || strings.Contains(err.Error(), "synthetic-key") {
				t.Fatalf("unsafe/missing error: %v", err)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := search(ctx, "key", "query", "https://unused.invalid", http.DefaultClient)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}
