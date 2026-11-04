package providers

import (
	"net/url"
	"slices"
	"strings"

	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

var TranscriptionProtocols = []string{"openai-transcription", "audio-chat", "qwen-asr", "volcengine-asr", "soniox", "elevenlabs", "openai-realtime", "stepfun-asr", "mimo-asr", "local-whisper"}
var RefinementProtocols = []string{"openai-chat", "openai-responses", "anthropic", "gemini", "ollama", "azure-openai"}
var ProtocolLabels = map[string]string{
	"openai-chat": "OpenAI compatible", "openai-responses": "OpenAI Responses", "anthropic": "Anthropic Messages", "gemini": "Gemini", "ollama": "Ollama", "azure-openai": "Azure OpenAI",
	"openai-transcription": "OpenAI audio transcription", "audio-chat": "Audio Chat Completions", "qwen-asr": "Alibaba Cloud realtime", "volcengine-asr": "Volcengine transcription", "soniox": "Soniox realtime", "elevenlabs": "ElevenLabs Scribe", "openai-realtime": "OpenAI Realtime", "stepfun-asr": "StepAudio ASR", "mimo-asr": "MiMo ASR", "local-whisper": "Local Whisper",
}

// ValidateProfile ports providerProfileSchema's normalization and limits.
// Missing credentials may be saved; they prevent activation and testing.
func ValidateProfile(p Profile, requireModel bool) (Profile, error) {
	p.PreferredModel = strings.TrimSpace(p.PreferredModel)
	p.Name = strings.TrimSpace(p.Name)
	p.Endpoint = strings.TrimSpace(p.Endpoint)
	p.APIKey = strings.TrimSpace(p.APIKey)
	p.AppID = strings.TrimSpace(p.AppID)
	p.AccessToken = strings.TrimSpace(p.AccessToken)
	p.ResourceID = strings.TrimSpace(p.ResourceID)
	p.APIVersion = strings.TrimSpace(p.APIVersion)
	if p.Name == "" || textutil.UTF16Len(p.Name) > 80 {
		return p, providerError("Enter a provider name of 1–80 characters")
	}
	if p.ID == "" || textutil.UTF16Len(p.ID) > 120 || textutil.UTF16Len(p.PresetID) > 120 {
		return p, providerError("Enter a valid provider ID")
	}
	for _, f := range []struct {
		value string
		limit int
	}{{p.Endpoint, 2048}, {p.APIKey, 4096}, {p.AppID, 200}, {p.AccessToken, 4096}, {p.ResourceID, 200}, {p.APIVersion, 100}} {
		if textutil.UTF16Len(f.value) > f.limit {
			return p, providerError("The provider configuration exceeds its length limit")
		}
	}
	protocols := RefinementProtocols
	if p.Service == ServiceTranscription {
		protocols = TranscriptionProtocols
	} else if p.Service != ServiceRefinement {
		return p, providerError("Select a supported service")
	}
	if !slices.Contains(protocols, p.Protocol) {
		return p, providerError("Select a supported protocol")
	}
	if p.Protocol != "local-whisper" {
		u, err := url.Parse(p.Endpoint)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || !slices.Contains([]string{"http", "https", "ws", "wss"}, u.Scheme) || p.Service == ServiceRefinement && u.Scheme != "http" && u.Scheme != "https" {
			return p, providerError("Enter a valid API base URL")
		}
	}
	if requireModel && len(p.Models) == 0 {
		return p, providerError("Add at least one model")
	}
	if len(p.Models) > 200 {
		return p, providerError("You can add up to 200 models")
	}
	p.Models = slices.Clone(p.Models)
	seen := map[string]bool{}
	for i, m := range p.Models {
		m = strings.TrimSpace(m)
		if m == "" || textutil.UTF16Len(m) > 200 {
			return p, providerError("Enter a model ID of 1–200 characters")
		}
		if seen[m] {
			return p, providerError("Model IDs must be unique")
		}
		seen[m] = true
		p.Models[i] = m
	}
	if p.PreferredModel != "" && !seen[p.PreferredModel] {
		return p, providerError("Select a model for this provider")
	}
	if p.Service == ServiceRefinement {
		if p.ThinkingMode == "" {
			p.ThinkingMode = "auto"
		}
		if !slices.Contains([]string{"auto", "enabled", "disabled"}, p.ThinkingMode) {
			return p, providerError("Select a supported thinking mode")
		}
	}
	return p, nil
}

func ModelsConfigurationIssue(p Profile) string { return configurationIssue(p, false) }

// ProviderConfigurationIssue mirrors providerConfigurationIssue: returns the
// first blocking configuration problem, or "" when the profile can be used.
func ProviderConfigurationIssue(p Profile) string {
	return configurationIssue(p, true)
}
func configurationIssue(p Profile, requireModel bool) string {
	if !p.Enabled {
		return "Enable the provider first"
	}
	if strings.TrimSpace(p.Endpoint) == "" {
		return "Enter an API base URL"
	}
	if requireModel && len(p.Models) == 0 {
		return "Add a model"
	}
	if p.Protocol == "local-whisper" || p.Protocol == "ollama" {
		return ""
	}
	u, err := url.Parse(p.Endpoint)
	if err != nil || u.Hostname() == "" {
		return "Enter a valid API base URL"
	}
	if host := u.Hostname(); host == "localhost" || host == "127.0.0.1" || host == "::1" {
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
