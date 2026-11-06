package websearch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Both response formats must retain source order and bound Unicode context
// identically, even when rejected/duplicate entries precede readable pages.
func TestProvidersBoundUnicodePages(t *testing.T) {
	for _, provider := range []string{"firecrawl", "deepseek"} {
		t.Run(provider, func(t *testing.T) {
			title := strings.Repeat("🙂", 301)
			body := strings.Repeat("字🙂", 6001)
			items := []map[string]any{
				{"url": "file:///private/data", "title": title, "markdown": body, "content": body},
				{"url": "https://example.org/empty", "markdown": " ", "content": " "},
			}
			for i := range 7 {
				page := map[string]any{"url": fmt.Sprintf("https://example.org/%d", i), "title": title, "markdown": body, "content": body}
				items = append(items, page, page)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if provider == "deepseek" {
					_ = json.NewEncoder(w).Encode(map[string]any{"results": items})
				} else {
					_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "data": map[string]any{"web": items}})
				}
			}))
			defer server.Close()
			query := search
			if provider == "deepseek" {
				query = deepSeek
			}
			pages, err := query(context.Background(), "synthetic-key", "question", server.URL, server.Client())
			if err != nil || len(pages) != 5 {
				t.Fatalf("pages=%d err=%v", len(pages), err)
			}
			for i, page := range pages {
				if page.URL != fmt.Sprintf("https://example.org/%d", i) || page.Title != strings.Repeat("🙂", 300) || page.Markdown != strings.Repeat("字🙂", 6000) {
					t.Fatalf("page %d: wrong order or Unicode truncation", i)
				}
			}
		})
	}
}
