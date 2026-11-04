// Package providers ports SayRel's provider layer to Go. Only the first
// version's protocols are implemented: qwen-asr transcription and
// openai-chat refinement. Shapes, fields, prompts and endpoints mirror
// src/main/services/providers and src/shared/providers.
package providers

import (
	"errors"
	"regexp"
	"strings"
)

// Service mirrors ProviderService.
type Service string

const (
	ServiceTranscription Service = "transcription"
	ServiceRefinement    Service = "refinement"
)

// Profile mirrors the subset of ProviderProfile the first version uses.
type Profile struct {
	ID           string
	PresetID     string
	Name         string
	Enabled      bool
	Endpoint     string
	APIKey       string
	Models       []string
	Service      Service
	Protocol     string
	ThinkingMode string // auto | enabled | disabled
	AppID        string
	AccessToken  string
	ResourceID   string
	APIVersion   string
}

// Selection mirrors ProviderSelection.
type Selection struct {
	ProviderID string
	Model      string
}

// ServiceProviders mirrors the serviceProviders state.
type ServiceProviders struct {
	Profiles      []Profile
	Transcription *Selection
	Refinement    *Selection
}

// SelectedProvider mirrors selectedProvider: returns the enabled profile and
// model chosen for the service. ok is false when no selection is stored for
// the service. An error is returned only when a stored selection references a
// profile that is missing, disabled, or missing the chosen model.
func SelectedProvider(state ServiceProviders, service Service) (Profile, string, bool, error) {
	var choice *Selection
	switch service {
	case ServiceTranscription:
		choice = state.Transcription
	case ServiceRefinement:
		choice = state.Refinement
	}
	if choice == nil {
		return Profile{}, "", false, nil
	}
	for _, p := range state.Profiles {
		if p.ID == choice.ProviderID && p.Service == service && p.Enabled && contains(p.Models, choice.Model) {
			return p, choice.Model, true, nil
		}
	}
	return Profile{}, "", false, errors.New("The default model is unavailable. Select another model in Providers.")
}

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

var (
	reQwenMessage   = regexp.MustCompile(`^qwen-audio-[\d.]+-asr-flash-message$`)
	reQwenStreaming = regexp.MustCompile(`^qwen-audio-[\d.]+-asr-flash-streaming$`)
	reQwenBatch     = regexp.MustCompile(`^(?:fun-asr-flash|qwen-audio-[\d.]+-asr-flash)`)
)

// QwenAsrRoute mirrors qwenAsrRoute: classifies a Qwen ASR model into the
// DashScope transport it needs.
func QwenAsrRoute(model string) string {
	if reQwenMessage.MatchString(model) {
		return "message"
	}
	if reQwenStreaming.MatchString(model) {
		return "streaming"
	}
	if reQwenBatch.MatchString(model) && !strings.Contains(model, "realtime") {
		return "batch"
	}
	if strings.HasPrefix(model, "fun-asr") {
		return "task"
	}
	return "realtime"
}
