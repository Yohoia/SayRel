package floating

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// SayRel's LiveTranscript.tsx/styles.css provide the 360px width, 15px
// type, 16px separation and 220ms arrival. The user-selected extension
// replaces horizontal scrolling with the latest two shaped lines, on the
// existing Typeless tooltip surface so text stays legible on any desktop.
const (
	transcriptWidth  float32 = 360
	transcriptFont   float32 = 15
	transcriptLine   float32 = 22
	transcriptInset  float32 = 12
	transcriptHeight         = transcriptLine*2 + 16
	transcriptMargin         = 16
)

// Keep shaped geometry between waveform frames. ASR corrections replace
// the entire layout; they are not appended as if they were text deltas.
type transcriptLayout struct {
	text   string
	font   ui.Font
	width  float32
	layout *ui.TextLayout
	top    float32
	height float32
}

func (t *transcriptLayout) update(text string, font ui.Font, width float32) {
	text = strings.TrimSpace(normalizeTranscript(text))
	if t.layout != nil && t.text == text && t.font == font && t.width == width {
		return
	}
	t.text, t.font, t.width = text, font, width
	t.layout = ui.ShapeText(text, font, width)
	lines := t.layout.Lines()
	t.top, t.height = 0, 0
	if len(lines) > 0 {
		first := max(0, len(lines)-2)
		t.top = lines[first].Rect.Y
		last := lines[len(lines)-1].Rect
		t.height = last.Y + last.H - t.top
	}
}

func (b *Bar) liveTranscript(c *ui.Context) {
	windowWidth, _ := c.Size()
	width := min(transcriptWidth, max(1, windowWidth-32))
	b.transcript.update(b.Partial, ui.Font{
		Family: c.Theme().Font, Size: transcriptFont, Weight: 400,
		LineHeight: transcriptLine / transcriptFont,
	}, max(1, width-2*transcriptInset))

	ui.Box(c).Key("live-transcript").Size(width, transcriptHeight).Shrink(0).
		Margin(0, 0, transcriptMargin, 0).Radius(8).Background(tooltipBackground).
		Border(1, alertBorder).Shadow(0, 4, 16, 0, ui.RGBA(0, 0, 0, .15)).
		Label(b.transcript.text).
		Transition(ui.ElementTransition{Duration: 220 * time.Millisecond,
			Ease: ui.CubicBezier(.22, .61, .36, 1), Enter: &ui.Motion{Opacity: 0}}).
		Draw(func(p *ui.Painter, r ui.Rect) {
			viewport := ui.Rect{X: r.X + transcriptInset, Y: r.Y + 8, W: r.W - 2*transcriptInset, H: transcriptLine * 2}
			// Draw the original shaped layout through its last two lines,
			// preserving graphemes, word wrapping and bidi at the cut point.
			y := viewport.Y + (viewport.H-b.transcript.height)/2 - b.transcript.top
			p.Clip(viewport, 0, func() {
				p.TextLayout(b.transcript.layout, viewport.X, y, transcriptForeground)
			})
		})
}
