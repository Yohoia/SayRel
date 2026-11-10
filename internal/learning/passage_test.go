package learning

import (
	"strings"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

// Expected spans were produced by the fixed upstream Swift source, independently
// of the Go bridge. Ambiguous repeated-character alignments broke the Go port.
func TestLiquidTypeRepeatedCharacterSpans(t *testing.T) {
	for _, c := range []struct {
		before, after string
		want          textRange
	}{
		{"甲甲乙", "乙乙甲", textRange{0, 2}},
		{"甲甲乙", "甲乙乙", textRange{0, 3}},
		{"甲甲乙", "乙甲乙", textRange{0, 3}},
		{"乙甲甲", "甲乙甲", textRange{0, 3}},
		{"乙甲甲", "甲乙乙", textRange{0, 1}},
		{"今天去青煵", "今天去青煵书店", textRange{0, 5}},
		{"Use Com", "Use ComfyUI", textRange{0, 11}},
	} {
		if got := dictatedSpan(c.before, c.after); got != c.want {
			t.Errorf("%q → %q = %v, want %v", c.before, c.after, got, c.want)
		}
	}
}
func TestLiquidTypeCanonicalCharacterEvidence(t *testing.T) {
	if !TypedOver("Café", "Use OldBrand", "Use Cafe\u0301") {
		t.Fatal("canonical-equivalent spelling was lost")
	}
	word := strings.Repeat("a\u0301", 25)
	if got := ValidModelTerms("Use OldBrand", "Use "+word, []string{word}); len(got) != 1 {
		t.Fatal("40 Character limit counted scalars", got)
	}
	if got := ValidModelTerms("Use Café", "Use Cafe\u0301", []string{"Cafe\u0301"}); len(got) != 0 {
		t.Fatal("already-present canonical spelling admitted", got)
	}
	if !textEqual("Café", "Cafe\u0301") {
		t.Fatal("canonical equality differs from Swift")
	}
}
func TestLiquidTypeAnchorsUseNSStringMatching(t *testing.T) {
	// NSString's default anchor search matches canonically equivalent forms,
	// whose UTF-16 lengths differ. The cut must use the actual matched range.
	start, passage, ok := locatePassage("Cafe\u0301 corrected END", "Café ", " END", 5, 14)
	if !ok || start != 6 || passage != "corrected" {
		t.Fatal(start, passage, ok)
	}
	snapshot := insertion.InputSnapshot{Value: "👨‍👩‍👧‍👦" + strings.Repeat("前", 20) + "口述" + "后", CaretLocation: 33}
	w := beginPassage("口述", snapshot)
	if w == nil || w.start != 31 || w.before != "👨‍👩‍👧‍👦"+strings.Repeat("前", 20) || w.after != "后" {
		t.Fatalf("anchor split composed emoji: %+v", w)
	}
}
