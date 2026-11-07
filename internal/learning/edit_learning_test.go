package learning

import (
	"reflect"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

func TestDiffWordsWithSpace(t *testing.T) {
	cases := []struct {
		before, after string
		want          []diffChange
	}{
		{"foo bar", "foo qux", []diffChange{
			{Value: "foo "},
			{Value: "bar", Removed: true},
			{Value: "qux", Added: true},
		}},
		{"hello world", "hello there world", []diffChange{
			{Value: "hello "},
			{Value: "there ", Added: true},
			{Value: "world"},
		}},
		{"今天天气很好", "今天天气不错", []diffChange{
			{Value: "今天天气"},
			{Value: "很好", Removed: true},
			{Value: "不错", Added: true},
		}},
		{"I went to the store", "I went to the shops", []diffChange{
			{Value: "I went to the "},
			{Value: "store", Removed: true},
			{Value: "shops", Added: true},
		}},
		{"你好世界", "你好朋友", []diffChange{
			{Value: "你好"},
			{Value: "世界", Removed: true},
			{Value: "朋友", Added: true},
		}},
	}
	for _, c := range cases {
		got := diffWordsWithSpace(c.before, c.after)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("diffWordsWithSpace(%q, %q) = %+v, want %+v", c.before, c.after, got, c.want)
		}
	}
}

func TestCorrectedWords(t *testing.T) {
	cases := []struct {
		inserted, edited string
		want             []string
	}{
		{"今天天气很好", "今天天气不错", []string{"不错"}},
		{"我去了商店买东西", "我去了超市买东西", []string{"超市"}},
		{"the quick brown fox", "the quick red fox", []string{"red"}},
		{"hello world", "hello there", nil},
		{"foo", "bar", nil},
		{"今天天气很好", "今天天气很好", nil},
		{"今天下午我准备去商店买几本书，然后回家整理项目记录。", "今天下午我准备去青nan买几本书，然后回家整理项目记录。", nil},
		{"今天下午我准备去商店买几本书，然后回家整理项目记录。", "今天下午我准备去青煵书店买几本书，然后回家整理项目记录。", []string{"青煵书店"}},
		{"😀今天下午我准备去商店买几本书，然后回家整理项目记录。", "😀今天下午我准备去青煵书店买几本书，然后回家整理项目记录。", []string{"青煵书店"}},
	}
	for _, c := range cases {
		got := CorrectedWords(c.inserted, c.edited)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("CorrectedWords(%q, %q) = %v, want %v", c.inserted, c.edited, got, c.want)
		}
	}
}

func TestDictatedRegion(t *testing.T) {
	snapshot := func(value string, caret, selection int) insertion.InputSnapshot {
		return insertion.InputSnapshot{
			TargetID:        "t1",
			HasFocus:        true,
			SecureInput:     false,
			Value:           value,
			CaretLocation:   caret,
			SelectionLength: selection,
			HasMarkedText:   false,
		}
	}

	before := snapshot("你好", 2, 0)
	after := snapshot("你好世界", 4, 0)
	got := DictatedRegion(before, after)
	if got == nil || *got != "世界" {
		t.Fatalf("DictatedRegion = %v, want 世界", got)
	}

	// Different target must return nil.
	other := after
	other.TargetID = "t2"
	if DictatedRegion(before, other) != nil {
		t.Fatal("expected nil for different target")
	}

	// Marked text must return nil.
	marked := after
	marked.HasMarkedText = true
	if DictatedRegion(before, marked) != nil {
		t.Fatal("expected nil for marked text")
	}
}
