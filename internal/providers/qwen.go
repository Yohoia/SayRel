package providers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// TranscriptionRequest mirrors the subset of TranscriptionRequest used by
// the qwen-asr batch path.
type TranscriptionRequest struct {
	PCM            []float32
	SampleRate     int
	DurationMs     int64
	Language       *string
	Languages      []string
	Dictionary     []string
	Mode           string
	ProviderPolish bool
}

// TranscriptionResult mirrors TranscriptionResult.
type TranscriptionResult struct {
	Text             string
	DetectedLanguage string
	Provider         string
	ProviderPolish   bool
}

var (
	reQwenWSRoute = regexp.MustCompile(`/api-ws/v1/(?:realtime|inference)/?$`)
	reQwenAPIV1   = regexp.MustCompile(`/api/v1/?$`)
)

const qwenGenerationPath = "/api/v1/services/aigc/multimodal-generation/generation"

// websocketURL mirrors websocketUrl: validate the endpoint and normalize its
// scheme to ws/wss, assigning defaultPath when the path is empty.
func websocketURL(endpoint, defaultPath string) (*url.URL, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.User != nil {
		return nil, providerError("The realtime URL must use WebSocket or HTTP")
	}
	switch u.Scheme {
	case "ws", "wss", "http", "https":
	default:
		return nil, providerError("The realtime URL must use WebSocket or HTTP")
	}
	if u.Scheme == "https" || u.Scheme == "wss" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = defaultPath
	}
	return u, nil
}

// qwenBatchURL mirrors the URL construction in qwenBatch: the realtime
// WebSocket endpoint rewritten to the HTTP generation endpoint, including a
// bare /api/v1/ base.
func qwenBatchURL(endpoint string) (string, error) {
	u, err := websocketURL(endpoint, "/api-ws/v1/realtime")
	if err != nil {
		return "", err
	}
	if u.Scheme == "wss" {
		u.Scheme = "https"
	} else {
		u.Scheme = "http"
	}
	path := u.Path
	if reQwenWSRoute.MatchString(path) {
		path = qwenGenerationPath
	} else if reQwenAPIV1.MatchString(path) {
		path = reQwenAPIV1.ReplaceAllString(path, qwenGenerationPath)
	}
	u.Path = path
	q := u.Query()
	q.Del("model")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// funFlashURL mirrors the URL construction in funFlash: only the realtime
// WebSocket route or a bare root is rewritten, never a /api/v1/ base.
func funFlashURL(endpoint string) (string, error) {
	u, err := websocketURL(endpoint, "/")
	if err != nil {
		return "", err
	}
	if u.Scheme == "wss" {
		u.Scheme = "https"
	} else {
		u.Scheme = "http"
	}
	if reQwenWSRoute.MatchString(u.Path) || u.Path == "/" {
		u.Path = qwenGenerationPath
	}
	q := u.Query()
	q.Del("model")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// audioSamples mirrors audioSamples: resample float32 PCM to targetRate and
// encode as int16 LE.
func audioSamples(pcm []float32, sampleRate, targetRate int) ([]byte, error) {
	if len(pcm) == 0 || sampleRate <= 0 {
		return nil, providerError("No PCM audio is available for realtime transcription")
	}
	for _, s := range pcm {
		if math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) {
			return nil, providerError("The recording contains invalid audio samples")
		}
	}
	if sampleRate == targetRate {
		return pcm16(pcm), nil
	}
	ratio := float64(sampleRate) / float64(targetRate)
	n := int(math.Max(1, math.Round(float64(len(pcm))/ratio)))
	samples := make([]float32, n)
	for i := 0; i < n; i++ {
		if ratio > 1 {
			start := math.Min(float64(i)*ratio, float64(len(pcm)-1))
			end := math.Min(float64(i+1)*ratio, float64(len(pcm)))
			sum := 0.0
			for j := int(math.Floor(start)); j < int(math.Ceil(end)); j++ {
				sum += float64(pcm[j]) * (math.Min(float64(j+1), end) - math.Max(float64(j), start))
			}
			samples[i] = float32(sum / (end - start))
		} else {
			position := math.Min(float64(i)*ratio, float64(len(pcm)-1))
			left := int(math.Floor(position))
			right := left + 1
			if right >= len(pcm) {
				right = len(pcm) - 1
			}
			samples[i] = pcm[left] + (pcm[right]-pcm[left])*float32(position-float64(left))
		}
	}
	return pcm16(samples), nil
}

// pcm16ToFloat32 mirrors the readInt16LE loop: decode int16 LE samples back
// into normalized floats.
func pcm16ToFloat32(audio []byte) []float32 {
	out := make([]float32, len(audio)/2)
	for i := range out {
		out[i] = float32(int16(binary.LittleEndian.Uint16(audio[i*2:]))) / 32768
	}
	return out
}

type qwenBatchReply struct {
	Output struct {
		Choices []struct {
			FinishReason string `json:"finish_reason"`
			Message      struct {
				Content []struct {
					Text string `json:"text"`
				} `json:"content"`
				Annotations []struct {
					Type     string  `json:"type"`
					Language *string `json:"language"`
				} `json:"annotations"`
			} `json:"message"`
		} `json:"choices"`
	} `json:"output"`
}

// qwenBatch mirrors qwenBatch: Qwen's multimodal generation endpoint fed a
// WAV data URL rebuilt from the int16 samples.
func qwenBatch(ctx context.Context, p Profile, model string, req TranscriptionRequest, audio []byte) (string, *string, error) {
	u, err := qwenBatchURL(p.Endpoint)
	if err != nil {
		return "", nil, err
	}
	wav := wavAudio(pcm16ToFloat32(audio), 16000)
	asrOptions := map[string]any{"enable_itn": false}
	if req.Language != nil {
		asrOptions["language"] = *req.Language
	}
	body := map[string]any{
		"model": model,
		"input": map[string]any{
			"messages": []map[string]any{{
				"role":    "user",
				"content": []map[string]any{{"audio": "data:audio/wav;base64," + base64.StdEncoding.EncodeToString(wav)}},
			}},
		},
		"parameters": map[string]any{"result_format": "message", "asr_options": asrOptions},
	}
	raw, _ := json.Marshal(body)
	var outText string
	var outLang *string
	err = withProviderRequest(ctx, func(reqCtx context.Context) error {
		httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, u, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("X-DashScope-SSE", "disable")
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
		var reply qwenBatchReply
		if err := unmarshal(data, &reply); err != nil {
			return err
		}
		if len(reply.Output.Choices) == 0 {
			return providerError("The transcription provider returned an empty result.")
		}
		for _, choice := range reply.Output.Choices {
			if choice.FinishReason != "stop" {
				return providerError("The transcription provider did not finish the complete transcript. Try again or select another model.")
			}
		}
		message := reply.Output.Choices[0].Message
		var parts []string
		for _, c := range message.Content {
			parts = append(parts, c.Text)
		}
		for _, a := range message.Annotations {
			if a.Type == "audio_info" && a.Language != nil {
				outLang = a.Language
				break
			}
		}
		outText = joinParts(parts)
		return nil
	})
	return outText, outLang, err
}

type flashReply struct {
	Output struct {
		Text   *string `json:"text"`
		Output *struct {
			Sentence *struct {
				Text *string `json:"text"`
			} `json:"sentence"`
		} `json:"output"`
	} `json:"output"`
}

// funFlash mirrors funFlash for the qwen-asr batch route.
func funFlash(ctx context.Context, p Profile, model string, req TranscriptionRequest) (string, error) {
	audio, err := audioSamples(req.PCM, req.SampleRate, 16000)
	if err != nil {
		return "", err
	}
	if len(audio) > 16000*2*300 {
		return "", providerError("Fun-ASR Flash recordings cannot exceed 5 minutes")
	}
	u, err := funFlashURL(p.Endpoint)
	if err != nil {
		return "", err
	}
	wav := wavAudio(pcm16ToFloat32(audio), 16000)
	parameters := map[string]any{"format": "wav", "sample_rate": "16000"}
	if req.Language != nil {
		parameters["language"] = *req.Language
	}
	if len(req.Dictionary) > 0 {
		vocab := map[string]int{}
		for _, w := range req.Dictionary {
			vocab[w] = 5
		}
		parameters["vocabulary"] = vocab
	}
	body := map[string]any{
		"model": model,
		"input": map[string]any{
			"messages": []map[string]any{{
				"role":    "user",
				"content": []map[string]any{{"type": "input_audio", "input_audio": map[string]any{"data": "data:audio/wav;base64," + base64.StdEncoding.EncodeToString(wav)}}},
			}},
		},
		"parameters": parameters,
	}
	raw, _ := json.Marshal(body)
	var text string
	err = withProviderRequest(ctx, func(reqCtx context.Context) error {
		httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, u, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		httpReq.Header.Set("Content-Type", "application/json")
		httpReq.Header.Set("X-DashScope-SSE", "disable")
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
		var reply flashReply
		if err := unmarshal(data, &reply); err != nil {
			return err
		}
		var textValue *string
		if reply.Output.Text != nil {
			textValue = reply.Output.Text
		} else if reply.Output.Output != nil && reply.Output.Output.Sentence != nil {
			textValue = reply.Output.Output.Sentence.Text
		}
		if textValue == nil {
			return providerError("The realtime transcription provider returned an invalid protocol message")
		}
		text = *textValue
		return nil
	})
	return text, err
}

func joinParts(parts []string) string {
	out := ""
	for _, p := range parts {
		out += p
	}
	return out
}

// Transcribe mirrors transcribeRealtime for the qwen-asr protocol. The HTTP
// batch paths are implemented; the realtime WebSocket path is ported next.
// The returned text is raw, matching transcribeRealtime before the
// normalize/outputText step applied by TranscribeProfile.
func Transcribe(ctx context.Context, p Profile, model string, req TranscriptionRequest) (TranscriptionResult, error) {
	if p.Protocol != "qwen-asr" {
		return TranscriptionResult{}, providerError("Select a supported transcription protocol")
	}
	if req.SampleRate == 0 {
		req.SampleRate = 16000
	}

	if model == "qwen3-asr-flash" {
		audio, err := audioSamples(req.PCM, req.SampleRate, 16000)
		if err != nil {
			return TranscriptionResult{}, err
		}
		if 4*((len(audio)+44+2)/3) <= 10*1024*1024 {
			text, lang, err := qwenBatch(ctx, p, model, req, audio)
			if err != nil {
				return TranscriptionResult{}, err
			}
			return transcriptionResult(text, lang, req, p), nil
		}
		// Oversized clips fall through to the realtime transport.
	}

	if QwenAsrRoute(model) == "batch" {
		text, err := funFlash(ctx, p, model, req)
		if err != nil {
			return TranscriptionResult{}, err
		}
		return transcriptionResult(text, nil, req, p), nil
	}

	return runRealtime(ctx, p, model, req)
}

func transcriptionResult(text string, lang *string, req TranscriptionRequest, p Profile) TranscriptionResult {
	detected := ""
	if lang != nil {
		detected = *lang
	} else if req.Language != nil {
		detected = *req.Language
	}
	return TranscriptionResult{Text: text, DetectedLanguage: detected, Provider: p.ID}
}

// TranscribeProfile mirrors the realtime branch of transcribeProfile for the
// qwen-asr protocol, applying the allowEmpty trim or normalize/outputText
// step after the raw transcription.
func TranscribeProfile(ctx context.Context, p Profile, model string, req TranscriptionRequest, allowEmpty bool) (TranscriptionResult, error) {
	if p.Service != ServiceTranscription {
		return TranscriptionResult{}, providerError("Select a transcription provider")
	}
	result, err := Transcribe(ctx, p, model, req)
	if err != nil {
		return result, err
	}
	if allowEmpty {
		result.Text = strings.TrimSpace(result.Text)
		return result, nil
	}
	text, err := outputText(normalizeText(result.Text))
	if err != nil {
		return result, err
	}
	result.Text = text
	return result, nil
}
