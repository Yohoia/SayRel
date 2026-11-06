package hub

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/grounding"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

func TestHistoryReopensAnswerWithWebMetadata(t *testing.T) {
	a, r, _ := historyUIFixture(t)
	r.Mode = "ask_anything"
	r.ModeMeta, _ = json.Marshal(history.Meta{Transcript: "请联网回答", SelectedText: "原选文🙂", AIResult: &history.AIResult{Text: r.RefinedText, Delivery: "reply", WebMetadata: &grounding.Metadata{Chunks: []grounding.Chunk{{Web: &grounding.Web{URI: "https://example.org/news"}}}}}})
	a.records = []history.Record{r}
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if err := tt.Click("查看答案"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.answer == nil || a.answer.payload.SelectedText != "原选文🙂" || a.answer.payload.WebMetadata == nil || a.answer.payload.WebMetadata.Chunks[0].Web.URI != "https://example.org/news" {
		t.Fatal("reopened history lost web metadata")
	}
}

func TestAnswerCitationsWrapExpandOpenAndCopy(t *testing.T) {
	RegisterFonts()
	for _, dark := range []bool{false, true} {
		text := "中文😀说明：资料中的 **版本公告** 已经发布，保留原始术语与数字。"
		answer := text + "\n\n- 详细变动见 [官方文档](https://example.org/docs)。"
		metadata := &grounding.Metadata{Supports: []grounding.Support{{Segment: grounding.Segment{EndIndex: grounding.UTF16Length(text)}, ChunkIndices: []int{0, 1, 2, 3, 4}}, {Segment: grounding.Segment{EndIndex: grounding.UTF16Length(answer)}, ChunkIndices: []int{1}}}}
		for i := range 5 {
			metadata.Chunks = append(metadata.Chunks, grounding.Chunk{Web: &grounding.Web{URI: fmt.Sprintf("https://example.org/source%d", i), Title: fmt.Sprintf("来源 %d", i), Domain: "example.org"}})
		}
		v := NewAnswerView(AnswerPayload{UserPrompt: "查一下最新公告，附上来源", Answer: answer, WebMetadata: metadata}, nil)
		tt := ui.NewTester(v.View, 800, 800)
		tt.SetLocale("zh-CN")
		tt.SetDark(dark)
		tt.Advance(time.Second)
		tt.Frame()
		tt.Frame()
		if !tt.HasText("+2 more") {
			t.Fatal("citation overflow missing")
		}
		if _, ok := tt.Find("来源 3"); ok {
			t.Fatal("fourth source visible before expansion")
		}
		mode := "light"
		if dark {
			mode = "dark"
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "answer-citations-"+mode, tt)
		if err := tt.Click("+2 more"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if err := tt.Click("来源 3"); err != nil {
			t.Fatal(err)
		}
		if urls := tt.OpenedURLs(); len(urls) != 1 || urls[0] != "https://example.org/source3" {
			t.Fatalf("opened %v", urls)
		}
		if err := tt.Click("复制答案"); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(tt.Clipboard(), "more") || strings.Contains(tt.Clipboard(), "\ufffc") || strings.Contains(tt.Clipboard(), "**") || !strings.Contains(tt.Clipboard(), "版本公告") {
			t.Fatalf("copy polluted: %q", tt.Clipboard())
		}
		tt.SetSize(480, 600)
		tt.Frame()
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "answer-citations-narrow-"+mode, tt)
		v.SetPayload(AnswerPayload{Answer: answer, WebMetadata: metadata})
		tt.Frame()
		tt.Frame()
		if !tt.HasText("+2 more") {
			t.Fatal("expansion leaked into new payload")
		}
		for range 20 {
			if tt.Focused("+2 more") {
				break
			}
			tt.Key(0, ui.KeyTab)
		}
		if !tt.Focused("+2 more") {
			t.Fatal("citation expansion cannot be reached by keyboard")
		}
		tt.Key(0, ui.KeySpace)
		tt.Frame()
		if tt.HasText("+2 more") {
			t.Fatal("Space did not expand citations")
		}
	}
}
