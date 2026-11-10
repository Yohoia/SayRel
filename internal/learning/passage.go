package learning

// LiquidType's pure text logic runs in Swift, preserving CollectionDifference,
// extended graphemes, canonical equivalence and NSString UTF-16 anchor matching.
import (
	"encoding/json"
	"unicode/utf16"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/native"
)

type textRange struct{ start, end int }

func units(s string) []uint16      { return utf16.Encode([]rune(s)) }
func unitString(u []uint16) string { return string(utf16.Decode(u)) }

type textResult struct {
	OK     bool     `json:"ok"`
	Start  int      `json:"start"`
	End    int      `json:"end"`
	Before string   `json:"before"`
	After  string   `json:"after"`
	Text   string   `json:"text"`
	Count  int      `json:"count"`
	Ratio  float64  `json:"ratio"`
	Value  bool     `json:"value"`
	Terms  []string `json:"terms"`
}

func learningText(op, a, b string, extra map[string]any) textResult {
	if extra == nil {
		extra = map[string]any{}
	}
	extra["op"], extra["a"], extra["b"] = op, a, b
	raw, err := json.Marshal(extra)
	if err != nil {
		return textResult{}
	}
	response, err := native.LearningText(string(raw))
	if err != nil {
		return textResult{}
	}
	var result textResult
	if json.Unmarshal([]byte(response), &result) != nil {
		return textResult{}
	}
	return result
}
func characterCount(s string) int          { return learningText("count", s, "", nil).Count }
func textEqual(a, b string) bool           { return learningText("equal", a, b, nil).Value }
func kept(a, b string) float64             { return learningText("kept", a, b, nil).Ratio }
func endsWithPunctuation(s string) bool    { return learningText("punctuation", s, "", nil).Value }
func caretIsAway(sel, span textRange) bool { return sel.end < span.start || sel.start > span.end }

type passageWatch struct {
	inserted, before, after, latest, core string
	start                                 int
	caretWasInside                        bool
	changes                               int
	lastSelection                         *textRange
}

func beginPassage(inserted string, snapshot insertion.InputSnapshot) *passageWatch {
	caret := snapshot.CaretLocation + snapshot.SelectionLength
	if snapshot.CaretUnavailable {
		caret = len(units(snapshot.Value))
	}
	r := learningText("begin", inserted, snapshot.Value, map[string]any{"caret": caret})
	if !r.OK {
		return nil
	}
	return &passageWatch{inserted: inserted, before: r.Before, after: r.After, latest: inserted, core: inserted, start: r.Start}
}
func locatePassage(value, before, after string, near, nearEnd int) (int, string, bool) {
	r := learningText("locate", "", value, map[string]any{"before": before, "after": after, "near": near, "nearEnd": nearEnd})
	return r.Start, r.Text, r.OK
}
func dictatedSpan(inserted, passage string) textRange {
	r := learningText("span", inserted, passage, nil)
	return textRange{r.Start, r.End}
}
