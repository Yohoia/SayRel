package insertion

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestLearningSnapshotAllowsRetainedUnfocusedOptionalCaretAndLargerField(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{"trackingHandle": 7, "targetId": "learning:7", "hasFocus": false, "secureInput": false, "hasMarkedText": false, "value": strings.Repeat("字", 15000)})
	got := parseLearningInput(string(raw), false)
	if got == nil || got.HasFocus || !got.CaretUnavailable || len([]rune(got.Value)) != 15000 {
		t.Fatal("retained read rejected", got)
	}
	var r rawInputState
	_ = json.Unmarshal(raw, &r)
	if s, _ := parseSnapshot(r); s != nil {
		t.Fatal("insertion contract was relaxed")
	}
	if parseLearningInput(string(raw), true) != nil {
		t.Fatal("capture accepted unfocused field")
	}
	secure := parseLearningInput(`{"trackingHandle":7,"targetId":"learning:7","hasFocus":true,"secureInput":true,"hasMarkedText":false,"value":"secret"}`, false)
	if secure == nil || !secure.SecureInput || secure.Value != "" {
		t.Fatal("secure state not preserved without text")
	}
	for _, value := range []string{`{"trackingHandle":7,"targetId":"learning:7","hasFocus":true,"secureInput":false,"hasMarkedText":false}`} {
		if parseLearningInput(value, false) != nil {
			t.Fatal("invalid/secure payload accepted")
		}
	}
}
