package history

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestOriginalMetadataAndLegacyRecordCompatibility(t *testing.T) {
	for _, raw := range []string{
		`{"transcript":"问题🙂","selected_text":"选文","ai_result":{"user_prompt":"问题🙂","refined_text":"答案","delivery":"reply"}}`,
		`{"transcript":"问题🙂","selected_text":"选文","aiResult":{"text":"答案","delivery":"reply"}}`,
	} {
		var meta Meta
		if err := json.Unmarshal([]byte(raw), &meta); err != nil {
			t.Fatal(err)
		}
		if meta.AIResult == nil || meta.AIResult.Text != "答案" || meta.SelectedText != "选文" {
			t.Fatalf("lost result: %+v", meta)
		}
		s := openTestStore(t)
		if err := s.Upsert(context.Background(), UpsertInput{ID: "saved", Status: Str("failed"), Mode: Str("ask_anything"), ModeMeta: mustJSON(t, meta)}); err != nil {
			t.Fatal(err)
		}
		r, err := s.Get(context.Background(), "saved")
		if err != nil {
			t.Fatal(err)
		}
		if r.Status != "error" {
			t.Fatalf("status=%q", r.Status)
		}
		if r.Mode != "voice_command" {
			t.Fatalf("stored mode=%q", r.Mode)
		}
		if !strings.Contains(string(r.ModeMeta), `"ai_result"`) || strings.Contains(string(r.ModeMeta), `"aiResult"`) {
			t.Fatalf("wire metadata=%s", r.ModeMeta)
		}
		var restored Meta
		if err := json.Unmarshal(r.ModeMeta, &restored); err != nil || restored.AIResult == nil || restored.AIResult.Text != "答案" {
			t.Fatalf("roundtrip: %+v %v", restored, err)
		}
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
