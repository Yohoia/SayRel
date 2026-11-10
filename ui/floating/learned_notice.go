package floating

// LiquidType v0.2.0 notification timing and ring behavior (MIT), presented
// within the existing Typeless alert surface, typography and action pill.
import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

type LearnedNotice struct {
	Words           []string
	Undo            func() error
	OnDismiss       func()
	until           time.Time
	hovered, undone bool
	ringStart       time.Time
	ringDuration    time.Duration
	ringFrom        float32
	frozen          float32
	Error           string
}

func (n *LearnedNotice) Hold() time.Duration {
	return time.Duration(min(6., 4.+.4*float64(len(n.Words)-1)) * float64(time.Second))
}
func (n *LearnedNotice) start(now time.Time) {
	if !n.until.IsZero() {
		return
	}
	n.until = now.Add(n.Hold())
	n.ringStart, n.ringDuration, n.ringFrom = now, n.Hold(), 1
}
func (n *LearnedNotice) ring(now time.Time) float32 {
	if n.hovered {
		return n.frozen
	}
	if n.ringDuration <= 0 {
		return 1
	}
	return n.ringFrom * float32(max(0., min(1., 1.-float64(now.Sub(n.ringStart))/float64(n.ringDuration))))
}
func (n *LearnedNotice) hover(inside bool, now time.Time) {
	if n.undone || inside == n.hovered {
		return
	}
	if inside {
		n.frozen = n.ring(now)
	} else {
		n.until = now.Add(1500 * time.Millisecond)
		n.ringStart, n.ringDuration, n.ringFrom = now, 1500*time.Millisecond, n.frozen
	}
	n.hovered = inside
}
func (b *Bar) learnedWordNotice(c *ui.Context) {
	n := b.LearnedNotice
	if n == nil || b.Issue != nil || b.Status != StatusIdleHidden && b.Status != StatusHover {
		return
	}
	n.start(c.Now())
	if !n.hovered && !c.Now().Before(n.until) {
		b.LearnedNotice = nil
		if n.OnDismiss != nil {
			n.OnDismiss()
		}
		return
	}
	width, _ := c.Size()
	cardWidth := min(float32(360), max(1, width-32))
	card := ui.Column(c).Margin(0, 0, 14, 0).MaxWidth(cardWidth).Padding(8).Gap(8).Radius(8).Border(1, alertBorder).Background(alertBackground).
		Shadow(0, 25, 30, 0, ui.RGBA(0, 0, 0, .25)).Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, .15))
	card.Key("learned-notice").Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
				if n.undone {
					title := fmt.Sprintf(fl(c, "Got it, won't learn %s"), strings.Join(n.Words, ", "))
					if len(n.Words) > 1 {
						title = fmt.Sprintf(fl(c, "Got it, won't learn these %d words"), len(n.Words))
					}
					ui.Text(c, title).FontSize(14).FontWeight(500).FixedLineHeight(20).TextColor(alertTitle).Wrap()
				} else if len(n.Words) == 1 {
					title := strings.ReplaceAll(ft(c, "floating_bar__alert__dictionary_auto_added__title"), "{{SAFE_WORD}}", n.Words[0])
					ui.Text(c, title).FontSize(14).FontWeight(500).FixedLineHeight(20).TextColor(alertTitle).Wrap()
				} else {
					// Keep every spelling rather than truncating a comma-joined title. An
					// unusually large batch scrolls inside the notice; Undo stays reachable.
					text := strings.Join(n.Words, "  ·  ")
					font := ui.Font{Family: c.Theme().Font, Size: 14, Weight: 500, LineHeight: 20. / 14}
					_, height := ui.ShapeText(text, font, max(1, cardWidth-112)).Size()
					ui.Scroll(c).FillWidth().Height(min(220, height)).Children(func() {
						ui.Text(c, text).FillWidth().FontSize(14).FontWeight(500).FixedLineHeight(20).TextColor(alertTitle).Wrap()
					})
					ui.Text(c, fl(c, "Added to your dictionary")).FontSize(12).FixedLineHeight(16).TextColor(alertDescription).Wrap()
				}
			})
			if !n.undone {
				button := ui.ButtonBase(c).Key("learned-undo").Shrink(0).Padding(6, 10).MinHeight(32).Radius(999)
				face := ui.RGBA(119, 119, 119, .4)
				if button.Pressed() {
					face = ui.RGBA(119, 119, 119, .3)
				} else if button.Hovered() {
					face = ui.RGBA(119, 119, 119, .5)
				}
				button.Background(face).Children(func() {
					ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
						ui.Box(c).Size(18, 18).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) { drawLearnedRing(p, r, n.ring(c.Now())) })
						ui.Text(c, ft(c, "floating_bar__alert__button__undo")).FontSize(12).FixedLineHeight(16).TextColor(alertTitle)
					})
				})
				if button.Clicked() && n.Undo != nil {
					if err := n.Undo(); err != nil {
						n.Error = fl(c, "Undo failed. Try again.")
						// Keep retry available while hovered, with the usual exit grace.
						n.hover(true, c.Now())
					} else {
						n.undone, n.hovered = true, false
						n.Error = ""
						n.until = c.Now().Add(1600 * time.Millisecond)
					}
				}
			}
		})
		if n.Error != "" {
			ui.Text(c, n.Error).FontSize(12).FixedLineHeight(16).TextColor(alertDescription).Wrap()
		}
	})
	n.hover(card.Hovered(), c.Now())
	if !n.hovered && !n.undone {
		c.AnimationFrame()
	} else if !n.hovered {
		c.After(n.until.Sub(c.Now()))
	}
	if r := card.Bounds(); r.W > 0 && r.H > 0 {
		b.setAlertRect(r)
	} else {
		c.AnimationFrame()
	}
}

func drawLearnedRing(p *ui.Painter, r ui.Rect, remaining float32) {
	cx, cy, radius := r.X+r.W/2, r.Y+r.H/2, r.W/2-1
	arc := func(fraction float32, color ui.Color) {
		if fraction <= 0 {
			return
		}
		path := ui.Path{}
		steps := max(1, int(math.Ceil(64*float64(fraction))))
		for i := 0; i <= steps; i++ {
			a := -math.Pi/2 + 2*math.Pi*float64(fraction)*float64(i)/float64(steps)
			x, y := cx+radius*float32(math.Cos(a)), cy+radius*float32(math.Sin(a))
			if i == 0 {
				path.MoveTo(x, y)
			} else {
				path.LineTo(x, y)
			}
		}
		p.StrokePath(&path, 1.5, color)
	}
	arc(1, alertTitle.Alpha(.18))
	arc(remaining, alertTitle.Alpha(.85))
	// A small return arrow gives the ring a clear action, alongside its label.
	path := ui.Path{}
	path.MoveTo(cx-3, cy-1).LineTo(cx+1, cy-1).QuadTo(cx+4, cy-1, cx+4, cy+2).QuadTo(cx+4, cy+4, cx+1, cy+4)
	path.MoveTo(cx-1, cy-3).LineTo(cx-3, cy-1).LineTo(cx-1, cy+1)
	p.StrokePath(&path, 1.2, alertTitle)
}
