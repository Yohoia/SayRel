// Package websearch provides optional retrieval for grounded voice answers.
package websearch

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"
)

type Profile struct {
	Provider               string `json:"provider"`
	Enabled                bool   `json:"enabled"`
	Endpoint               string `json:"endpoint"`
	APIKey                 string `json:"-"`
	CredentialsUnavailable bool   `json:"-"`
}

type Config struct {
	Enabled  bool      `json:"enabled"`
	Provider string    `json:"provider,omitempty"`
	Profiles []Profile `json:"profiles,omitempty"`
	// Legacy runtime fields migrate the former single Firecrawl configuration.
	APIKey                 string `json:"-"`
	CredentialsUnavailable bool   `json:"-"`
}

var IDs = []string{"firecrawl", "tavily"}

func DefaultProfile(id string) Profile {
	p := Profile{Provider: id}
	switch id {
	case "firecrawl":
		p.Endpoint = "https://api.firecrawl.dev/v2"
	case "tavily":
		p.Endpoint = "https://api.tavily.com"
	}
	return p
}
func (c Config) Clone() Config { c.Profiles = slices.Clone(c.Profiles); return c }
func (c Config) Profile(id string) Profile {
	for _, p := range c.Profiles {
		if p.Provider == id {
			return p
		}
	}
	p := DefaultProfile(id)
	if id == "firecrawl" && len(c.Profiles) == 0 {
		p.APIKey = c.APIKey
		p.Enabled = c.Enabled && c.Provider == "firecrawl"
		p.CredentialsUnavailable = c.CredentialsUnavailable
	}
	return p
}
func (c *Config) Put(p Profile) {
	for i := range c.Profiles {
		if c.Profiles[i].Provider == p.Provider {
			c.Profiles[i] = p
			return
		}
	}
	c.Profiles = append(c.Profiles, p)
}
func (c Config) Normalize() Config {
	c = c.Clone()
	if len(c.Profiles) == 0 && (c.Provider == "firecrawl" || c.APIKey != "") {
		c.Put(c.Profile("firecrawl"))
	}
	if !slices.Contains(IDs, c.Provider) {
		c.Enabled = false
		c.Provider = ""
	}
	c.APIKey = ""
	c.CredentialsUnavailable = false
	return c
}
func Validate(p Profile, requireKey bool) (Profile, error) {
	p.APIKey = strings.TrimSpace(p.APIKey)
	p.Endpoint = strings.TrimRight(strings.TrimSpace(p.Endpoint), "/")
	if !slices.Contains(IDs, p.Provider) {
		return p, errors.New("Choose an available web search provider.")
	}
	u, err := url.Parse(p.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return p, errors.New("Enter a valid HTTPS API base URL.")
	}
	if requireKey && p.APIKey == "" {
		return p, errors.New("Enter an API key")
	}
	return p, nil
}
func RequestURL(p Profile) string {
	base := strings.TrimRight(p.Endpoint, "/")
	if strings.HasSuffix(base, "/search") {
		return base
	}
	return base + "/search"
}

type Page struct {
	URL      string `json:"url"`
	Title    string `json:"title"`
	Markdown string `json:"markdown"`
}

// Only the spoken query is supplied; focused-app context never goes here.
func Search(ctx context.Context, c Config, query string) ([]Page, error) {
	c = c.Normalize()
	if !c.Enabled {
		return nil, errors.New("Enable web search in Providers before requesting a live answer.")
	}
	p := c.Profile(c.Provider)
	if !p.Enabled {
		return nil, errors.New("Enable the search provider first.")
	}
	return SearchProfile(ctx, p, query)
}
func SearchProfile(ctx context.Context, p Profile, query string) ([]Page, error) {
	p, err := Validate(p, true)
	if err != nil {
		return nil, err
	}
	if p.Provider == "tavily" {
		return tavily(ctx, p.APIKey, query, RequestURL(p), newSearchClient())
	}
	return search(ctx, p.APIKey, query, RequestURL(p), newSearchClient())
}
