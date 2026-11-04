package providers

import (
	"net/url"
	"strings"
)

// ProviderConfigurationIssue mirrors providerConfigurationIssue: returns the
// first blocking configuration problem, or "" when the profile can be used.
func ProviderConfigurationIssue(p Profile) string {
	if !p.Enabled {
		return "Enable the provider first"
	}
	if strings.TrimSpace(p.Endpoint) == "" {
		return "Enter an API base URL"
	}
	if len(p.Models) == 0 {
		return "Add a model"
	}
	if p.Protocol == "local-whisper" || p.Protocol == "ollama" {
		return ""
	}
	u, err := url.Parse(p.Endpoint)
	if err != nil {
		return "Enter a valid API base URL"
	}
	if host := u.Hostname(); host == "localhost" || host == "127.0.0.1" || host == "[::1]" {
		return ""
	}
	if p.Protocol == "volcengine-asr" && p.AppID != "" && p.AccessToken != "" {
		return ""
	}
	if strings.HasPrefix(p.PresetID, "custom") || p.PresetID == "llm-openai_compatible" || p.PresetID == "asr-audio-chat" {
		return ""
	}
	if p.APIKey == "" {
		return "Enter an API key"
	}
	return ""
}
