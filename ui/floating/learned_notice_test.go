package floating

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/locale"
)

func TestLiquidTypeNoticeTimingAndHover(t *testing.T) {
	now := time.Now()
	n := &LearnedNotice{Words: []string{"one"}, until: now.Add(4 * time.Second)}
	if n.Hold() != 4*time.Second {
		t.Fatal(n.Hold())
	}
	n.Words = []string{"1", "2", "3", "4", "5", "6", "7"}
	if n.Hold() != 6*time.Second {
		t.Fatal(n.Hold())
	}
	n.hover(true, now.Add(time.Second))
	if !n.hovered {
		t.Fatal("hover did not pause")
	}
	n.hover(false, now.Add(10*time.Second))
	if n.hovered || !n.until.Equal(now.Add(11500*time.Millisecond)) {
		t.Fatal("leave did not give 1.5 seconds", n.until)
	}
}

func TestLearnedNoticeLargeBatchKeepsUndoReachable(t *testing.T) {
	words := make([]string, 40)
	for i := range words {
		words[i] = fmt.Sprintf("青煵技术术语%d", i+1)
	}
	calls := 0
	n := &LearnedNotice{Words: words, Undo: func() error { calls++; return nil }}
	b := &Bar{Status: StatusIdleHidden, LearnedNotice: n}
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale("zh-CN")
	tt.Frame()
	tt.Frame()
	r := b.AlertRect()
	if r.Y < 0 || r.H > 280 || !tt.HasText("撤销") {
		t.Fatal("large batch hid undo or overflowed window", r, tt.Texts())
	}
	floatingShot(t, tt, "learned-new-large-full")
	tt.Move(r.X+20, r.Y+20)
	tt.Frame()
	tt.Wheel(r.X+20, r.Y+20, 0, 2000)
	tt.Frame()
	tt.Advance(8 * time.Second)
	tt.Frame()
	if b.LearnedNotice == nil || !n.hovered {
		t.Fatal("scrolling did not keep undo open")
	}
	floatingShot(t, tt, "learned-new-large-scrolled")
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if calls != 1 || !n.undone {
		t.Fatal("large batch undo was not reachable")
	}
}

func TestLearnedNoticeUndoFailureCanRetry(t *testing.T) {
	calls := 0
	n := &LearnedNotice{Words: []string{"Pipecat", "Claude Code"}, Undo: func() error {
		calls++
		if calls == 1 {
			return errors.New("temporary storage failure")
		}
		return nil
	}}
	b := &Bar{Status: StatusIdleHidden, LearnedNotice: n}
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale("zh-CN")
	tt.Frame()
	tt.Frame()
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if n.undone || !tt.HasText("撤销未完成，请重试。") || !tt.HasText("撤销") {
		t.Fatal("failure hid retry", tt.Texts())
	}
	floatingShot(t, tt, "learned-new-retry")
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if calls != 2 || !n.undone || n.Error != "" {
		t.Fatal("retry did not acknowledge success", calls, n.Error)
	}
}
func TestLearnedNoticeUndoAcknowledgesThenDismisses(t *testing.T) {
	clicked := 0
	b := &Bar{Status: StatusIdleHidden, LearnedNotice: &LearnedNotice{Words: []string{"青煵书店"}, Undo: func() error { clicked++; return nil }}}
	tt := ui.NewTester(b.View, 750, 500)
	tt.SetLocale("zh-CN")
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("撤销") || b.AlertRect().W <= 0 {
		t.Fatal("notice not reachable", tt.Texts())
	}
	floatingShot(t, tt, "liquidtype-learned-idle")
	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if clicked != 1 || tt.HasText("撤销") || !tt.HasText("知道了，不再自动学习：青煵书店") {
		t.Fatal("undo acknowledgment missing", tt.Texts())
	}
	floatingShot(t, tt, "liquidtype-learned-undone")
	tt.Advance(2 * time.Second)
	tt.Frame()
	if b.LearnedNotice != nil {
		t.Fatal("undo acknowledgment did not dismiss")
	}
}

func TestLearnedRingFreezesAndResumesFromCurrentPosition(t *testing.T) {
	now := time.Now()
	n := &LearnedNotice{Words: []string{"one"}}
	n.start(now)
	if got := n.ring(now.Add(time.Second)); got < .749 || got > .751 {
		t.Fatal("ring did not count down", got)
	}
	n.hover(true, now.Add(time.Second))
	if got := n.ring(now.Add(10 * time.Second)); got < .749 || got > .751 {
		t.Fatal("hover did not freeze ring", got)
	}
	n.hover(false, now.Add(10*time.Second))
	if got := n.ring(now.Add(10750 * time.Millisecond)); got < .374 || got > .376 {
		t.Fatal("ring jumped or used wrong exit duration", got)
	}
	if got := n.ring(now.Add(11500 * time.Millisecond)); got != 0 {
		t.Fatal("ring outlasted undo window", got)
	}
}

func TestLearnedMultipleWordsAndCountdownScreens(t *testing.T) {
	for _, tc := range []struct {
		name, lang string
		width      int
		words      []string
	}{
		{"single", "zh-CN", 750, []string{"青煵书店"}},
		{"multiple", "zh-CN", 750, []string{"青煵书店", "Pipecat", "Claude Code"}},
		{"long-narrow", "zh-CN", 340, []string{"北京青煵文化传播有限公司", "HuggingFaceTransformersIntegration", "Cafe\u0301"}},
		{"english", "en", 750, []string{"Pipecat", "Claude Code", "Hugging Face"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			n := &LearnedNotice{Words: tc.words, Undo: func() error { calls++; return nil }}
			b := &Bar{Status: StatusIdleHidden, LearnedNotice: n}
			tt := ui.NewTester(b.View, tc.width, 500)
			tt.SetLocale(tc.lang)
			tt.Frame()
			tt.Frame()
			if !tt.HasText(locale.Text(tc.lang, "floating_bar__alert__button__undo")) {
				t.Fatal("undo missing", tt.Texts())
			}
			if len(tc.words) > 1 && !tt.HasText(strings.Join(tc.words, "  ·  ")) {
				t.Fatal("words truncated", tt.Texts())
			}
			if r := b.AlertRect(); r.W > 360 || r.X < 0 || r.X+r.W > float32(tc.width) {
				t.Fatal("notice overflow", r)
			}
			floatingShot(t, tt, "learned-new-"+tc.name+"-full")
			tt.Advance(n.Hold() / 2)
			tt.Frame()
			if got := n.ring(tt.Now()); got < .4 || got > .6 {
				t.Fatal("render did not advance ring", got)
			}
			floatingShot(t, tt, "learned-new-"+tc.name+"-half")
			r := b.AlertRect()
			tt.Move(r.X+5, r.Y+5)
			tt.Frame()
			tt.Frame()
			frozen := n.ring(tt.Now())
			tt.Advance(10 * time.Second)
			tt.Frame()
			if b.LearnedNotice == nil || !n.hovered || n.ring(tt.Now()) != frozen {
				t.Fatal("visible hover did not freeze")
			}
			floatingShot(t, tt, "learned-new-"+tc.name+"-hover")
			tt.Move(0, 0)
			tt.Frame()
			tt.Frame()
			if err := tt.Click(locale.Text(tc.lang, "floating_bar__alert__button__undo")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if calls != 1 || !n.undone {
				t.Fatal("batch undo failed")
			}
			floatingShot(t, tt, "learned-new-"+tc.name+"-undone")
		})
	}
}
