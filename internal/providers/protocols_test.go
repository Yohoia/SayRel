package providers

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestEntireSayRelCatalog(t *testing.T) {
	if len(Presets) != 33 {
		t.Fatalf("presets = %d", len(Presets))
	}
	counts := map[Service]int{}
	ids := map[string]bool{}
	for _, p := range Presets {
		if ids[p.ID] || p.ID == "" || p.Protocol == "" || p.Logo == "" {
			t.Fatalf("invalid preset: %+v", p)
		}
		ids[p.ID] = true
		counts[p.Service]++
		profile := p.Profile()
		if profile.Enabled {
			t.Fatal("unconfigured preset enabled")
		}
		if len(profile.Models) > 0 {
			profile.Models[0] = "changed"
			if p.Models[0] == "changed" {
				t.Fatal("shared models")
			}
		}
	}
	if counts[ServiceTranscription] != 10 || counts[ServiceRefinement] != 23 {
		t.Fatal(counts)
	}
	saved := Presets[0].Profile()
	saved.Name = "Saved"
	saved.APIKey = "keychain-value"
	custom := Profile{ID: "custom-a", Name: "Local"}
	all := CatalogProfiles(ServiceProviders{Profiles: []Profile{saved, custom}})
	if len(all) != 34 || all[0].APIKey != saved.APIKey || all[0].Name != "Saved" || all[33].ID != "custom-a" {
		t.Fatal("catalog overwrote saved configuration")
	}
}

func TestRefinementProtocolRequests(t *testing.T) {
	for _, tc := range []struct{ protocol, path, header, reply string }{
		{"openai-chat", "/v1/chat/completions", "Authorization", `{"choices":[{"finish_reason":"stop","message":{"content":" OK "}}]}`},
		{"openai-responses", "/v1/responses", "Authorization", `{"status":"completed","output":[{"type":"message","status":"completed","content":[{"type":"output_text","text":" OK "}]}]}`},
		{"anthropic", "/v1/messages", "x-api-key", `{"stop_reason":"end_turn","content":[{"type":"thinking","thinking":"hidden"},{"type":"text","text":" OK "}]}`},
		{"gemini", "/v1/models/test:generateContent", "x-goog-api-key", `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"text":"hidden","thought":true},{"text":" OK "}]}}]}`},
		{"ollama", "/v1/api/chat", "Authorization", `{"done":true,"done_reason":"stop","message":{"content":" OK "}}`},
		{"azure-openai", "/v1/openai/deployments/test/chat/completions", "api-key", `{"choices":[{"finish_reason":"stop","message":{"content":" OK "}}]}`},
	} {
		t.Run(tc.protocol, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.Path != tc.path || !strings.Contains(r.Header.Get(tc.header), "secret") {
					t.Errorf("request %s %s, auth missing=%t", r.Method, r.URL.Path, r.Header.Get(tc.header) == "")
				}
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				switch tc.protocol {
				case "anthropic":
					if body["system"] != "system" || body["max_tokens"] != float64(4096) || r.Header.Get("anthropic-version") != "2023-06-01" {
						t.Error(body)
					}
				case "gemini":
					if body["systemInstruction"] == nil || len(body["contents"].([]any)) != 1 {
						t.Error(body)
					}
				case "azure-openai":
					if r.URL.Query().Get("api-version") != "2024-10-21" {
						t.Error(r.URL)
					}
				case "openai-responses":
					if body["input"] == nil {
						t.Error(body)
					}
				default:
					messages := body["messages"].([]any)
					if messages[0].(map[string]any)["role"] != "system" {
						t.Error("message JSON must use lowercase keys")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, tc.reply)
			}))
			defer server.Close()
			p := Profile{Service: ServiceRefinement, Protocol: tc.protocol, Endpoint: server.URL + "/v1", APIKey: "secret"}
			got, err := CompleteChat(context.Background(), p, "test", []ChatMessage{{Role: "system", Content: "system"}, {Role: "user", Content: "hello"}}, "general")
			if err != nil || got != "OK" {
				t.Fatalf("got %q: %v", got, err)
			}
		})
	}
}

func TestRejectIncompleteOrNonTextRefinement(t *testing.T) {
	for _, tc := range []struct{ protocol, reply string }{
		{"anthropic", `{"stop_reason":"max_tokens","content":[{"type":"text","text":"truncated"}]}`},
		{"anthropic", `{"stop_reason":"tool_use","content":[{"type":"tool_use"}]}`},
		{"gemini", `{"candidates":[{"finishReason":"STOP","content":{"parts":[{"functionCall":{}}]}}]}`},
		{"gemini", `{"promptFeedback":{"blockReason":"SAFETY"}}`},
		{"ollama", `{"done":false,"message":{"content":"partial"}}`},
		{"openai-responses", `{"status":"incomplete","output_text":"partial"}`},
		{"openai-responses", `{"status":"completed","output":[{"type":"function_call"}],"output_text":"partial"}`},
		{"openai-responses", `{"status":"completed","output":[{"type":"message","content":[{"type":"refusal","refusal":"no"}]}]}`},
		{"azure-openai", `{"choices":[{"finish_reason":"length","message":{"content":"partial"}}]}`},
	} {
		if text, err := parseOtherChat(tc.protocol, []byte(tc.reply)); err == nil {
			t.Errorf("%s accepted %q", tc.protocol, text)
		}
	}
}

func TestBatchTranscriptionProtocols(t *testing.T) {
	for _, protocol := range []string{"openai-transcription", "elevenlabs", "audio-chat", "mimo-asr", "stepfun-asr"} {
		t.Run(protocol, func(t *testing.T) {
			language := "en"
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if protocol == "openai-transcription" || protocol == "elevenlabs" {
					if err := r.ParseMultipartForm(1 << 20); err != nil {
						t.Error(err)
						return
					}
					f, _, err := r.FormFile("file")
					if err != nil {
						t.Error(err)
						return
					}
					defer f.Close()
					wav, _ := io.ReadAll(f)
					if len(wav) < 44 || string(wav[:4]) != "RIFF" {
						t.Error("not WAV")
					}
					if protocol == "elevenlabs" {
						if r.URL.Path != "/v1/speech-to-text" || r.Header.Get("xi-api-key") != "secret" || r.FormValue("model_id") != "test" || r.FormValue("language_code") != "en" || r.URL.Query().Has("model_id") {
							t.Errorf("bad ElevenLabs request: %s %v", r.URL, r.Form)
						}
					} else if r.URL.Path != "/v1/audio/transcriptions" || r.FormValue("model") != "test" || r.FormValue("language") != "en" || !strings.Contains(r.FormValue("prompt"), "SayRel") {
						t.Error(r.Form)
					}
					io.WriteString(w, `{"text":"hello","language_code":"en"}`)
					return
				}
				var b map[string]any
				if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
					t.Error(err)
				}
				if protocol == "stepfun-asr" {
					if r.URL.Path != "/v1/audio/asr/sse" || r.Header.Get("Accept") != "text/event-stream" {
						t.Error(r.URL)
					}
					w.Header().Set("Content-Type", "text/event-stream")
					io.WriteString(w, "data: {\"type\":\"transcript.text.delta\",\"text\":\"ignored\"}\n\ndata: {\"type\":\"transcript.text.done\",\"text\":\"hello\"}\n\n")
					return
				}
				if r.URL.Path != "/v1/chat/completions" || b["stream"] != false {
					t.Error(b)
				}
				if protocol == "mimo-asr" && b["asr_options"].(map[string]any)["language"] != "en" {
					t.Error(b)
				}
				io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"content":"hello"}}]}`)
			}))
			defer server.Close()
			endpoint := server.URL + "/v1"
			if protocol == "elevenlabs" {
				endpoint += "/speech-to-text/realtime?model_id=old&commit_strategy=manual"
			}
			p := Profile{ID: protocol, Service: ServiceTranscription, Protocol: protocol, Endpoint: endpoint, APIKey: "secret"}
			got, err := TranscribeProfile(context.Background(), p, "test", TranscriptionRequest{PCM: make([]float32, 3200), SampleRate: 16000, Language: &language, Dictionary: []string{"SayRel"}}, true)
			if err != nil || got.Text != "hello" || got.Provider != protocol {
				t.Fatalf("%+v %v", got, err)
			}
		})
	}
}

func TestAdditionalRealtimeSessions(t *testing.T) {
	soniox := &sonioxSession{model: "stt", apiKey: "secret", req: TranscriptionRequest{Dictionary: []string{"SayRel"}}}
	var sent []byte
	send := func(kind MessageType, b []byte) error { sent = bytes.Clone(b); return nil }
	if err := soniox.Begin(send); err != nil {
		t.Fatal(err)
	}
	var config map[string]any
	json.Unmarshal(sent, &config)
	if config["sample_rate"] != float64(16000) || config["api_key"] != "secret" {
		t.Fatal(config)
	}
	update, err := soniox.Receive([]byte(`{"tokens":[{"text":"hello","is_final":true,"language":"en"},{"text":"翻译","is_final":true,"translation_status":"translation"},{"text":" world","is_final":false}]}`))
	if err != nil || update.Partial == nil || *update.Partial != "hello world" {
		t.Fatalf("%+v %v", update, err)
	}
	soniox.Receive([]byte(`{"tokens":[{"text":" world","is_final":true}],"finished":true}`))
	result, _ := soniox.Result()
	if result.Text != "hello world" || result.DetectedLanguage != "en" {
		t.Fatal(result)
	}
	eleven := &elevenSession{}
	u, err := eleven.Receive([]byte(`{"message_type":"session_started"}`))
	if err != nil || !u.Ready {
		t.Fatal(u, err)
	}
	eleven.Finish(send)
	if !bytes.Contains(sent, []byte(`"commit":true`)) {
		t.Fatal(string(sent))
	}
	u, err = eleven.Receive([]byte(`{"message_type":"committed_transcript","text":"hello"}`))
	if err != nil || !u.Done {
		t.Fatal(u, err)
	}
	volc := &volcSession{sequence: 1}
	if err := volc.Begin(send); err != nil {
		t.Fatal(err)
	}
	if sent[0] != 0x11 || sent[1] != 0x11 || binary.BigEndian.Uint32(sent[4:]) != 1 {
		t.Fatal(sent[:12])
	}
	reader, err := gzip.NewReader(bytes.NewReader(sent[12:]))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(reader)
	reader.Close()
	if !bytes.Contains(raw, []byte(`"model_name":"bigmodel"`)) {
		t.Fatal(string(raw))
	}
	volc.Audio([]byte{1, 2}, true, send)
	if sent[1] != 0x23 || int32(binary.BigEndian.Uint32(sent[4:])) != -2 {
		t.Fatal(sent[:12])
	}
	payload := []byte(`{"code":0,"result":{"text":"hello"}}`)
	packet := make([]byte, 12)
	packet[0] = 0x11
	packet[1] = 0x93
	packet[2] = 0x10
	binary.BigEndian.PutUint32(packet[8:], uint32(len(payload)))
	packet = append(packet, payload...)
	u, err = volc.Receive(packet)
	if err != nil || !u.Done || u.Partial == nil || *u.Partial != "hello" {
		t.Fatal(u, err)
	}
	if _, err = volc.Receive(packet[:len(packet)-1]); err == nil {
		t.Fatal("accepted truncated packet")
	}
	for _, protocol := range []string{"soniox", "elevenlabs", "openai-realtime", "volcengine-asr"} {
		model := "realtime"
		if protocol == "volcengine-asr" {
			model = "bigmodel_async"
		}
		urlString, headers, session, rate, ready, err := realtimeConfiguration(Profile{Protocol: protocol, Endpoint: "https://example.test", APIKey: "secret"}, model, TranscriptionRequest{})
		if err != nil || session == nil || !strings.HasPrefix(urlString, "wss://") {
			t.Fatalf("%s %s %v", protocol, urlString, err)
		}
		if protocol == "openai-realtime" && rate != 24000 {
			t.Fatal(rate)
		}
		if protocol == "volcengine-asr" && (!ready || headers["X-Api-Key"] != "secret") {
			t.Fatal(headers, ready)
		}
	}
}

func TestModelDiscoveryProtocols(t *testing.T) {
	for _, protocol := range []string{"anthropic", "gemini", "ollama"} {
		t.Run(protocol, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" {
					t.Error(r.Method)
				}
				if protocol == "ollama" {
					if r.URL.Path != "/api/tags" {
						t.Error(r.URL)
					}
					io.WriteString(w, `{"models":[{"name":"z"},{"name":"a"}]}`)
				} else if protocol == "gemini" {
					io.WriteString(w, `{"models":[{"name":"models/z","supportedGenerationMethods":["generateContent"]},{"name":"models/embedding","supportedGenerationMethods":["embedContent"]},{"name":"models/a"}]}`)
				} else {
					io.WriteString(w, `{"data":[{"id":"z"},{"id":"a"}]}`)
				}
			}))
			defer server.Close()
			endpoint := server.URL
			if protocol == "ollama" {
				endpoint += "/api/chat"
			} else {
				endpoint += "/v1/models/old"
				if protocol == "anthropic" {
					endpoint = server.URL + "/v1/messages"
				}
			}
			got, err := ListProviderModels(context.Background(), Profile{Service: ServiceRefinement, Protocol: protocol, Endpoint: endpoint})
			if err != nil || !slices.Equal(got, []string{"a", "z"}) {
				t.Fatal(got, err)
			}
		})
	}
	for _, f := range []func(string, string) (string, error){geminiURL, func(e, m string) (string, error) { return azureURL(e, m, "") }} {
		if _, err := f("https://user:secret@example.test", "m"); err == nil {
			t.Fatal("accepted URL credentials")
		}
		u, err := f("https://example.test", "deployment with spaces")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = url.ParseRequestURI(u); err != nil {
			t.Fatal(u, err)
		}
	}
}

func TestProviderValidationAndRequestPreview(t *testing.T) {
	p := Presets[5].Profile()
	p.PreferredModel = p.Models[0]
	p.Name = "  DeepSeek  "
	validated, err := ValidateProfile(p, true)
	if err != nil || validated.Name != "DeepSeek" {
		t.Fatal(validated.Name, err)
	}
	for _, endpoint := range []string{"https://user:secret@example.test/v1", "https://example.test/v1#fragment", "wss://example.test/v1", "nonsense"} {
		p.Endpoint = endpoint
		if _, err := ValidateProfile(p, true); err == nil {
			t.Fatal("accepted invalid refinement URL")
		}
	}
	for _, preset := range Presets {
		p = preset.Profile()
		if p.Endpoint == "" || p.Protocol == "local-whisper" {
			continue
		}
		model := "model"
		if len(p.Models) > 0 {
			model = p.Models[0]
		}
		preview := RequestPreview(p, model)
		if preview == "" {
			t.Fatal(p.ID, "missing URL preview")
		}
		if _, err := url.ParseRequestURI(preview); err != nil {
			t.Fatal(p.ID, preview, err)
		}
	}
	for _, builder := range []func(string, string) (string, error){geminiURL, func(e, m string) (string, error) { return azureURL(e, m, "") }} {
		target, err := builder("https://example.test", "my/deployment")
		if err != nil || !strings.Contains(target, "my%2Fdeployment") {
			t.Fatal(target, err)
		}
	}
}
