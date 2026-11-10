package insertion

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fakeBackend struct {
	available    bool
	states       []string
	insertCodes  []int32
	clipboardErr error
	inserted     []string
}

func (f *fakeBackend) InputAvailable() bool { return f.available }

func (f *fakeBackend) InsertText(text string) int32 {
	f.inserted = append(f.inserted, text)
	if len(f.insertCodes) == 0 {
		return 0
	}
	code := f.insertCodes[0]
	f.insertCodes = f.insertCodes[1:]
	return code
}

func (f *fakeBackend) InsertRichText(html, text string) int32     { return 0 }
func (f *fakeBackend) DeleteBackward(count int32) int32           { return 0 }
func (f *fakeBackend) SelectedText(int32) (string, error)         { return "", nil }
func (f *fakeBackend) SelectedTextAccessibility() (string, error) { return "", nil }

func (f *fakeBackend) CurrentInputState(int32) (string, error) {
	if len(f.states) == 0 {
		return "", errors.New("no state")
	}
	s := f.states[0]
	f.states = f.states[1:]
	return s, nil
}

func (f *fakeBackend) ClipboardWriteText(text string) error { return f.clipboardErr }

func snapshotJSON(value string, caret int) string {
	b, _ := json.Marshal(map[string]any{
		"targetId":        "t1",
		"hasFocus":        true,
		"secureInput":     false,
		"value":           value,
		"caretLocation":   caret,
		"selectionLength": 0,
		"hasMarkedText":   false,
	})
	return string(b)
}

func TestInsertTextEmpty(t *testing.T) {
	s := New(&fakeBackend{available: true})
	out := s.InsertText("", InsertOptions{})
	if !out.OK || out.Verification != VerificationNotNeeded {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestInsertTextVerified(t *testing.T) {
	backend := &fakeBackend{
		available: true,
		states: []string{
			snapshotJSON("hello ", 6),
			snapshotJSON("hello world ", 12),
		},
	}
	s := New(backend)
	out := s.InsertText("world", InsertOptions{})
	if !out.OK || out.Verification != VerificationVerified {
		t.Fatalf("outcome = %+v", out)
	}
	if len(backend.inserted) != 1 || backend.inserted[0] != "world " {
		t.Fatalf("inserted = %v", backend.inserted)
	}
}

func TestInsertTextVerifiedChinese(t *testing.T) {
	backend := &fakeBackend{
		available: true,
		states: []string{
			snapshotJSON("你好", 2),
			snapshotJSON("你好世界 ", 5),
		},
	}
	s := New(backend)
	out := s.InsertText("世界", InsertOptions{})
	if !out.OK || out.Verification != VerificationVerified {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestTextMismatchDiagnosticsDistinguishEditorChanges(t *testing.T) {
	for _, tc := range []struct {
		name, after, want string
	}{
		{"trailing-space-removed", "原有结果", "added-trailing-space-removed"},
		{"nbsp", "原有结果\u00a0", "space-encoding"},
		{"unchanged", "原有", "unchanged"},
		{"other", "不同内容", "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := &fakeBackend{available: true, states: []string{snapshotJSON("原有", 2)}}
			for i := 0; i < 30; i++ {
				b.states = append(b.states, snapshotJSON(tc.after, len([]rune(tc.after))))
			}
			out := New(b).InsertText("结果", InsertOptions{})
			if out.Error != "text-mismatch" || out.Diagnostics["difference"] != tc.want {
				t.Fatalf("missing mismatch cause: %+v", out)
			}
			if len(b.inserted) != 1 || out.OK {
				t.Fatal("diagnosis retried insertion or reported unverified text as success")
			}
			raw, _ := json.Marshal(out.Diagnostics)
			if strings.Contains(string(raw), "原有") || strings.Contains(string(raw), "结果") || strings.Contains(string(raw), "不同内容") {
				t.Fatal("diagnostics exposed input text")
			}
		})
	}
}

func TestInsertTextSecureInput(t *testing.T) {
	b, _ := json.Marshal(map[string]any{"secureInput": true})
	s := New(&fakeBackend{available: true, states: []string{string(b)}})
	out := s.InsertText("secret", InsertOptions{})
	if out.Verification != VerificationBlocked || out.Error != "secure-input" {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestInsertTextDispatchBlocked(t *testing.T) {
	backend := &fakeBackend{available: true, states: []string{snapshotJSON("hello", 5)}, insertCodes: []int32{-3}}
	s := New(backend)
	out := s.InsertText("world", InsertOptions{})
	if out.Verification != VerificationBlocked || out.Error != "secure-input" {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestInsertTextClipboardFallback(t *testing.T) {
	s := New(&fakeBackend{available: false})
	out := s.InsertText("world", InsertOptions{})
	if out.Method != MethodClipboard || out.Error != "native-insert-unavailable" || out.OK {
		t.Fatalf("outcome = %+v", out)
	}
}

func TestDeliveryFor(t *testing.T) {
	tests := []struct {
		out  Outcome
		want Delivery
	}{
		{Outcome{OK: true, Method: MethodNative, Verification: VerificationVerified}, DeliveryInsert},
		{Outcome{Method: MethodClipboard, Verification: VerificationNotAttempted}, DeliveryClipboard},
		{Outcome{Method: MethodNative, Verification: VerificationUnknown, Error: "text-mismatch"}, DeliveryUnverified},
		{Outcome{Method: MethodNative, Verification: VerificationUnknown, Error: "native-dispatch-error"}, DeliveryCard},
		{Outcome{Method: MethodNative, Verification: VerificationBlocked}, DeliveryCard},
	}
	for _, tt := range tests {
		if got := DeliveryFor(tt.out); got != tt.want {
			t.Errorf("DeliveryFor(%+v) = %q, want %q", tt.out, got, tt.want)
		}
	}
}

func TestStatusText(t *testing.T) {
	if StatusText(nil) != nil {
		t.Error("nil outcome should have nil status")
	}
	blocked := Outcome{Verification: VerificationBlocked, Method: MethodNative}
	if StatusText(&blocked) == nil {
		t.Error("blocked should produce a status")
	}
	verified := Outcome{Verification: VerificationVerified, Method: MethodNative, OK: true}
	if StatusText(&verified) != nil {
		t.Error("verified should have nil status")
	}
}

func TestReadInputState(t *testing.T) {
	s := New(&fakeBackend{available: true, states: []string{snapshotJSON("abc", 3)}})
	snap := s.ReadInputState(80)
	if snap == nil || snap.Value != "abc" || snap.CaretLocation != 3 {
		t.Fatalf("snap = %+v", snap)
	}
	if s.ReadSelectedText(80) != nil {
		t.Error("expected nil selection")
	}
}

func TestLearningReaderPreservesCompositionWithoutAllowingInsertion(t *testing.T) {
	marked := strings.Replace(snapshotJSON("青nan", 4), `"hasMarkedText":false`, `"hasMarkedText":true`, 1)
	s := New(&fakeBackend{available: true, states: []string{marked, marked}})
	if got := s.ReadInputState(80); got != nil {
		t.Fatalf("insertion accepted composing input: %+v", got)
	}
	if got := s.ReadLearningInputState(80); got == nil || !got.HasMarkedText || got.Value != "青nan" {
		t.Fatalf("learner cannot distinguish composition from unreadable input: %+v", got)
	}
	for _, invalid := range []string{
		strings.Replace(marked, `"secureInput":false`, `"secureInput":true`, 1),
		strings.Replace(marked, `"hasFocus":true`, `"hasFocus":false`, 1),
		strings.Replace(marked, `"caretLocation":4`, `"caretLocation":40`, 1),
		`{}`,
	} {
		reader := New(&fakeBackend{available: true, states: []string{invalid}})
		if got := reader.ReadLearningInputState(80); got != nil {
			t.Fatalf("learning reader bypassed snapshot protection: %+v", got)
		}
	}
}
