package hub

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

func TestAnswerInsertionFeedbackDoesNotPolluteCopiedText(t *testing.T) {
	RegisterFonts()
	for _, dark := range []bool{false, true} {
		for _, outcome := range []insertion.Outcome{
			{Verification: insertion.VerificationNotAttempted, Method: insertion.MethodClipboard, Error: "native-insert-unavailable"},
			{Verification: insertion.VerificationUnknown, Method: insertion.MethodNative, Error: "text-mismatch"},
			{Verification: insertion.VerificationBlocked, Method: insertion.MethodNative, Error: "target-changed"},
			{Verification: insertion.VerificationBlocked, Method: insertion.MethodNative, Error: "secure-input"},
		} {
			v := NewAnswerView(AnswerPayload{UserPrompt: "请整理这段话", Answer: "已保留的结果🙂", Insertion: &outcome}, nil)
			tt := ui.NewTester(v.View, 800, 800)
			tt.SetLocale("en")
			tt.SetDark(dark)
			tt.Advance(time.Second)
			tt.Frame()
			message := insertion.StatusText(&outcome)
			if message == nil || !tt.HasText(*message) {
				t.Fatal("missing insertion status")
			}
			if err := tt.Click("Copy answer"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != "已保留的结果🙂" {
				t.Fatal("insertion warning leaked into copied answer")
			}
			if outcome.Error == "text-mismatch" {
				name := "insertion-feedback-light"
				if dark {
					name = "insertion-feedback-dark"
				}
				save(t, os.Getenv("SAYREL_SHOTS"), name, tt)
			}
		}
	}
}

func TestHistoryDetailsShowInsertionAndRefinementFallback(t *testing.T) {
	a, r, _ := historyUIFixture(t)
	r.ModeMeta, _ = json.Marshal(history.Meta{Transcript: "原转写", Refinement: &history.Refinement{Kind: "fallback"}, Insertion: &history.Insertion{Verification: "unknown", Method: "native", Error: "text-mismatch"}})
	a.records = []history.Record{r}
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if err := tt.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("无法验证插入结果") || !tt.HasText("润写失败，已保留原始转写") {
		t.Fatal("history lost insertion/refinement warnings")
	}
}
