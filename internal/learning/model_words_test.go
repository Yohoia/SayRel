package learning

import (
	"reflect"
	"testing"
)

func TestModelTermsRequireRealEditEvidence(t *testing.T) {
	for _, c := range []struct {
		before, after string
		terms, want   []string
	}{
		{"今天去青南书店买书。", "今天去青煵书店买书。", []string{"青煵书店", "青南书店", "买书", "不存在的书店"}, []string{"青煵书店"}},
		{"去青南", "去青煵", []string{"青煵"}, []string{"青煵"}},
		{"我们用 Com", "我们用 ComfyUI", []string{"ComfyUI"}, []string{"ComfyUI"}},
		{"我们用 Hugging Face。", "我们用 HuggingFace。", []string{"HuggingFace"}, []string{"HuggingFace"}},
		{"去青煵", "去青煵书店", []string{"青煵书店"}, []string{"青煵书店"}},
		{"今天去书店。", "今天去书店。明天用Pipecat。", []string{"Pipecat"}, nil},
		{"😀请找Jason讨论。", "😀请找Jayson讨论。", []string{"Jayson", "jayson"}, []string{"Jayson"}},
	} {
		if got := ValidModelTerms(c.before, c.after, c.terms); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s → %s = %q, want %q", c.before, c.after, got, c.want)
		}
	}
}

func TestEditEvidenceDoesNotProveSemantics(t *testing.T) {
	// A model must reject this content change; typedOver only proves origin.
	if !TypedOver("四点", "明天下午三点开会。", "明天下午四点开会。") {
		t.Fatal("edit relationship missing")
	}
}
