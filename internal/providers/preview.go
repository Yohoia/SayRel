package providers

import (
	"net/url"
	"strings"
)

// RequestPreview mirrors Providers.tsx requestPreview. It only builds the
// URL; no credentials or request are sent while the editor renders.
func RequestPreview(p Profile, model string) string {
	if p.Endpoint == "" || p.Protocol == "local-whisper" {
		return ""
	}
	if model == "" {
		model = "{model}"
	}
	var target string
	var err error
	switch p.Protocol {
	case "gemini":
		target, err = geminiURL(p.Endpoint, model)
	case "azure-openai":
		target, err = azureURL(p.Endpoint, model, p.APIVersion)
	case "qwen-asr":
		if QwenAsrRoute(model) == "batch" {
			target, err = funFlashURL(p.Endpoint)
		} else {
			target, _, _, _, _, err = realtimeConfiguration(p, model, TranscriptionRequest{})
		}
	case "soniox", "openai-realtime", "volcengine-asr":
		target, _, _, _, _, err = realtimeConfiguration(p, model, TranscriptionRequest{})
	case "elevenlabs":
		if strings.Contains(model, "realtime") {
			target, _, _, _, _, err = realtimeConfiguration(p, model, TranscriptionRequest{})
		} else {
			var u *url.URL
			u, err = url.Parse(p.Endpoint)
			if err == nil {
				if u.Scheme == "wss" {
					u.Scheme = "https"
				} else if u.Scheme == "ws" {
					u.Scheme = "http"
				}
				u.Path = strings.TrimRight(u.Path, "/")
				if strings.HasSuffix(u.Path, "/speech-to-text/realtime") {
					u.Path = strings.TrimSuffix(u.Path, "/realtime")
				}
				q := u.Query()
				for _, key := range []string{"model_id", "audio_format", "commit_strategy", "no_verbatim"} {
					q.Del(key)
				}
				u.RawQuery = q.Encode()
				target, err = endpointURL(u.String(), "/speech-to-text")
			}
		}
	default:
		suffix := "/chat/completions"
		switch p.Protocol {
		case "openai-responses":
			suffix = "/responses"
		case "anthropic":
			suffix = "/messages"
		case "openai-transcription":
			suffix = "/audio/transcriptions"
		case "stepfun-asr":
			suffix = "/audio/asr/sse"
		case "ollama":
			suffix = "/api/chat"
			if strings.HasSuffix(strings.TrimRight(p.Endpoint, "/"), "/api") {
				suffix = "/chat"
			}
		}
		target, err = endpointURL(p.Endpoint, suffix)
	}
	if err != nil {
		return p.Endpoint
	}
	return target
}
