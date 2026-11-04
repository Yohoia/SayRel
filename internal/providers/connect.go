package providers

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"time"
)

// ProviderTestResult mirrors ProviderTestResult.
type ProviderTestResult struct {
	OK        bool
	Message   string
	LatencyMs int64
}

// TestProvider mirrors testProvider: verify a provider and model with a
// minimal request. Refinement sends "Reply with OK."; transcription sends
// 200ms of silence. Unlike the processing paths, failures are folded into
// the result rather than returned, exactly like the original.
func TestProvider(ctx context.Context, p Profile, model string) ProviderTestResult {
	started := time.Now()
	elapsed := func() int64 { return time.Since(started).Milliseconds() }
	if ctx == nil {
		ctx = context.Background()
	}
	if !contains(p.Models, model) {
		return ProviderTestResult{OK: false, Message: "Add the test model to this provider first", LatencyMs: elapsed()}
	}

	var err error
	if p.Service == ServiceRefinement {
		_, err = CompleteChat(ctx, p, model, []ChatMessage{{Role: "user", Content: "Reply with OK."}}, "general")
	} else {
		// 3200 samples at 16 kHz is 200ms of silence, matching the original
		// testProvider payload.
		req := TranscriptionRequest{
			PCM:        make([]float32, 3200),
			SampleRate: 16000,
			DurationMs: 200,
			Mode:       "voice_transcript",
		}
		_, err = TranscribeProfile(ctx, p, model, req, true)
	}
	if err != nil {
		return ProviderTestResult{OK: false, Message: err.Error(), LatencyMs: elapsed()}
	}
	return ProviderTestResult{OK: true, Message: "Connected. The model is available.", LatencyMs: elapsed()}
}

var reModelsSuffix = regexp.MustCompile(`/(?:chat/completions|responses|messages)$`)

// ListProviderModels mirrors listProviderModels for the first version's
// protocols: transcription profiles reuse their configured models, and
// OpenAI-compatible refinement profiles fetch GET /models.
func ListProviderModels(ctx context.Context, p Profile) ([]string, error) {
	if p.Service == ServiceTranscription {
		return append([]string(nil), p.Models...), nil
	}
	if p.Protocol != "openai-chat" && p.Protocol != "openai-responses" {
		return nil, providerError("Select a supported language model protocol")
	}

	base, err := endpointURL(p.Endpoint, "/models")
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, providerError("Enter a valid API base URL")
	}
	// Listing always targets the collection, including when a full request
	// URL was entered.
	u.Path = reModelsSuffix.ReplaceAllString(u.Path, "/models")

	models := []string{}
	err = withProviderRequest(ctx, func(reqCtx context.Context) error {
		httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, u.String(), nil)
		if err != nil {
			return err
		}
		if b := bearer(p.APIKey); b != "" {
			httpReq.Header.Set("Authorization", b)
		}
		resp, err := http.DefaultClient.Do(httpReq)
		if err != nil {
			return err
		}
		data, err := responseJSON(resp)
		if err != nil {
			return err
		}
		var reply struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := unmarshal(data, &reply); err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, m := range reply.Data {
			if m.ID != "" && !seen[m.ID] {
				seen[m.ID] = true
				models = append(models, m.ID)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(models)
	return models, nil
}
