package websearch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/grounding"
)

const responseLimit = 2 * 1024 * 1024

func newSearchClient() *http.Client {
	return &http.Client{
		Timeout:       45 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func requestPages(ctx context.Context, key, endpoint string, body []byte, client *http.Client, statusMessage string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, errors.New("Could not prepare web search.")
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(key))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("Web search could not connect. Please try again.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// Never echo upstream bodies: they may contain credentials or query text.
		return nil, fmt.Errorf(statusMessage, resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit+1))
	if err != nil || len(data) > responseLimit {
		return nil, errors.New("Web search returned an unreadable response.")
	}
	return data, nil
}

func readablePages(candidates []Page) ([]Page, error) {
	var pages []Page
	seen := map[string]bool{}
	for _, page := range candidates {
		if seen[page.URL] || !grounding.IsWebURL(page.URL) || strings.TrimSpace(page.Markdown) == "" {
			continue
		}
		seen[page.URL] = true
		page.Title = truncateRunes(page.Title, 300)
		page.Markdown = truncateRunes(page.Markdown, 12000)
		pages = append(pages, page)
		if len(pages) == 5 {
			break
		}
	}
	if len(pages) == 0 {
		return nil, errors.New("Web search found no readable pages. Try a more specific question.")
	}
	return pages, nil
}

// truncateRunes bounds model context at a UTF-8 boundary without allocating a
// full rune slice for each page body. Search JSON decoding yields valid UTF-8.
func truncateRunes(value string, limit int) string {
	count := 0
	for offset := range value {
		if count == limit {
			return value[:offset]
		}
		count++
	}
	return value
}
