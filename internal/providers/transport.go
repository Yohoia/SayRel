package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// ProviderError mirrors the original ProviderError sentinel class.
type ProviderError struct{ msg string }

func (e *ProviderError) Error() string { return e.msg }

func providerError(msg string) *ProviderError { return &ProviderError{msg: msg} }

var (
	reKnownEndpoint   = regexp.MustCompile(`/(?:chat/completions|responses|messages|audio/transcriptions|audio/asr(?:/sse)?|speech-to-text|models|tags|chat|generateContent)$`)
	reGenerateContent = regexp.MustCompile(`:generateContent$`)
)

// endpointURL mirrors endpointUrl: append suffix unless the path already ends
// with a known API route.
func endpointURL(base, suffix string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", errors.New("The API base URL must use HTTP or HTTPS")
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", errors.New("The API base URL must use HTTP or HTTPS")
	}
	path := strings.TrimRight(u.Path, "/")
	if !reKnownEndpoint.MatchString(path) && !reGenerateContent.MatchString(path) {
		path += suffix
	}
	u.Path = path
	return u.String(), nil
}

func bearer(key string) string {
	if key == "" {
		return ""
	}
	return "Bearer " + key
}

// responseJSON mirrors responseJson: enforce HTTP success and read the body.
func responseJSON(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		io.Copy(io.Discard, resp.Body)
		return nil, providerError(fmt.Sprintf("Provider request failed (HTTP %d). Check credentials, model, and API base URL.", resp.StatusCode))
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, providerError("The provider returned invalid JSON")
	}
	return body, nil
}

// outputText mirrors outputText.
func outputText(value string) (string, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return "", providerError("The provider returned an empty result. Try again or select another model.")
	}
	return text, nil
}

// withProviderRequest mirrors withProviderRequest: a 60s timeout around the
// request, translating transport errors into user-facing messages.
func withProviderRequest(ctx context.Context, run func(ctx context.Context) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := 60 * time.Second
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	err := run(reqCtx)
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return errors.New("Request cancelled")
	}
	if errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
		return errors.New("The provider request timed out. Check the URL and network.")
	}
	var pe *ProviderError
	if errors.As(err, &pe) {
		return err
	}
	return errors.New("Could not connect to the provider. Check the URL, network, and response format.")
}

func unmarshal(body []byte, dst any) error {
	if err := json.Unmarshal(body, dst); err != nil {
		return providerError("The response does not match the selected protocol. Check the protocol and API base URL.")
	}
	return nil
}
