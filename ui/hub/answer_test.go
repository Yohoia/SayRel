package hub

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAnswerCardActionsAndOverflow(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		closed := false
		prompt := strings.Repeat("请根据所选文本解释这段内容，并保留原来的术语。", 8)
		answer := "## 处理结果\n\n已经完成 **重点整理**。\n\n" + strings.Repeat("- 保留原始术语和数字。\n", 40) + "\n最后一段内容。"
		v := NewAnswerView(AnswerPayload{UserPrompt: prompt, SelectedText: "Selected text", Answer: answer}, func() { closed = true })
		tt := ui.NewTester(v.View, 800, 800)
		tt.SetLocale("zh-CN")
		tt.SetDark(dark)
		tt.Advance(time.Second)
		tt.Frame()
		if !tt.HasText("回答") {
			t.Fatal("answer card missing")
		}
		if err := tt.Click("复制答案"); err != nil {
			t.Fatal(err)
		}
		if got := tt.Clipboard(); strings.Contains(got, "**") || !strings.Contains(got, "重点整理") || !strings.Contains(got, "最后一段内容") {
			t.Fatalf("plain-text answer copy: %q", got)
		}
		if err := tt.Click("...更多"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !v.expanded || !tt.HasText("Selected text") {
			t.Fatal("prompt does not expand")
		}
		if err := tt.Click("复制提问"); err != nil {
			t.Fatal(err)
		}
		if tt.Clipboard() != prompt+"\nSelected text" {
			t.Fatal("prompt copy changed content")
		}
		mode := "light"
		if dark {
			mode = "dark"
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "answer-"+mode, tt)
		tt.Scroll(700, 600, 0, 5000)
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "answer-bottom-"+mode, tt)
		if r, ok := tt.Find("最后一段内容。"); !ok || r.Y > 740 {
			t.Fatalf("answer overflow inaccessible: %v %v", r, ok)
		}
		if err := tt.Click("关闭答案"); err != nil {
			t.Fatal(err)
		}
		if !closed {
			t.Fatal("close action missing")
		}
	}
}

func TestShortQuestionAndSelectionShareCollapsedArea(t *testing.T) {
	v := NewAnswerView(AnswerPayload{UserPrompt: "Question", SelectedText: "Selection", Answer: "Answer"}, nil)
	tt := ui.NewTester(v.View, 800, 800)
	tt.SetLocale("zh-CN")
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Selection") || tt.HasText("...更多") {
		t.Fatal("two short lines should both fit without expand")
	}
}

func TestAnswerWindowCanGrowAfterShrinking(t *testing.T) {
	v := NewAnswerView(AnswerPayload{UserPrompt: "Question", Answer: "Short answer"}, nil)
	var height float32
	v.SetOnHeight(func(h float32) { height = h })
	tt := ui.NewTester(v.View, 800, 800)
	for range 4 {
		tt.Frame()
	}
	if height < 488 || height > 490 {
		t.Fatalf("short card: height=%v", height)
	}
	tt.SetSize(800, int(height))
	v.SetPayload(AnswerPayload{UserPrompt: "Question", Answer: strings.Repeat("Long answer content.\n\n", 30)})
	for range 4 {
		tt.Frame()
	}
	if height < 780 || height > 788 {
		t.Fatalf("card stayed constrained by previous window: height=%v", height)
	}
}

func TestAnswerReferenceScreens(t *testing.T) {
	RegisterFonts()
	for _, dark := range []bool{false, true} {
		v := NewAnswerView(AnswerPayload{UserPrompt: "请根据所选文本解释这段内容，并保留原来的术语。", SelectedText: "Selected text", Answer: "## 处理结果\n\n已经完成 **重点整理**。\n\n- 保留原始术语和数字。\n- 保持原文含义。\n\n最后一段内容。"}, nil)
		tt := ui.NewTester(v.View, 800, 800)
		tt.SetDark(dark)
		tt.SetLocale("zh-CN")
		tt.Advance(time.Second)
		tt.Frame()
		tt.Frame()
		mode := "light"
		if dark {
			mode = "dark"
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "answer-reference-"+mode, tt)
		if r, ok := tt.Find("处理结果"); !ok || r.H > 30 || r.H < 24 {
			t.Fatalf("heading metrics differ from original: %+v", r)
		}
		tt.SetSize(480, 600)
		tt.Frame()
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "answer-narrow-"+mode, tt)
	}
}
