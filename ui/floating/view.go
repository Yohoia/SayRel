package floating

import (
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

var reTranscriptNewline = regexp.MustCompile(`\s*\n\s*`)

// Bar holds the state the floating capsule renders. It mirrors the subset of
// the original FloatingBarApp used by the voice_transcript / voice_command
// modes: the capsule plus the live transcript partial.
type Bar struct {
	Status                              Status
	Countdown                           string
	Progress                            float64
	Bars                                []float32
	Partial                             string
	Issue                               *Issue
	ActionBusy                          bool
	ActionError                         string
	ShowHoverTip                        bool
	Mode                                string
	Volume                              float32
	Shortcuts                           [3]string
	Languages                           []Language
	SelectedLanguage                    string
	onLanguage                          func(string) error
	onAddLanguage                       func()
	languageOpen                        bool
	translationWidth, translationOffset float32

	onAction    func()
	onDismiss   func()
	onPillClick func()
	onCancel    func()
	onFinish    func()

	rectMu    sync.Mutex
	alertRect ui.Rect
	pillRect  ui.Rect
}

// SetActions wires the alert's primary and dismiss buttons. It must be
// called before the window first shows, so the view never races with it.
func (b *Bar) SetActions(onAction, onDismiss func()) {
	b.onAction = onAction
	b.onDismiss = onDismiss
}

// SetCallbacks wires the capsule click and the hands-free cancel/finish
// actions. It must be called before the window first shows.
func (b *Bar) SetCallbacks(onPillClick, onCancel, onFinish func()) {
	b.onPillClick = onPillClick
	b.onCancel = onCancel
	b.onFinish = onFinish
}

func (b *Bar) setAlertRect(r ui.Rect) {
	b.rectMu.Lock()
	b.alertRect = r
	b.rectMu.Unlock()
}

// AlertRect returns the alert card's window-local bounds from the last
// built frame, empty before the alert has rendered.
func (b *Bar) AlertRect() ui.Rect {
	b.rectMu.Lock()
	r := b.alertRect
	b.rectMu.Unlock()
	return r
}

func (b *Bar) setPillRect(r ui.Rect) {
	b.rectMu.Lock()
	b.pillRect = r
	b.rectMu.Unlock()
}

// PillRect returns the capsule's window-local bounds from the last built
// frame, empty before the capsule has rendered.
func (b *Bar) PillRect() ui.Rect {
	b.rectMu.Lock()
	r := b.pillRect
	b.rectMu.Unlock()
	return r
}

// View renders the capsule and its surrounding alert, transcript, bubble and
// tooltip. The capsule is always built (opacity 0 when idle-hidden or
// long-pressing) so its size/opacity transitions can animate.
func (b *Bar) View(c *ui.Context) {
	// The floating overlay must be transparent outside the capsule; the
	// native UI root otherwise paints the window theme's (white) background.
	c.Root().Background(ui.Transparent)

	b.setAlertRect(ui.Rect{})
	m := MetricsFor(b.Status, b.Countdown != "")

	background := capsuleBackground
	if m.Starting {
		background = capsuleBackgroundStarting
	}
	border := capsuleBorder

	ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.End).Padding(8).Children(func() {
		if b.Status == StatusError && b.Issue != nil {
			b.floatingAlert(c)
		}
		if b.Status == StatusLongPressing {
			b.longPressBubble(c)
		}
		if b.recordingModeVisible() {
			b.modeIndicator(c)
		}
		if b.Status == StatusHover && b.ShowHoverTip {
			b.hoverTooltip(c)
		}
		capsule := ui.Box(c).Size(m.Width, m.Height).Radius(radius).
			Background(background).Border(1, border)
		if !m.Starting {
			capsule = capsule.PaddingX(m.PadX).PaddingY(m.PadY)
		}
		if b.Status == StatusHover || b.Status == StatusError {
			capsule = capsule.
				Shadow(0, 2, 4, 0, ui.RGBA(0, 0, 0, 0.25)).
				Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, 0.15)).
				Shadow(0, 25, 30, 0, ui.RGBA(0, 0, 0, 0.25))
		} else {
			capsule = capsule.
				Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, 0.15)).
				Shadow(0, 25, 30, 0, ui.RGBA(0, 0, 0, 0.25))
		}
		capsule.Key("capsule").
			Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: capsuleEase})
		opacity := capsule.AnimateTo("opacity", m.Opacity, ui.Animation{Duration: 200 * time.Millisecond, Ease: capsuleEase})
		capsule.Opacity(opacity)
		if capsule.Clicked() && b.onPillClick != nil {
			switch b.Status {
			case StatusIdleHidden, StatusHover, StatusError:
				b.onPillClick()
			}
		}
		capsule.Draw(func(p *ui.Painter, r ui.Rect) {
			if b.recordingModeVisible() {
				drawModeGlow(p, r, b.Mode, b.Volume, false)
			}
			if m.Refining {
				inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
				p.Clip(inner, inner.H/2, func() {
					p.Fill(ui.Rect{X: inner.X, Y: inner.Y, W: inner.W * float32(b.Progress) / 100, H: inner.H}, progressFill, 0)
				})
				drawThinkingText(p, r, p.Now())
				p.AnimationFrame()
			}
		})
		capsule.Children(func() { b.content(c, m) })
		if rect := capsule.Bounds(); rect.W > 0 && rect.H > 0 {
			b.setPillRect(rect)
		} else {
			c.AnimationFrame()
		}
	})
}

// showTranscript mirrors the original LiveTranscript mount condition:
// non-empty partial text during recording, hands-free and dictating phases.
func (b *Bar) showTranscript() bool {
	if strings.TrimSpace(b.Partial) == "" {
		return false
	}
	switch b.Status {
	case StatusRecording, StatusHandsFree, StatusRecordingDictating, StatusHandsFreeDictating:
		return true
	default:
		return false
	}
}

const (
	transcriptWidth  = 360
	transcriptHeight = 28
	transcriptFade   = 30
	transcriptFont   = 15
	transcriptMargin = 16
)

// transcript draws the live partial above the capsule, mirroring
// LiveTranscript.tsx: 360×28, follow offset, breathing cursor while
// recording, and a left/right fade in place of the original mask-image.
func (b *Bar) transcript(c *ui.Context) {
	recording := b.Status == StatusRecording || b.Status == StatusHandsFree
	text := normalizeTranscript(b.Partial)
	span := ui.Span{Text: text, Size: transcriptFont}
	textW, textH := c.MeasureText(0, span)

	trackWidth := textW
	if recording {
		trackWidth += 8
	}
	remaining := transcriptWidth - trackWidth
	target := min(remaining/2, remaining-24)

	box := ui.Box(c).Size(transcriptWidth, transcriptHeight).Margin(0, 0, transcriptMargin, 0)
	box.Key("transcript").
		Transition(ui.ElementTransition{Duration: 220 * time.Millisecond, Ease: alertEase, Enter: &ui.Motion{Opacity: 0}})
	offset := box.AnimateTo("offset", target, ui.Animation{Duration: 280 * time.Millisecond, Ease: ui.EaseOut})
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTranscriptText(p, r, span, offset, textH)
		if recording {
			cursorX := r.X + offset + textW + 6
			cursorY := r.Y + (r.H-14)/2
			p.Fill(ui.Rect{X: cursorX, Y: cursorY, W: 2, H: 14}, transcriptForeground.Alpha(cursorAlpha(p)), 2)
		}
		p.AnimationFrame()
	})
}

// longPressBubble mirrors the long-pressing status bubble from App.tsx:
// a paper card above the (hidden) capsule prompting tap-to-start/tap-to-stop.
func (b *Bar) longPressBubble(c *ui.Context) {
	card := ui.Column(c).Width(400).MinWidth(360).MaxWidth(440).Margin(0, 0, 14, 0).Padding(8).Radius(8).Border(1, alertBorder).Background(longPressBackground).
		Shadow(0, 0, 20, 0, ui.RGBA(17, 17, 17, 0.15)).Shadow(0, 25, 30, 0, ui.RGBA(17, 17, 17, 0.25))
	card.Children(func() {
		ui.Row(c).FillWidth().Padding(8, 8, 0, 8).Gap(8).Center().Children(func() {
			floatingLogo(c)
			ui.Text(c, ft(c, "floating_bar__alert__do_not_hold_just_press__title")).FontSize(14).FixedLineHeight(16).FontWeight(500).TextColor(longPressForeground)
		})
		ui.Column(c).FillWidth().Padding(8).Gap(8).Children(func() {
			ui.Row(c).FillWidth().Center().Gap(4).Children(func() {
				ui.Text(c, ft(c, "floating_bar__alert__do_not_hold_just_press__desc_prefix")).FontSize(14).FixedLineHeight(22).TextColor(longPressForeground.Alpha(.7))
				shortcutCaps(c, b.Shortcuts[0])
				ui.Text(c, ft(c, "floating_bar__alert__do_not_hold_just_press__desc_suffix")).FontSize(14).FixedLineHeight(22).TextColor(longPressForeground.Alpha(.7))
			})
			ui.Column(c).FillWidth().Border(1, alertBorder).Radius(8).Clip().Background(ui.RGBA(119, 119, 119, .1)).Children(func() {
				for i, key := range []string{"dictate", "translate", "ask_anything"} {
					ui.Row(c).FillWidth().BorderWidth(float32(min(i, 1)), 0, 0, 0).BorderColor(alertBorder).Children(func() {
						ui.Box(c).Width(138).Padding(8, 12).Children(func() {
							ui.Text(c, ft(c, "floating_bar__alert__do_not_hold_just_press__table_"+key)).FontSize(14).FontWeight(500).TextColor(alertDescription)
						})
						ui.Row(c).Grow(1).Padding(8, 12).BorderWidth(0, 0, 0, 1).BorderColor(alertBorder).Children(func() { shortcutCaps(c, b.Shortcuts[i]) })
					})
				}
			})
		})
	})
	b.rememberAlert(card, c)
}

// hoverTooltip mirrors .floating-tooltip: the "Click to start dictating"
// hint shown 250ms after the idle capsule is hovered.
func (b *Bar) hoverTooltip(c *ui.Context) {
	ui.Box(c).Margin(0, 0, 14, 0).Padding(6, 10).Radius(8).
		Background(tooltipBackground).
		Shadow(0, 4, 6, -2, ui.RGBA(17, 17, 17, 0.03)).
		Shadow(0, 12, 16, -4, ui.RGBA(17, 17, 17, 0.10)).
		Shadow(0, 0, 1, 0, tooltipForeground.Alpha(0.55)).
		Children(func() {
			ui.Text(c, ft(c, "microphone__voice_recording_control__tooltip__click_to_start")).FontSize(12).FixedLineHeight(18).TextColor(tooltipForeground)
		})
}

// normalizeTranscript mirrors LiveTranscript's text.replace(/\s*\n\s*/g, ' ').
func normalizeTranscript(s string) string {
	return reTranscriptNewline.ReplaceAllString(s, " ")
}

// drawTranscriptText paints the transcript once with full alpha across the
// middle and, where the original applies a linear mask, re-paints the left
// and right 30px in slices that ramp toward transparent.
func drawTranscriptText(p *ui.Painter, r ui.Rect, span ui.Span, offset, textH float32) {
	y := r.Y + (r.H-textH)/2
	draw := func(fromX, toX float32, alpha float32) {
		p.Clip(ui.Rect{X: fromX, Y: r.Y, W: toX - fromX, H: r.H}, 0, func() {
			s := span
			s.Color = transcriptForeground.Alpha(alpha)
			p.RichText(r.X+offset, y, 0, s)
		})
	}

	draw(r.X+transcriptFade, r.X+r.W-transcriptFade, 1)
	const steps = 8
	for i := 0; i < steps; i++ {
		lo := r.X + transcriptFade*float32(i)/steps
		hi := r.X + transcriptFade*float32(i+1)/steps
		draw(lo, hi, float32(i+1)/steps)
	}
	for i := 0; i < steps; i++ {
		lo := r.X + r.W - transcriptFade + transcriptFade*float32(i)/steps
		hi := r.X + r.W - transcriptFade + transcriptFade*float32(i+1)/steps
		draw(lo, hi, float32(steps-i)/steps)
	}
}

// cursorAlpha mirrors the transcript-breathe keyframes: opacity eases
// between .25 and .9 over 1.1s, then reverses.
func cursorAlpha(p *ui.Painter) float32 {
	const cycle = 2200 // 1.1s forward + 1.1s back
	t := float32(p.Now().UnixMilli()%cycle) / cycle
	var phase float32
	if t < 0.5 {
		phase = t / 0.5
	} else {
		phase = (1 - t) / 0.5
	}
	phase = phase * phase * (3 - 2*phase)
	return 0.25 + phase*0.65
}

// floatingAlert mirrors src/renderer/floating-bar/FloatingAlert.tsx and its
// styles: a paper card above the capsule with an info glyph, a centered
// title, the issue description, optional retained/action-error lines and the
// primary + Close actions. It renders the exact copy for every issue kind.
func (b *Bar) floatingAlert(c *ui.Context) {
	content := AlertContent(*b.Issue)
	card := ui.Column(c).Margin(0, 0, 14, 0).MaxWidth(360).Padding(16).Radius(8).
		Border(1, alertBorder).Background(alertBackground).
		Shadow(0, 25, 30, 0, ui.RGBA(0, 0, 0, 0.25)).
		Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, 0.15))
	card.Key("alert").
		Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: alertEase,
			Enter: &ui.Motion{Y: 5, Opacity: 0, Scale: 0.98}})
	card.Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
			alertInfoIcon(c)
			ui.Text(c, fl(c, content.Title)).Grow(1).FontSize(14).FontWeight(500).
				LineHeight(1.43).TextColor(alertTitle).TextAlign(ui.Center)
			b.alertCloseButton(c)
		})
		ui.Text(c, fl(c, content.Description)).Padding(8, 0, 0, 0).FontSize(12).LineHeight(1.333).
			TextColor(alertDescription).TextAlign(ui.Center)
		if b.Issue.Kind == IssueProcessing && b.Issue.CanRetry {
			ui.Text(c, fl(c, RetainedText)).Padding(8, 0, 0, 0).FontSize(12).LineHeight(1.333).
				TextColor(alertDescription).TextAlign(ui.Center)
		}
		if b.ActionError != "" {
			ui.Text(c, b.ActionError).Padding(8, 0, 0, 0).FontSize(12).LineHeight(1.333).
				TextColor(alertTitle).TextAlign(ui.Center)
		}
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Justify(ui.Center).Padding(16, 0, 0, 0).Children(func() {
			b.alertActionButton(c, primaryActionLabel(b.ActionBusy, content.Action), true)
			b.alertActionButton(c, CloseText, false)
		})
	})
	if rect := card.Bounds(); rect.W > 0 && rect.H > 0 {
		b.setAlertRect(rect)
	} else {
		// Bounds reports the previous frame, so ask for one more while the
		// alert first appears to make its hit region available.
		c.AnimationFrame()
	}
}

// alertInfoIcon draws the original 20x20 info glyph (circle r7.5, stem and
// dot).
func alertInfoIcon(c *ui.Context) {
	ui.Box(c).Size(20, 20).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(ui.Rect{X: r.X + 2.5, Y: r.Y + 2.5, W: 15, H: 15}, infoIcon, 7.5, 1.5)
		drawLine(p, r.X+10, r.Y+5.5, r.X+10, r.Y+10.5, 1.8, infoIcon)
		drawLine(p, r.X+10, r.Y+13.5, r.X+10, r.Y+14, 1.8, infoIcon)
	})
}

// alertCloseButton is the 20x20 dismiss button in the original ink-tertiary.
func (b *Bar) alertCloseButton(c *ui.Context) {
	btn := ui.ButtonBase(c).Size(20, 20).Radius(3)
	btn.Children(func() {
		ui.Box(c).Size(20, 20).Draw(func(p *ui.Painter, r ui.Rect) {
			drawLine(p, r.X+4, r.Y+4, r.X+16, r.Y+16, 1.5, alertClose)
			drawLine(p, r.X+16, r.Y+4, r.X+4, r.Y+16, 1.5, alertClose)
		})
	})
	if btn.Clicked() && b.onDismiss != nil {
		b.onDismiss()
	}
}

// alertActionButton draws one of the two FloatingAlert actions with the
// original 32px min-height, 3px radius and accent / transparent faces.
func (b *Bar) alertActionButton(c *ui.Context, label string, primary bool) {
	face := alertPrimaryBackground
	text := alertPrimaryForeground
	if !primary {
		face = ui.Transparent
		text = alertSecondaryForeground
	}
	btn := ui.ButtonBase(c).AlignItems(ui.Center).Justify(ui.Center).MinHeight(32).
		Padding(6, 12).Radius(3).Border(1, alertBorder).Background(face)
	btn.Children(func() {
		ui.Text(c, fl(c, label)).FontSize(13).LineHeight(1.38).TextColor(text)
	})
	if btn.Clicked() {
		if primary && b.onAction != nil {
			b.onAction()
		} else if !primary && b.onDismiss != nil {
			b.onDismiss()
		}
	}
}

// primaryActionLabel mirrors the busy primary label from FloatingAlert.tsx.
func primaryActionLabel(busy bool, action string) string {
	if busy {
		return BusyActionText
	}
	return action
}

func (b *Bar) content(c *ui.Context, m Metrics) {
	switch b.Status {
	case StatusHover, StatusError:
		statusDots(c)
	case StatusStartingMicrophone:
		b.starting(c)
	case StatusRecording, StatusHandsFree:
		b.recorder(c, m)
	case StatusRecordingDictating, StatusHandsFreeDictating:
		// The capsule painter fills the full inner border, before its content.
	}
}

func statusDots(c *ui.Context) {
	ui.Row(c).Fill().Center().Gap(2).Children(func() {
		for i := 0; i < 10; i++ {
			ui.Box(c).Size(2, 2).Background(statusDot)
		}
	})
}

// starting draws the blurred 27px sweep the original animates while the
// microphone spins up (loadingMove: -27px to 54px over 500ms).
func (b *Bar) starting(c *ui.Context) {
	ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
		p.Clip(r, r.H/2, func() {
			drawStartingGlow(p, r, p.Now())
		})
		p.AnimationFrame()
	})
}

// recorder draws the 38px waveform plus, in hands-free, the cancel and
// finish actions and the optional countdown.
func (b *Bar) recorder(c *ui.Context, m Metrics) {
	ui.Row(c).Fill().Center().Gap(8).Children(func() {
		if m.HandsFree {
			b.action(c, false)
		}
		b.waveform(c)
		if b.Countdown != "" {
			ui.Text(c, b.Countdown).FontSize(12).TextColor(countdownText)
		}
		if m.HandsFree {
			b.action(c, true)
		}
	})
}

// action draws the 24×24 cancel (check=false) or finish (check=true) button.
func (b *Bar) action(c *ui.Context, finish bool) {
	btn := ui.ButtonBase(c).Size(24, 24).Radius(12)
	btn.Children(func() {
		ui.Box(c).Size(24, 24).Radius(12).Draw(func(p *ui.Painter, r ui.Rect) {
			bg := cancelActionBackground
			fg := cancelActionForeground
			if finish {
				bg = finishActionBackground
				fg = finishActionForeground
			}
			p.Fill(r, bg, 12)
			if finish {
				drawLine(p, r.X+6, r.Y+12, r.X+10, r.Y+16, 1.8, fg)
				drawLine(p, r.X+10, r.Y+16, r.X+17, r.Y+8, 1.8, fg)
			} else {
				drawLine(p, r.X+8, r.Y+8, r.X+16, r.Y+16, 1.8, fg)
				drawLine(p, r.X+16, r.Y+8, r.X+8, r.Y+16, 1.8, fg)
			}
		})
	})
	if btn.Clicked() {
		if finish && b.onFinish != nil {
			b.onFinish()
		} else if !finish && b.onCancel != nil {
			b.onCancel()
		}
	}
}

func (b *Bar) waveform(c *ui.Context) {
	ui.Box(c).Size(38, 24).Draw(func(p *ui.Painter, r ui.Rect) {
		bars := b.Bars
		if len(bars) == 0 {
			bars = idleWaveBars()
		}
		const barWidth, gap = 2, 2
		total := float32(len(bars))*barWidth + float32(len(bars)-1)*gap
		x := r.X + (r.W-total)/2
		for _, h := range bars {
			if h < 2 {
				h = 2
			}
			y := r.Y + (r.H-h)/2
			p.Fill(ui.Rect{X: x, Y: y, W: barWidth, H: h}, waveformBarActive, 9999)
			x += barWidth + gap
		}
		p.AnimationFrame()
	})
}

// idleWaveBars mirrors the initial Waveform state: ten idle bars of height 2.
func idleWaveBars() []float32 {
	const count = 10
	bars := make([]float32, count)
	for i := range bars {
		bars[i] = 2
	}
	return bars
}

// refining draws the progress fill and the "Thinking" shimmer label.
func (b *Bar) refining(c *ui.Context) {
	ui.Box(c).Fill().Children(func() {
		ui.Box(c).Absolute().Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			if b.Progress > 0 {
				p.Clip(r, r.H/2, func() {
					w := r.W * float32(b.Progress) / 100
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, progressFill, 0)
				})
			}
			p.AnimationFrame()
		})
		ui.Box(c).Absolute().Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			drawThinkingText(p, r, p.Now())
			p.AnimationFrame()
		})
	})
}

// Painter.Line only supports horizontal and vertical lines.
func drawLine(p *ui.Painter, x0, y0, x1, y1, width float32, color ui.Color) {
	path := ui.Path{}
	path.MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(&path, width, color)
}
