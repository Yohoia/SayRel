package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// ChatMessage mirrors ChatMessage.
type ChatMessage struct {
	Role    string `json:"role"` // system | user | assistant
	Content string `json:"content"`
}

type openaiReply struct {
	Choices []struct {
		FinishReason json.RawMessage `json:"finish_reason"`
		Message      struct {
			Content      *string `json:"content"`
			Refusal      *string `json:"refusal"`
			ToolCalls    []any   `json:"tool_calls"`
			FunctionCall any     `json:"function_call"`
		} `json:"message"`
	} `json:"choices"`
}

// supportsDeepSeekThinking mirrors supportsDeepSeekThinking.
func supportsDeepSeekThinking(p Profile, model string) bool {
	return SupportsDeepSeekThinking(p, model)
}

func SupportsDeepSeekThinking(p Profile, model string) bool {
	if p.Service != ServiceRefinement || p.Protocol != "openai-chat" {
		return false
	}
	if model != "deepseek-flash" && model != "deepseek-v4-pro" {
		return false
	}
	u, err := url.Parse(p.Endpoint)
	if err != nil {
		return false
	}
	return u.Scheme == "https" && u.Hostname() == "api.deepseek.com" && u.Port() == "" && u.User == nil && u.Fragment == ""
}

// CompleteChat mirrors all refinement branches of SayRel completeChat.
func CompleteChat(ctx context.Context, p Profile, model string, messages []ChatMessage, purpose string) (string, error) {
	if p.Service != ServiceRefinement {
		return "", providerError("Select a language model provider")
	}
	if p.Protocol != "openai-chat" {
		return completeOtherChat(ctx, p, model, messages, purpose)
	}
	var text string
	err := withProviderRequest(ctx, func(reqCtx context.Context) error {
		u, err := endpointURL(p.Endpoint, "/chat/completions")
		if err != nil {
			return err
		}
		body := map[string]any{
			"model":       model,
			"messages":    messages,
			"temperature": 0.2,
			"stream":      false,
		}
		if purpose == "hotword-learning" {
			body["max_tokens"] = 2048
			switch u, _ := url.Parse(p.Endpoint); u.Hostname() {
			case "openrouter.ai":
				body["reasoning"] = map[string]any{"enabled": false}
			case "dashscope.aliyuncs.com", "dashscope-intl.aliyuncs.com", "dashscope-us.aliyuncs.com":
				body["enable_thinking"] = false
			}
			if supportsDeepSeekThinking(p, model) {
				body["thinking"] = map[string]any{"type": "disabled"}
			}
		} else if supportsDeepSeekThinking(p, model) {
			switch p.ThinkingMode {
			case "enabled":
				body["thinking"] = map[string]any{"type": "enabled"}
			case "disabled":
				body["thinking"] = map[string]any{"type": "disabled"}
			default:
				if purpose == "dictation" {
					body["thinking"] = map[string]any{"type": "enabled"}
					body["reasoning_effort"] = "low"
				}
			}
		}
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, u, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		req.Header.Set("content-type", "application/json")
		if b := bearer(p.APIKey); b != "" {
			req.Header.Set("Authorization", b)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		data, err := responseJSON(resp)
		if err != nil {
			return err
		}
		var reply openaiReply
		if err := unmarshal(data, &reply); err != nil {
			return err
		}
		if len(reply.Choices) == 0 {
			return providerError("The provider returned an empty result. Try again or select another model.")
		}
		choice := reply.Choices[0]
		if err := finished(choice.FinishReason, "stop"); err != nil {
			return providerError("The provider did not finish the result. It may have reached an output limit, been blocked, or requested a tool. Try again or select another model.")
		}
		if choice.Message.Refusal != nil && *choice.Message.Refusal != "" {
			return providerError("The provider refused the request. Revise the text or select another model.")
		}
		if len(choice.Message.ToolCalls) > 0 || choice.Message.FunctionCall != nil {
			return providerError("The provider requested a tool instead of returning a complete text result. Select another model or try again.")
		}
		if choice.Message.Content == nil {
			return providerError("The provider returned an empty result. Try again or select another model.")
		}
		text, err = outputText(*choice.Message.Content)
		return err
	})
	if err != nil {
		return "", err
	}
	return text, nil
}
