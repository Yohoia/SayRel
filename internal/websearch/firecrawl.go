package websearch

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// search follows Firecrawl POST /v2/search with scrapeOptions.formats=[markdown].
// Contract: https://docs.firecrawl.dev/api-reference/endpoint/search
func search(ctx context.Context, key, query, endpoint string, client *http.Client) ([]Page, error) {
	if query = strings.TrimSpace(query); query == "" || len(query) > 8000 {
		return nil, errors.New("The web search request is empty or too long.")
	}
	raw, _ := json.Marshal(map[string]any{
		"query": query, "limit": 5, "sources": []map[string]string{{"type": "web"}},
		"domainTools": false, "timeout": 40000,
		"scrapeOptions": map[string]any{"formats": []string{"markdown"}},
	})
	data, err := requestPages(ctx, key, endpoint, raw, client, "Web search failed (HTTP %d). Check the Firecrawl key and quota.")
	if err != nil {
		return nil, err
	}
	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Web []struct {
				Page
				Metadata struct {
					StatusCode int    `json:"statusCode"`
					Error      string `json:"error"`
				} `json:"metadata"`
			} `json:"web"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &response) != nil || !response.Success {
		return nil, errors.New("Web search returned an invalid response.")
	}
	pages := make([]Page, 0, len(response.Data.Web))
	for _, item := range response.Data.Web {
		if item.Metadata.Error == "" && item.Metadata.StatusCode < 400 {
			pages = append(pages, item.Page)
		}
	}
	return readablePages(pages)
}
