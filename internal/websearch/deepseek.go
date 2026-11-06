package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"
)

// DeepSeek's Search API reuses its standard API key. need_content requests
// page bodies in the same call, so no separate Fetch roundtrip is needed.
// Contract: https://api-docs.deepseek.com/guides/search
func DeepSeek(ctx context.Context, config Config, query string) ([]Page, error) {
	if !config.Enabled || strings.TrimSpace(config.APIKey) == "" {
		return nil, errors.New("Choose a configured DeepSeek writing model before using DeepSeek web search.")
	}
	return deepSeek(ctx, config.APIKey, query, "https://api.deepseek.com/v1/tools/search", newSearchClient())
}

func deepSeek(ctx context.Context, key, query, endpoint string, client *http.Client) ([]Page, error) {
	query = strings.TrimSpace(query)
	// Do not silently truncate an oral request or leak reference context into
	// a model-generated query. Longer questions need a separately validated
	// query-compression adapter; report the service's actual limit for now.
	if query == "" || utf8.RuneCountInString(query) > 128 {
		return nil, errors.New("DeepSeek search accepts up to 128 characters. Please shorten the spoken question.")
	}
	raw, _ := json.Marshal(map[string]any{"query": query, "count": 5, "need_content": true})
	data, err := requestPages(ctx, key, endpoint, raw, client, "DeepSeek search failed (HTTP %d). Check the API key and quota.")
	if err != nil {
		return nil, err
	}
	var response struct {
		Results *[]struct {
			URL     string `json:"url"`
			Title   string `json:"title"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if json.Unmarshal(data, &response) != nil || response.Results == nil {
		return nil, errors.New("Web search returned an invalid response.")
	}
	pages := make([]Page, 0, len(*response.Results))
	for _, item := range *response.Results {
		pages = append(pages, Page{URL: item.URL, Title: item.Title, Markdown: item.Content})
	}
	return readablePages(pages)
}
