package providers

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func wsServer(t *testing.T, handler func(*websocket.Conn)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "")
		handler(conn)
	}))
}

func TestRunSessionQwen(t *testing.T) {
	server := wsServer(t, func(conn *websocket.Conn) {
		ctx := context.Background()
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var msg map[string]any
			if err := json.Unmarshal(data, &msg); err != nil {
				t.Errorf("unmarshal client message: %v", err)
				return
			}
			switch msg["type"] {
			case "session.update":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.updated"}`))
			case "input_audio_buffer.append":
				// streamed audio; nothing to reply
			case "input_audio_buffer.commit":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"conversation.item.input_audio_transcription.completed","item_id":"recording","transcript":"你好","language":"zh"}`))
			case "session.finish":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.finished"}`))
				return
			}
		}
	})
	defer server.Close()

	session := newQwenSession("qwen3-asr-flash-realtime", TranscriptionRequest{}, false)
	url := "ws" + server.URL[4:] + "/api-ws/v1/realtime?model=qwen3-asr-flash-realtime"
	text, detected, _, err := runSession(context.Background(), url, map[string]string{}, session, make([]byte, 6400), 16000, false)
	if err != nil {
		t.Fatalf("runSession: %v", err)
	}
	if text != "你好" {
		t.Errorf("text = %q", text)
	}
	if detected != "zh" {
		t.Errorf("detected = %q", detected)
	}
}

func TestRunSessionDashscope(t *testing.T) {
	server := wsServer(t, func(conn *websocket.Conn) {
		ctx := context.Background()
		var taskID string
		for {
			typ, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			if typ == websocket.MessageBinary {
				continue
			}
			var msg struct {
				Header struct {
					Action string `json:"action"`
					TaskID string `json:"task_id"`
				} `json:"header"`
			}
			if err := json.Unmarshal(data, &msg); err != nil {
				t.Errorf("unmarshal client message: %v", err)
				return
			}
			if msg.Header.Action == "run-task" {
				taskID = msg.Header.TaskID
				conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-started","task_id":"`+taskID+`"}}`))
				continue
			}
			if msg.Header.Action == "finish-task" {
				conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"result-generated","task_id":"`+taskID+`"},"payload":{"output":{"sentence":{"sentence_id":1,"text":"任务结果","sentence_end":true}}}}`))
				conn.Write(ctx, websocket.MessageText, []byte(`{"header":{"event":"task-finished","task_id":"`+taskID+`"}}`))
				return
			}
		}
	})
	defer server.Close()

	session := newDashscopeTaskSession("fun-asr-realtime", TranscriptionRequest{}, 16000)
	url := "ws" + server.URL[4:] + "/api-ws/v1/inference"
	text, _, polish, err := runSession(context.Background(), url, map[string]string{}, session, make([]byte, 6400), 16000, false)
	if err != nil {
		t.Fatalf("runSession: %v", err)
	}
	if text != "任务结果" {
		t.Errorf("text = %q", text)
	}
	if polish {
		t.Errorf("unexpected providerPolish for task route")
	}
}

func TestTranscribeRealtimeQwen(t *testing.T) {
	server := wsServer(t, func(conn *websocket.Conn) {
		ctx := context.Background()
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var msg map[string]any
			json.Unmarshal(data, &msg)
			switch msg["type"] {
			case "session.update":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.updated"}`))
			case "input_audio_buffer.append":
			case "input_audio_buffer.commit":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"conversation.item.input_audio_transcription.completed","item_id":"recording","transcript":"实时结果"}`))
			case "session.finish":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.finished"}`))
				return
			}
		}
	})
	defer server.Close()

	p := Profile{ID: "qwen", Protocol: "qwen-asr", Endpoint: server.URL, APIKey: "k"}
	req := TranscriptionRequest{PCM: make([]float32, 3200), SampleRate: 16000}
	result, err := Transcribe(context.Background(), p, "qwen3-asr-flash-realtime", req)
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if result.Text != "实时结果" {
		t.Errorf("text = %q", result.Text)
	}
	if result.Provider != "qwen" {
		t.Errorf("provider = %q", result.Provider)
	}
}

func TestQwenRealtimeConfig(t *testing.T) {
	p := Profile{Endpoint: "wss://dashscope.aliyuncs.com/api-ws/v1/realtime", APIKey: "k"}

	url, headers, session, rate, err := qwenRealtimeConfig(p, "qwen3-asr-flash", TranscriptionRequest{})
	if err != nil {
		t.Fatalf("qwenRealtimeConfig: %v", err)
	}
	if !strings.Contains(url, "model=qwen3-asr-flash-realtime") {
		t.Errorf("url = %q", url)
	}
	if headers["Authorization"] != "Bearer k" {
		t.Errorf("headers = %v", headers)
	}
	if _, ok := session.(*qwenSession); !ok {
		t.Errorf("session type = %T", session)
	}
	if rate != 16000 {
		t.Errorf("rate = %d", rate)
	}

	url, _, session, rate, err = qwenRealtimeConfig(p, "fun-asr-realtime", TranscriptionRequest{})
	if err != nil {
		t.Fatalf("qwenRealtimeConfig: %v", err)
	}
	if !strings.Contains(url, "/api-ws/v1/inference") || strings.Contains(url, "model=") {
		t.Errorf("url = %q", url)
	}
	if _, ok := session.(*dashscopeTaskSession); !ok {
		t.Errorf("session type = %T", session)
	}
	if rate != 16000 {
		t.Errorf("rate = %d", rate)
	}
}

func TestStreamingPcm16(t *testing.T) {
	same := NewStreamingPcm16(16000, 16000)
	out, err := same.Encode([]float32{0.5, -0.5, 1.0}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 6 {
		t.Fatalf("len = %d", len(out))
	}
	want := []int16{16384, -16384, 32767}
	for i, w := range want {
		got := int16(binary.LittleEndian.Uint16(out[i*2:]))
		if got != w {
			t.Errorf("sample[%d] = %d, want %d", i, got, w)
		}
	}
	tail, err := same.Encode(nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(tail) != 0 {
		t.Errorf("final tail len = %d", len(tail))
	}

	down := NewStreamingPcm16(32000, 16000)
	out, err = down.Encode([]float32{0, 1, 0, 1}, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 4 {
		t.Fatalf("downsample len = %d", len(out))
	}
	for i := 0; i < 2; i++ {
		got := int16(binary.LittleEndian.Uint16(out[i*2:]))
		if got != 16384 {
			t.Errorf("downsample[%d] = %d", i, got)
		}
	}
}

func TestLiveSession(t *testing.T) {
	server := wsServer(t, func(conn *websocket.Conn) {
		ctx := context.Background()
		for {
			_, data, err := conn.Read(ctx)
			if err != nil {
				return
			}
			var msg map[string]any
			json.Unmarshal(data, &msg)
			switch msg["type"] {
			case "session.update":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.updated"}`))
			case "input_audio_buffer.append":
			case "input_audio_buffer.commit":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"conversation.item.input_audio_transcription.completed","item_id":"recording","transcript":"你好"}`))
			case "session.finish":
				conn.Write(ctx, websocket.MessageText, []byte(`{"type":"session.finished"}`))
				return
			}
		}
	})
	defer server.Close()

	session := newQwenSession("qwen3-asr-flash-realtime", TranscriptionRequest{}, false)
	live := openRealtimeTransport(context.Background(), "ws"+server.URL[4:]+"/api-ws/v1/realtime", map[string]string{}, session, 16000, 16000, false, "qwen", nil, nil)
	live.PushPCM([]float32{0.1, -0.1, 0.2, -0.2})
	live.Finish()

	select {
	case out := <-live.Result():
		if out.Err != nil {
			t.Fatalf("live result: %v", out.Err)
		}
		if out.Result.Text != "你好" {
			t.Errorf("text = %q", out.Result.Text)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for live result")
	}
}
