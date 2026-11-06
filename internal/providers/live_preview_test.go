package providers

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestQwen31LivePreviewBeforeFinish(t *testing.T) {
	for _, model := range []string{"qwen-audio-3.1-asr-flash-message", "qwen-audio-3.1-asr-flash-streaming"} {
		t.Run(model, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			server := wsServer(t, func(conn *websocket.Conn) {
				emitted := false
				for {
					typ, data, err := conn.Read(ctx)
					if err != nil {
						return
					}
					if typ == websocket.MessageBinary {
						if !emitted {
							emitted = true
							for _, sentence := range []string{
								`{"sentence_id":0,"text":"你好世","sentence_end":false}`,
								`{"sentence_id":0,"text":"你好世界","sentence_end":false}`,
								`{"sentence_id":0,"text":"你好，世界。","sentence_end":true}`,
							} {
								_ = conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"result-generated"},"payload":{"output":{"sentence":`+sentence+`}}}`))
							}
						}
						continue
					}
					var event struct{ Header struct{ Action string } }
					_ = json.Unmarshal(data, &event)
					switch event.Header.Action {
					case "run-task":
						_ = conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-started"}}`))
					case "finish-task":
						_ = conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-finished"}}`))
						return
					}
				}
			})
			defer server.Close()
			p := Profile{ID: "qwen", Protocol: "qwen-asr", Endpoint: "ws" + strings.TrimPrefix(server.URL, "http")}
			partials := make(chan string, 4)
			live, err := StartLiveTranscription(ctx, p, model, TranscriptionRequest{}, 16000, func(s string) { partials <- s }, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer live.Abort()
			live.PushPCM([]float32{.1, -.1, .2, -.2})
			for _, want := range []string{"你好世", "你好世界", "你好，世界。"} {
				select {
				case got := <-partials:
					if got != want {
						t.Fatalf("preview = %q, want %q", got, want)
					}
				case <-ctx.Done():
					t.Fatal("no live preview before recording finishes")
				}
			}
			live.Finish()
			select {
			case out := <-live.Result():
				if out.Err != nil || out.Result.Text != "你好，世界。" {
					t.Fatalf("preview changed final result: %+v", out)
				}
			case <-ctx.Done():
				t.Fatal("no final result")
			}
		})
	}
}
