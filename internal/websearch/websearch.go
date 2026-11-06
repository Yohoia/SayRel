// Package websearch is the local retrieval adapter for Typeless's hosted
// voice_flow. This service is optional and disabled until configured.
package websearch

import (
	"context"
	"errors"
	"strings"
)

type Config struct {
	Enabled                bool   `json:"enabled"`
	Provider               string `json:"provider,omitempty"` // deepseek (default) | firecrawl
	APIKey                 string `json:"-"`
	CredentialsUnavailable bool   `json:"-"`
}

type Page struct {
	URL      string `json:"url"`
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
}

// Search retrieves pages from the configured provider.
// Only the spoken query is supplied; focused-app context never goes here.
func Search(ctx context.Context, config Config, query string) ([]Page, error) {
	if config.Provider == "" || config.Provider == "deepseek" {
		return DeepSeek(ctx, config, query)
	}
	if config.Provider != "firecrawl" {
		return nil, errors.New("Choose an available web search provider.")
	}
	if !config.Enabled || strings.TrimSpace(config.APIKey) == "" {
		return nil, errors.New("Configure Firecrawl web search in Providers before requesting a live answer.")
	}
	return search(ctx, config.APIKey, query, "https://api.firecrawl.dev/v2/search", newSearchClient())
}
