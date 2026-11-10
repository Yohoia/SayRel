package providers

// Port of SayRel providers/chat.ts and shared/providerEndpoints.ts.
import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
)

var reModelCollection = regexp.MustCompile(`/models(?:/[^/]+)?$`)
var reAzureDeployment = regexp.MustCompile(`/deployments/[^/]+(?:/chat/completions)?$`)

func geminiURL(endpoint, model string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
		return "", providerError("The API base URL must use HTTP or HTTPS without credentials or a fragment")
	}
	path := strings.TrimRight(u.Path, "/")
	if reModelCollection.MatchString(path) {
		path = reModelCollection.ReplaceAllString(path, "/models")
	} else {
		if path == "" {
			path = "/v1beta"
		}
		path += "/models"
	}
	if model != "" {
		path += "/" + model + ":generateContent"
	}
	u.Path = path
	if model != "" {
		prefix := strings.TrimSuffix(path, "/"+model+":generateContent")
		u.RawPath = (&url.URL{Path: prefix}).EscapedPath() + "/" + url.PathEscape(model) + ":generateContent"
	}
	return u.String(), nil
}

func azureURL(endpoint, model, version string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
		return "", providerError("The API base URL must use HTTP or HTTPS without credentials or a fragment")
	}
	path := strings.TrimRight(u.Path, "/")
	deployment := "/deployments/" + model + "/chat/completions"
	if reAzureDeployment.MatchString(path) {
		path = reAzureDeployment.ReplaceAllString(path, deployment)
	} else {
		path = strings.TrimSuffix(path, "/chat/completions")
		if !strings.HasSuffix(path, "/openai") {
			path += "/openai"
		}
		path += deployment
	}
	u.Path = path
	if i := strings.LastIndex(path, "/deployments/"); i >= 0 {
		u.RawPath = (&url.URL{Path: path[:i+len("/deployments/")]}).EscapedPath() + url.PathEscape(model) + "/chat/completions"
	}
	q := u.Query()
	if version == "" {
		version = q.Get("api-version")
	}
	if version == "" {
		version = "2024-10-21"
	}
	q.Set("api-version", version)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func protocolJSON(ctx context.Context, method, target string, headers map[string]string, body any) ([]byte, error) {
	var raw []byte
	var err error
	if body != nil {
		raw, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	return responseJSON(resp)
}

func completeOtherChat(ctx context.Context, p Profile, model string, messages []ChatMessage, purpose string) (string, error) {
	var result string
	err := withProviderRequest(ctx, func(ctx context.Context) error {
		headers := map[string]string{}
		var target string
		var body any
		var err error
		system := []string{}
		ordinary := []ChatMessage{}
		for _, m := range messages {
			if m.Role == "system" {
				system = append(system, m.Content)
			} else {
				ordinary = append(ordinary, m)
			}
		}
		switch p.Protocol {
		case "anthropic":
			target, err = endpointURL(p.Endpoint, "/messages")
			headers["x-api-key"] = p.APIKey
			headers["anthropic-version"] = "2023-06-01"
			body = map[string]any{"model": model, "max_tokens": 4096, "system": strings.Join(system, "\n"), "messages": ordinary}
		case "gemini":
			target, err = geminiURL(p.Endpoint, model)
			headers["x-goog-api-key"] = p.APIKey
			contents := []any{}
			for _, m := range ordinary {
				role := m.Role
				if role == "assistant" {
					role = "model"
				}
				contents = append(contents, map[string]any{"role": role, "parts": []any{map[string]any{"text": m.Content}}})
			}
			b := map[string]any{"contents": contents}
			if len(system) > 0 {
				parts := []any{}
				for _, s := range system {
					parts = append(parts, map[string]any{"text": s})
				}
				b["systemInstruction"] = map[string]any{"parts": parts}
			}
			body = b
		case "ollama":
			suffix := "/api/chat"
			if strings.HasSuffix(strings.TrimRight(p.Endpoint, "/"), "/api") {
				suffix = "/chat"
			}
			target, err = endpointURL(p.Endpoint, suffix)
			headers["Authorization"] = bearer(p.APIKey)
			body = map[string]any{"model": model, "messages": messages, "stream": false}
		case "azure-openai":
			target, err = azureURL(p.Endpoint, model, p.APIVersion)
			headers["api-key"] = p.APIKey
			body = map[string]any{"messages": messages, "temperature": 0.2}
		case "openai-responses":
			target, err = endpointURL(p.Endpoint, "/responses")
			headers["Authorization"] = bearer(p.APIKey)
			body = map[string]any{"model": model, "input": messages, "stream": false}
		default:
			return providerError("Select a supported language model protocol")
		}
		if err != nil {
			return err
		}
		if purpose == "hotword-learning" {
			if b, ok := body.(map[string]any); ok {
				switch p.Protocol {
				case "anthropic", "azure-openai":
					b["max_tokens"] = 2048
				}
			}
		}

		data, err := protocolJSON(ctx, http.MethodPost, target, headers, body)
		if err != nil {
			return err
		}
		result, err = parseOtherChat(p.Protocol, data)
		return err
	})
	return result, err
}

func finished(reason json.RawMessage, allowed ...string) error {
	if len(reason) == 0 {
		return nil
	}
	var value string
	if json.Unmarshal(reason, &value) != nil || string(reason) == "null" || !slices.Contains(allowed, value) {
		return providerError("The provider did not finish the result. It may have reached an output limit, been blocked, or requested a tool. Try again or select another model.")
	}
	return nil
}

func rejectTool() error {
	return providerError("The provider requested a tool instead of returning a complete text result. Select another model or try again.")
}
func rejected() error {
	return providerError("The provider refused the request. Revise the text or select another model.")
}

func parseOtherChat(protocol string, data []byte) (string, error) {
	text := ""
	switch protocol {
	case "anthropic":
		var r struct {
			Reason  json.RawMessage               `json:"stop_reason"`
			Content []struct{ Type, Text string } `json:"content"`
		}
		if err := unmarshal(data, &r); err != nil {
			return "", err
		}
		if err := finished(r.Reason, "end_turn", "stop_sequence"); err != nil {
			return "", err
		}
		for _, part := range r.Content {
			if part.Type == "text" {
				text += part.Text
			} else if part.Type != "thinking" && part.Type != "redacted_thinking" {
				return "", rejectTool()
			}
		}
	case "gemini":
		var r struct {
			PromptFeedback struct{ BlockReason string }
			Candidates     []struct {
				FinishReason json.RawMessage
				Content      struct {
					Parts []struct {
						Text                                                                string
						Thought                                                             bool
						FunctionCall, FunctionResponse, ExecutableCode, CodeExecutionResult any
					}
				}
			}
		}
		if err := unmarshal(data, &r); err != nil {
			return "", err
		}
		if r.PromptFeedback.BlockReason != "" {
			return "", rejected()
		}
		if len(r.Candidates) == 0 {
			return "", providerError("The provider returned no text candidate. Revise the text or select another model.")
		}
		candidate := r.Candidates[0]
		if err := finished(candidate.FinishReason, "STOP"); err != nil {
			return "", err
		}
		for _, part := range candidate.Content.Parts {
			if part.FunctionCall != nil || part.FunctionResponse != nil || part.ExecutableCode != nil || part.CodeExecutionResult != nil {
				return "", rejectTool()
			}
			if !part.Thought {
				text += part.Text
			}
		}
	case "ollama":
		var r struct {
			Done    *bool
			Reason  json.RawMessage `json:"done_reason"`
			Message struct {
				Content   string
				ToolCalls []any `json:"tool_calls"`
			}
		}
		if err := unmarshal(data, &r); err != nil {
			return "", err
		}
		if r.Done != nil && !*r.Done {
			return "", providerError("The provider did not finish the result.")
		}
		if err := finished(r.Reason, "stop"); err != nil {
			return "", err
		}
		if len(r.Message.ToolCalls) > 0 {
			return "", rejectTool()
		}
		text = r.Message.Content
	case "openai-responses":
		var r struct {
			Status            json.RawMessage
			Error, Incomplete any
			IncompleteDetails any     `json:"incomplete_details"`
			OutputText        *string `json:"output_text"`
			Output            []struct {
				Type    string
				Status  json.RawMessage
				Content []struct{ Type, Text string }
			}
		}
		if err := unmarshal(data, &r); err != nil {
			return "", err
		}
		if err := finished(r.Status, "completed"); err != nil {
			return "", err
		}
		if r.Error != nil || r.IncompleteDetails != nil {
			return "", providerError("The provider did not finish the result.")
		}
		for _, item := range r.Output {
			if err := finished(item.Status, "completed"); err != nil {
				return "", err
			}
			if item.Type != "message" && item.Type != "reasoning" {
				return "", rejectTool()
			}
			for _, part := range item.Content {
				if part.Type == "refusal" {
					return "", rejected()
				}
				if item.Type == "message" {
					if part.Type != "output_text" {
						return "", rejectTool()
					}
					text += part.Text
				}
			}
		}
		if r.OutputText != nil {
			text = *r.OutputText
		}
	case "azure-openai":
		var r openaiReply
		if err := unmarshal(data, &r); err != nil {
			return "", err
		}
		if len(r.Choices) == 0 {
			return "", providerError("The provider returned an empty result.")
		}
		choice := r.Choices[0]
		if err := finished(choice.FinishReason, "stop"); err != nil {
			return "", providerError("The provider did not finish the result.")
		}
		if choice.Message.Refusal != nil && *choice.Message.Refusal != "" {
			return "", rejected()
		}
		if len(choice.Message.ToolCalls) > 0 || choice.Message.FunctionCall != nil {
			return "", rejectTool()
		}
		if choice.Message.Content != nil {
			text = *choice.Message.Content
		}
	}
	return outputText(text)
}

func listOtherModels(ctx context.Context, p Profile) ([]string, error) {
	var out []string
	err := withProviderRequest(ctx, func(ctx context.Context) error {
		var target string
		var err error
		headers := map[string]string{}
		switch p.Protocol {
		case "gemini":
			target, err = geminiURL(p.Endpoint, "")
			headers["x-goog-api-key"] = p.APIKey
		case "anthropic":
			target, err = endpointURL(p.Endpoint, "/models")
			headers["x-api-key"] = p.APIKey
			headers["anthropic-version"] = "2023-06-01"
		case "ollama":
			suffix := "/api/tags"
			if strings.HasSuffix(strings.TrimRight(p.Endpoint, "/"), "/api") {
				suffix = "/tags"
			}
			target, err = endpointURL(p.Endpoint, suffix)
			headers["Authorization"] = bearer(p.APIKey)
		default:
			return providerError("Select a supported language model protocol")
		}
		if err != nil {
			return err
		}
		u, _ := url.Parse(target)
		u.Path = reModelsSuffix.ReplaceAllString(u.Path, "/models")
		if strings.HasSuffix(u.Path, "/api/chat") {
			u.Path = strings.TrimSuffix(u.Path, "/api/chat") + "/api/tags"
		}
		data, err := protocolJSON(ctx, http.MethodGet, u.String(), headers, nil)
		if err != nil {
			return err
		}
		var r struct {
			Models []struct {
				Name    string
				Methods []string `json:"supportedGenerationMethods"`
			}
			Data []struct{ ID string }
		}
		if err := unmarshal(data, &r); err != nil {
			return err
		}
		if p.Protocol == "anthropic" {
			for _, v := range r.Data {
				out = append(out, v.ID)
			}
		} else {
			for _, v := range r.Models {
				if p.Protocol == "gemini" && v.Methods != nil && !slices.Contains(v.Methods, "generateContent") {
					continue
				}
				out = append(out, strings.TrimPrefix(v.Name, "models/"))
			}
		}
		return nil
	})
	out = slices.DeleteFunc(out, func(v string) bool { return v == "" })
	slices.Sort(out)
	out = slices.Compact(out)
	return out, err
}
