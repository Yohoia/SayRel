package insertion

import (
	"encoding/json"
	"testing"
)

func replacementState(value string, caret, length int, editable bool) string {
	raw, _ := json.Marshal(map[string]any{"targetId": "t1", "hasFocus": true, "secureInput": false, "hasMarkedText": false, "value": value, "caretLocation": caret, "selectionLength": length, "isEditable": editable})
	return string(raw)
}

func TestReplaceTextPreservesUnicodeSurroundingsWithoutTrailingSpace(t *testing.T) {
	before := replacementState("前🙂旧文本后", 3, 3, true)
	backend := &fakeBackend{available: true, states: []string{before, before, replacementState("前🙂新文本后", 6, 0, true)}}
	s := New(backend)
	origin := s.ReadInputState(80)
	result := s.ReplaceText("新文本", origin, nil)
	if !result.OK || result.Verification != VerificationVerified || len(backend.inserted) != 1 || backend.inserted[0] != "新文本" {
		t.Fatalf("result=%+v inserted=%q", result, backend.inserted)
	}
}

func TestReplaceTextRejectsChangedReadOnlySecureOrComposingTargets(t *testing.T) {
	for _, scenario := range []string{"read-only", "unknown-editability", "changed-target", "changed-value", "changed-selection", "secure", "ime", "cancelled", "missing-origin"} {
		t.Run(scenario, func(t *testing.T) {
			original := replacementState("原文", 0, 2, true)
			var current map[string]any
			json.Unmarshal([]byte(original), &current)
			switch scenario {
			case "read-only":
				current["isEditable"] = false
			case "unknown-editability":
				delete(current, "isEditable")
			case "changed-target":
				current["targetId"] = "other"
			case "changed-value":
				current["value"] = "另文"
			case "changed-selection":
				current["selectionLength"] = 1
			case "secure":
				current["secureInput"] = true
			case "ime":
				current["hasMarkedText"] = true
			}
			raw, _ := json.Marshal(current)
			backend := &fakeBackend{available: true, states: []string{original, string(raw)}}
			s := New(backend)
			origin := s.ReadInputState(80)
			if scenario == "missing-origin" {
				origin = nil
			}
			result := s.ReplaceText("新文", origin, func() bool { return scenario == "cancelled" })
			if result.OK || len(backend.inserted) != 0 || DeliveryFor(result) != DeliveryCard {
				t.Fatalf("unexpected mutation: %+v %q", result, backend.inserted)
			}
		})
	}
}
