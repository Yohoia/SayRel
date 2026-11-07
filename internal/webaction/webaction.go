// Package webaction adapts Typeless's external_action.target contract to
// explicit spoken site searches. It opens result pages; it does not fetch
// search results or invent web_metadata for answers.
package webaction

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

type Action struct {
	Type   string `json:"type,omitempty"`
	Target string `json:"target"`
}

// CanonicalTarget validates model-proposed actions and rebuilds search URLs.
// The search terms must occur in the spoken request, so selected text or
// screen context cannot silently become URL parameters.
func CanonicalTarget(target, spoken string) (string, error) {
	u, err := url.Parse(target)
	if err != nil || len(target) > 8192 || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.Opaque != "" {
		return "", errors.New("Invalid web action URL")
	}
	// An explicitly dictated full web address is already a concrete target.
	if strings.Contains(spoken, target) {
		return u.String(), nil
	}
	if u.Scheme != "https" || u.Port() != "" || u.Fragment != "" || u.ForceQuery {
		return "", errors.New("Unsupported search target")
	}
	var host, path, key string
	switch strings.ToLower(u.Hostname()) {
	case "google.com", "www.google.com":
		host, path, key = "www.google.com", "/search", "q"
	case "youtube.com", "www.youtube.com":
		host, path, key = "www.youtube.com", "/results", "search_query"
	case "amazon.com", "www.amazon.com":
		host, path, key = "www.amazon.com", "/s", "k"
	case "github.com", "www.github.com":
		host, path, key = "github.com", "/search", "q"
	default:
		return "", errors.New("Unsupported search site")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || u.Path != path || len(query) != 1 || len(query[key]) != 1 {
		return "", errors.New("Invalid search parameters")
	}
	terms := query.Get(key)
	if strings.TrimSpace(terms) == "" || len(terms) > 2000 || !strings.Contains(compact(spoken), compact(terms)) {
		return "", errors.New("Search terms must come from the spoken request")
	}
	u = &url.URL{Scheme: "https", Host: host, Path: path, RawQuery: url.Values{key: {terms}}.Encode()}
	return u.String(), nil
}

func compact(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, text)
}
