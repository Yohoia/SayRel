package floating

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLiveTranscriptPreviewLifecycle(t *testing.T) {
	b := &Bar{Status: StatusRecording, Partial: "正在识别语音", ShowLiveTranscript: true}
	tt := ui.NewTester(b.View, 750, 500)
	tt.Frame()
	tt.Advance(time.Second)
	initialPill := b.PillRect()
	initialCard, ok := tt.Find(b.Partial)
	if !ok || initialCard.H != transcriptHeight || initialCard.Y+initialCard.H > initialPill.Y-transcriptMargin+1 {
		t.Fatalf("preview not above capsule: card=%+v pill=%+v", initialCard, initialPill)
	}
	for _, text := range []string{
		"正在识别语音，试一下中文和 English 👨‍👩‍👧‍👦 混排。",
		strings.Repeat("W", 120) + "END",
		"这是中文、English 和 العربية 的混排内容。",
		strings.Repeat("这是一段较长的语音输入，需要保留最新内容。", 10) + "最后一句不会丢失。",
		"服务商修正了先前的文字。",
	} {
		b.Partial = text
		tt.Frame()
		card, ok := tt.Find(text)
		if !ok || card != initialCard || b.PillRect() != initialPill {
			t.Fatalf("text update moved overlay: card=%+v pill=%+v", card, b.PillRect())
		}
		if b.transcript.height > transcriptLine*2+.1 {
			t.Fatalf("more than two visible lines: %v", b.transcript.height)
		}
		for _, line := range b.transcript.layout.Lines() {
			if line.Rect.W > initialCard.W-2*transcriptInset+1 {
				t.Fatalf("line overflows transcript viewport: %+v", line)
			}
		}
	}
	b.ShowLiveTranscript = false
	tt.Frame()
	if tt.HasText(b.Partial) || b.PillRect() != initialPill {
		t.Fatal("disabling preview left text visible or moved capsule")
	}
	b.ShowLiveTranscript = true
	tt.Frame()
	if !tt.HasText(b.Partial) {
		t.Fatal("enabling preview did not show latest received text")
	}
	for _, status := range []Status{StatusRecordingDictating, StatusHandsFreeDictating, StatusIdleHidden, StatusError} {
		b.Status = status
		tt.Frame()
		want := status == StatusRecordingDictating || status == StatusHandsFreeDictating
		if tt.HasText(b.Partial) != want {
			t.Fatalf("preview visible in wrong phase %s", status)
		}
	}
}

func TestLiveTranscriptClipsToLatestTwoLines(t *testing.T) {
	// Compare the painted viewport with an independently shaped copy of
	// just the last two ASCII lines: earlier glyphs must not leak through.
	b := &Bar{Status: StatusRecording, ShowLiveTranscript: true, Partial: strings.Repeat("Earlier words should scroll away. ", 8) + "The latest sentence remains visible."}
	tt := ui.NewTester(b.View, 750, 500)
	tt.Frame()
	tt.Advance(time.Second)
	lines := b.transcript.layout.Lines()
	if len(lines) <= 2 || b.transcript.top == 0 {
		t.Fatal("long preview did not follow its tail")
	}
	lastTwo := b.transcript.text[lines[len(lines)-2].Start:]
	before := image.NewRGBA(tt.Image().Bounds())
	copy(before.Pix, tt.Image().Pix)
	card, _ := tt.Find(b.Partial)
	b.Partial = lastTwo
	tt.Frame()
	after := tt.Image()
	for y := int(card.Y + 8); y < int(card.Y+card.H-8); y++ {
		for x := int(card.X + transcriptInset); x < int(card.X+card.W-transcriptInset); x++ {
			if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
				t.Fatalf("viewport does not paint latest two lines at (%d,%d)", x, y)
			}
		}
	}
}

func TestLiveTranscriptModesAndNarrowWindow(t *testing.T) {
	for _, mode := range []string{"", "translation", "ask_anything"} {
		b := &Bar{Status: StatusHandsFree, Mode: mode, ShowLiveTranscript: true, Partial: "现在可以一边说话，一边看到实时转写的文字。最新的内容会保留在这里。"}
		b.SetLanguages([]Language{{"en", "英语"}}, "en", nil, nil)
		tt := ui.NewTester(b.View, 750, 500)
		tt.SetLocale("zh-CN")
		tt.Frame()
		tt.Advance(time.Second)
		card, ok := tt.Find(b.Partial)
		if !ok || card.Y < 0 || card.Y+card.H >= b.PillRect().Y {
			t.Fatalf("invalid %s preview bounds: %+v", mode, card)
		}
		floatingShot(t, tt, "live-transcript-"+mode)
		tt.SetSize(280, 300)
		tt.Frame()
		card, ok = tt.Find(b.Partial)
		if !ok || card.X < 0 || card.X+card.W > 280 || card.Y < 0 {
			t.Fatalf("preview outside narrow window: %+v", card)
		}
		floatingShot(t, tt, "live-transcript-narrow-"+mode)
	}
}
