package grounding

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestTypelessSourceLookup(t *testing.T) {
	// Metadata shaped exactly like q/ne/se consume it. The first paragraph
	// contains CJK and a supplementary character: UTF-16 and UTF-8 differ.
	text := "中文😀。\n\nSecond paragraph."
	end := UTF16Length("中文😀。")
	m := &Metadata{
		Chunks: []Chunk{
			{Web: &Web{URI: "https://example.org/a", Title: "A"}},
			{Web: &Web{URI: "https://example.org/b", Title: "B"}},
			{Web: &Web{URI: "https://example.org/a", Title: "duplicate"}},
			{},
			{Web: &Web{URI: "javascript:alert(1)"}},
		},
		Supports: []Support{
			{Segment{0}, []int{1}},
			{Segment{end}, []int{0, 1, 2, 3, 4, -1, 99}},
			{Segment{end}, []int{0}},
			{Segment{UTF16Length(text)}, []int{1}},
		},
	}
	first := m.SourcesForRange(0, end)
	if len(first) != 2 || first[0].Title != "A" || first[1].Title != "B" {
		t.Fatalf("first paragraph: %+v", first)
	}
	second := m.SourcesForRange(end, UTF16Length(text))
	if len(second) != 1 || second[0].Title != "B" {
		t.Fatalf("second paragraph: %+v", second)
	}
	if end != 5 {
		t.Fatalf("UTF-16 offset = %d, want 5", end)
	}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var restored Metadata
	if err := json.Unmarshal(raw, &restored); err != nil || !reflect.DeepEqual(m, &restored) {
		t.Fatalf("metadata roundtrip: %s, %v", raw, err)
	}
}

func TestEmptyAndInvalidSources(t *testing.T) {
	var m *Metadata
	if m.SourcesForRange(0, 1) != nil {
		t.Fatal("nil metadata produced citations")
	}
	for _, value := range []string{"", "file:///tmp/a", "sayrel://settings", "https://user:pass@example.org", "https://", "https://example.org\n"} {
		if IsWebURL(value) {
			t.Errorf("accepted %q", value)
		}
	}
}
