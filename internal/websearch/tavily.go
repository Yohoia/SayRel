package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Tavily Search: https://docs.tavily.com/documentation/api-reference/endpoint/search
// Return evidence only; the configured writing model owns the final answer.
func tavily(ctx context.Context, key, query, endpoint string, client *http.Client) ([]Page, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 8000 {
		return nil, errors.New("The web search request is empty or too long.")
	}
	body, _ := json.Marshal(map[string]any{"query": query, "search_depth": "basic", "max_results": 5, "include_raw_content": "markdown", "include_answer": false})
	data, err := requestPages(ctx, key, endpoint, body, client, "Web search failed (HTTP %d). Check the Tavily key and quota.")
	if err != nil {
		return nil, err
	}
	var response struct {
		Results *[]struct {
			URL        string  `json:"url"`
			Title      string  `json:"title"`
			Content    string  `json:"content"`
			RawContent *string `json:"raw_content"`
		} `json:"results"`
	}
	if json.Unmarshal(data, &response) != nil || response.Results == nil {
		return nil, errors.New("Web search returned an invalid response.")
	}
	var pages []Page
	for _, r := range *response.Results {
		text := r.Content
		if r.RawContent != nil && strings.TrimSpace(*r.RawContent) != "" {
			text = *r.RawContent
		}
		pages = append(pages, Page{URL: r.URL, Title: r.Title, Markdown: text})
	}
	return readablePages(pages)
}
