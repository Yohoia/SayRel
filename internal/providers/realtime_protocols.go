package providers

// Additional realtime state machines ported from SayRel/realtime.ts.
import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"regexp"
	"strings"
)

type sonioxSession struct {
	model                  string
	req                    TranscriptionRequest
	apiKey, text, language string
}

func (s *sonioxSession) Begin(send Send) error {
	b := map[string]any{"model": s.model, "audio_format": "pcm_s16le", "sample_rate": 16000, "num_channels": 1}
	if s.apiKey != "" {
		b["api_key"] = s.apiKey
	}
	if s.req.Language != nil {
		b["language_hints"] = []string{*s.req.Language}
	} else if len(s.req.Languages) > 0 {
		b["language_hints"] = s.req.Languages
	}
	if len(s.req.Dictionary) > 0 {
		b["context"] = map[string]any{"terms": s.req.Dictionary}
	}
	raw, _ := json.Marshal(b)
	return send(TextMessage, raw)
}
func (s *sonioxSession) Receive(data []byte) (SessionUpdate, error) {
	var e struct {
		Tokens *[]struct {
			Text              *string
			Final             *bool `json:"is_final"`
			Language          string
			TranslationStatus string `json:"translation_status"`
		}
		Finished  *bool
		ErrorCode any `json:"error_code"`
	}
	if json.Unmarshal(data, &e) != nil {
		return SessionUpdate{}, malformedError()
	}
	if e.ErrorCode != nil {
		return SessionUpdate{}, serviceFailure(e.ErrorCode)
	}
	if e.Tokens == nil && e.Finished == nil {
		return SessionUpdate{}, malformedError()
	}
	partial := ""
	if e.Tokens != nil {
		for _, t := range *e.Tokens {
			if t.Text == nil || t.Final == nil {
				return SessionUpdate{}, malformedError()
			}
			if t.TranslationStatus == "translation" || *t.Text == "<end>" || *t.Text == "<fin>" {
				continue
			}
			if *t.Final {
				s.text += *t.Text
				if t.Language != "" {
					s.language = t.Language
				}
			} else {
				partial += *t.Text
			}
		}
	}
	result := s.text + partial
	return SessionUpdate{Done: e.Finished != nil && *e.Finished, Partial: &result}, nil
}
func (s *sonioxSession) Audio(data []byte, _ bool, send Send) error { return send(BinaryMessage, data) }
func (s *sonioxSession) Finish(send Send) error                     { return send(TextMessage, []byte{}) }
func (s *sonioxSession) Result() (SessionResult, error) {
	return SessionResult{Text: s.text, DetectedLanguage: s.language}, nil
}

type elevenSession struct{ text string }

func (s *elevenSession) Begin(Send) error { return nil }
func (s *elevenSession) Receive(data []byte) (SessionUpdate, error) {
	var e struct {
		Type string `json:"message_type"`
		Text *string
	}
	if json.Unmarshal(data, &e) != nil || e.Type == "" {
		return SessionUpdate{}, malformedError()
	}
	switch e.Type {
	case "session_started":
		return SessionUpdate{Ready: true}, nil
	case "partial_transcript":
		text := ""
		if e.Text != nil {
			text = *e.Text
		}
		return SessionUpdate{Partial: &text}, nil
	case "committed_transcript":
		if e.Text == nil {
			return SessionUpdate{}, malformedError()
		}
		s.text = *e.Text
		return SessionUpdate{Done: true}, nil
	case "warning", "committed_transcript_with_timestamps", "committed_transcript_entities", "edited_transcript":
		return SessionUpdate{}, nil
	default:
		return SessionUpdate{}, serviceFailure(e.Type)
	}
}
func (s *elevenSession) Audio(data []byte, _ bool, send Send) error {
	raw, _ := json.Marshal(map[string]any{"message_type": "input_audio_chunk", "audio_base_64": base64.StdEncoding.EncodeToString(data), "sample_rate": 16000})
	return send(TextMessage, raw)
}
func (s *elevenSession) Finish(send Send) error {
	raw, _ := json.Marshal(map[string]any{"message_type": "input_audio_chunk", "audio_base_64": "", "sample_rate": 16000, "commit": true})
	return send(TextMessage, raw)
}
func (s *elevenSession) Result() (SessionResult, error) { return SessionResult{Text: s.text}, nil }

func volcPacket(kind, sequence int, last bool, payload []byte) []byte {
	var b bytes.Buffer
	writer := gzip.NewWriter(&b)
	_, _ = writer.Write(payload)
	_ = writer.Close()
	header := make([]byte, 12)
	header[0] = 0x11
	header[1] = byte(kind<<4) | 1
	if last {
		header[1] = byte(kind<<4) | 3
		sequence = -sequence
	}
	header[2] = 1
	if kind == 1 {
		header[2] = 0x11
	}
	binary.BigEndian.PutUint32(header[4:], uint32(int32(sequence)))
	binary.BigEndian.PutUint32(header[8:], uint32(b.Len()))
	return append(header, b.Bytes()...)
}

type volcSession struct {
	req      TranscriptionRequest
	sequence int
	text     string
}

func (s *volcSession) Begin(send Send) error {
	request := map[string]any{"model_name": "bigmodel", "enable_itn": true, "enable_punc": true, "show_utterances": true, "result_type": "full"}
	if len(s.req.Dictionary) > 0 {
		words := []any{}
		for _, word := range s.req.Dictionary {
			words = append(words, map[string]string{"word": word})
		}
		context, _ := json.Marshal(map[string]any{"hotwords": words})
		request["corpus"] = map[string]string{"context": string(context)}
	}
	raw, _ := json.Marshal(map[string]any{"user": map[string]string{"uid": "sayrel"}, "audio": map[string]any{"format": "pcm", "codec": "raw", "rate": 16000, "bits": 16, "channel": 1}, "request": request})
	packet := volcPacket(1, s.sequence, false, raw)
	s.sequence++
	return send(BinaryMessage, packet)
}
func (s *volcSession) Receive(data []byte) (SessionUpdate, error) {
	if len(data) < 8 || data[0]>>4 != 1 {
		return SessionUpdate{}, malformedError()
	}
	kind, flags, serialization, compression := data[1]>>4, data[1]&15, data[2]>>4, data[2]&15
	offset := int(data[0]&15) * 4
	if offset < 4 || offset > len(data) {
		return SessionUpdate{}, malformedError()
	}
	if flags&1 != 0 {
		offset += 4
	}
	if flags&4 != 0 {
		offset += 4
	}
	needed := 4
	if kind == 15 {
		needed = 8
	}
	if (kind != 9 && kind != 15) || offset+needed > len(data) {
		return SessionUpdate{}, malformedError()
	}
	if kind == 15 {
		return SessionUpdate{}, serviceFailure(binary.BigEndian.Uint32(data[offset:]))
	}
	size := int(binary.BigEndian.Uint32(data[offset:]))
	offset += 4
	if size != len(data)-offset || compression > 1 || serialization != 1 {
		return SessionUpdate{}, malformedError()
	}
	payload := data[offset:]
	if compression == 1 {
		reader, err := gzip.NewReader(bytes.NewReader(payload))
		if err != nil {
			return SessionUpdate{}, malformedError()
		}
		decoded, err := io.ReadAll(io.LimitReader(reader, 8*1024*1024+1))
		_ = reader.Close()
		if err != nil || len(decoded) > 8*1024*1024 {
			return SessionUpdate{}, malformedError()
		}
		payload = decoded
	}
	var result struct {
		Code   *int
		Result json.RawMessage
	}
	if json.Unmarshal(payload, &result) != nil {
		return SessionUpdate{}, malformedError()
	}
	if result.Code != nil && *result.Code != 0 && *result.Code != 1000 && *result.Code != 20000000 {
		return SessionUpdate{}, serviceFailure(*result.Code)
	}
	if len(result.Result) > 0 && string(result.Result) != "null" {
		var single struct{ Text *string }
		if result.Result[0] == '[' {
			var many []struct{ Text string }
			if json.Unmarshal(result.Result, &many) != nil {
				return SessionUpdate{}, malformedError()
			}
			s.text = ""
			for _, v := range many {
				s.text += v.Text
			}
		} else {
			if json.Unmarshal(result.Result, &single) != nil {
				return SessionUpdate{}, malformedError()
			}
			if single.Text != nil {
				s.text = *single.Text
			}
		}
	}
	text := s.text
	return SessionUpdate{Ready: true, Done: flags&2 != 0, Partial: &text}, nil
}
func (s *volcSession) Audio(data []byte, last bool, send Send) error {
	packet := volcPacket(2, s.sequence, last, data)
	s.sequence++
	return send(BinaryMessage, packet)
}
func (s *volcSession) Finish(Send) error              { return nil }
func (s *volcSession) FinishLive(send Send) error     { return s.Audio(nil, true, send) }
func (s *volcSession) Result() (SessionResult, error) { return SessionResult{Text: s.text}, nil }

var reVolcPath = regexp.MustCompile(`/api/v3/(?:plan/)?sauc/bigmodel(?:_nostream|_async)?/?$`)
var reVolcModel = regexp.MustCompile(`bigmodel(?:_nostream|_async)?/?$`)

func realtimeConfiguration(p Profile, model string, req TranscriptionRequest) (string, map[string]string, RealtimeProtocol, int, bool, error) {
	if p.Protocol == "qwen-asr" {
		target, headers, session, rate, err := qwenRealtimeConfig(p, model, req)
		return target, headers, session, rate, false, err
	}
	path := "/v1/realtime"
	switch p.Protocol {
	case "soniox":
		path = "/transcribe-websocket"
	case "elevenlabs":
		path = "/v1/speech-to-text/realtime"
	case "volcengine-asr":
		path = "/api/v3/sauc/bigmodel_nostream"
	}
	u, err := websocketURL(p.Endpoint, path)
	if err != nil {
		return "", nil, nil, 0, false, err
	}
	headers := map[string]string{}
	var session RealtimeProtocol
	rate, ready := 16000, false
	q := u.Query()
	switch p.Protocol {
	case "openai-realtime":
		q.Set("intent", "transcription")
		headers["Authorization"] = bearer(p.APIKey)
		session = newQwenSession(model, req, true)
		rate = 24000
	case "soniox":
		headers["Authorization"] = bearer(p.APIKey)
		session = &sonioxSession{model: model, req: req, apiKey: p.APIKey}
		ready = true
	case "elevenlabs":
		q.Set("model_id", model)
		q.Set("audio_format", "pcm_16000")
		q.Set("commit_strategy", "manual")
		if req.Language != nil {
			q.Set("language_code", *req.Language)
		}
		headers["xi-api-key"] = p.APIKey
		session = &elevenSession{}
	case "volcengine-asr":
		if model != "bigmodel" && model != "bigmodel_nostream" && model != "bigmodel_async" {
			return "", nil, nil, 0, false, providerError("Volcengine requires bigmodel, bigmodel_nostream, or bigmodel_async")
		}
		if reVolcPath.MatchString(u.Path) {
			u.Path = reVolcModel.ReplaceAllString(u.Path, model)
		}
		ready = strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/bigmodel_async")
		id := newUUID()
		resource := p.ResourceID
		if resource == "" {
			resource = "volc.bigasr.sauc.duration"
		}
		headers["X-Api-Resource-Id"] = resource
		headers["X-Api-Connect-Id"] = id
		headers["X-Api-Request-Id"] = id
		if p.APIKey != "" {
			headers["X-Api-Key"] = p.APIKey
		} else {
			headers["X-Api-App-Key"] = p.AppID
			headers["X-Api-Access-Key"] = p.AccessToken
		}
		session = &volcSession{req: req, sequence: 1}
	default:
		return "", nil, nil, 0, false, providerError("This protocol does not support realtime transcription")
	}
	u.RawQuery = q.Encode()
	return u.String(), headers, session, rate, ready, nil
}
