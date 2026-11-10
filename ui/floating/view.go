package floating

import (
	_ "embed"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/brand"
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
	ShowLiveTranscript                  bool
	MicrophoneDevice                    string
	Issue                               *Issue
	LearnedNotice                       *LearnedNotice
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
	transcript                          transcriptLayout
	microphoneNoticeUntil               time.Time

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
		b.learnedWordNotice(c)
		b.microphoneNotice(c)
		if b.showTranscript() {
			b.liveTranscript(c)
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
	if !b.ShowLiveTranscript || strings.TrimSpace(b.Partial) == "" {
		return false
	}
	switch b.Status {
	case StatusRecording, StatusHandsFree, StatusRecordingDictating, StatusHandsFreeDictating:
		return true
	default:
		return false
	}
}

// DOsqn1Op.js Co(): shortcut reference above the hidden capsule, kept
// visible until the held shortcut is released (BHIm7wKJ long_pressing).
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
				rows := 0
				for i, key := range []string{"dictate", "translate", "ask_anything"} {
					if b.Shortcuts[i] == "" {
						continue
					}
					ui.Row(c).FillWidth().BorderWidth(float32(min(rows, 1)), 0, 0, 0).BorderColor(alertBorder).Children(func() {
						ui.Box(c).Width(138).Padding(8, 12).Children(func() {
							ui.Text(c, ft(c, "floating_bar__alert__do_not_hold_just_press__table_"+key)).FontSize(14).FontWeight(500).TextColor(alertDescription)
						})
						ui.Row(c).Grow(1).Padding(8, 12).BorderWidth(0, 0, 0, 1).BorderColor(alertBorder).Children(func() { shortcutCaps(c, b.Shortcuts[i]) })
					})
					rows++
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

// floatingAlert renders a Typeless alert (Wi in BHIm7wKJ.mjs): max width
// 360, padding 16 with a description (8 without), 8px gaps, rgba(29,26,26)
// paper, 1px rgba(119,119,119,.3) border and the two shadows. The title row
// centers the Qt type icon (20x20, font-size 16) and the 14/20 #fff title;
// the closable close icon sits at its right. The description is #C9C9C9
// 12/16, centered and clamped to 5 lines; the footer adds an 8px spacer and
// one xe/na button.
func (b *Bar) floatingAlert(c *ui.Context) {
	content := AlertContent(*b.Issue)
	padding := float32(8)
	if content.Description != "" {
		padding = 16
	}
	card := ui.Column(c).Margin(0, 0, 14, 0).MaxWidth(360).Padding(padding).Radius(8).Gap(8).
		Border(1, alertBorder).Background(alertBackground).
		Shadow(0, 25, 30, 0, ui.RGBA(0, 0, 0, 0.25)).
		Shadow(0, 0, 20, 0, ui.RGBA(0, 0, 0, 0.15))
	card.Key("alert").
		Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Ease: alertEase,
			Enter: &ui.Motion{Y: 5, Opacity: 0, Scale: 0.98}})
	card.Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
			ui.Row(c).Grow(1).Gap(8).AlignItems(ui.Start).Justify(ui.Center).Children(func() {
				alertTypeIcon(c, content.Type)
				ui.Text(c, fl(c, content.Title)).FontSize(14).FontWeight(500).
					FixedLineHeight(20).TextColor(alertTitle).Wrap()
			})
			if content.Closable {
				b.alertCloseButton(c)
			}
		})
		if content.Description != "" {
			ui.Text(c, fl(c, content.Description)).FillWidth().FontSize(12).FixedLineHeight(16).
				TextColor(alertDescription).TextAlign(ui.Center).MaxLines(5).Wrap()
		}
		if content.Action != "" {
			ui.Column(c).FillWidth().AlignItems(ui.Center).Padding(8, 0, 0, 0).Children(func() {
				if content.BrandFooter {
					b.alertBrandFooter(c, content.Action)
				} else {
					b.alertPillButton(c, content.Action, 0)
				}
			})
		}
	})
	if rect := card.Bounds(); rect.W > 0 && rect.H > 0 {
		b.setAlertRect(rect)
	} else {
		// Bounds reports the previous frame, so ask for one more while the
		// alert first appears to make its hit region available.
		c.AnimationFrame()
	}
}

// alertTypeIcon is Qt[type] in a 20x20 box at font-size 16.
func alertTypeIcon(c *ui.Context, kind AlertType) {
	glyph, color := alertErrorGlyph, errorIcon
	switch kind {
	case AlertInfo:
		glyph, color = alertInfoGlyph, infoIcon
	case AlertWarning:
		glyph, color = alertWarningGlyph, warningIcon
	}
	ui.Box(c).Size(20, 20).Shrink(0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Icon(c, glyph).Size(16, 16).TextColor(color)
	})
}

// alertBrandFooter is DOsqn1Op.js na(): a full-width row with the xe button
// capped at 180px and the 56.9px #AFAFAF lockup absolutely at right 8,
// bottom 0.
func (b *Bar) alertBrandFooter(c *ui.Context, label string) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.Center).Children(func() {
		b.alertPillButton(c, label, 180)
		ui.Box(c).Absolute().Right(8).Bottom(0).Children(func() {
			brand.FloatingAlert(c)
		})
	})
}

// alertPillButton is DOsqn1Op.js xe without type "primary": a 999px pill,
// min-height 32, padding 6/12, rgba(119,119,119,.4) with .5 hover and .3
// active, and a #fff 12/16 label. maxWidth 0 means unconstrained.
func (b *Bar) alertPillButton(c *ui.Context, label string, maxWidth float32) {
	btn := ui.ButtonBase(c).AlignItems(ui.Center).Justify(ui.Center).MinHeight(32).
		Padding(6, 12).Radius(999)
	if maxWidth > 0 {
		btn.MaxWidth(maxWidth)
	}
	face := ui.RGBA(119, 119, 119, 0.40)
	if btn.Pressed() {
		face = ui.RGBA(119, 119, 119, 0.30)
	} else if btn.Hovered() {
		face = ui.RGBA(119, 119, 119, 0.50)
	}
	btn.Background(face)
	btn.Children(func() {
		ui.Text(c, fl(c, label)).FontSize(12).FixedLineHeight(16).TextColor(alertTitle).
			TextAlign(ui.Center).Wrap()
	})
	if btn.Clicked() && b.onAction != nil {
		b.onAction()
	}
}

// Qt icons in BHIm7wKJ.mjs: error is its inline 14x14 path, info and warning
// are the D03Xuq2V.js yn / Cn MUI paths, all copied from the original.
var (
	//go:embed alert-error.svg
	alertErrorSVG []byte
	//go:embed alert-info.svg
	alertInfoSVG []byte
	//go:embed alert-warning.svg
	alertWarningSVG []byte

	alertErrorGlyph   = ui.MustParseSVG(alertErrorSVG)
	alertInfoGlyph    = ui.MustParseSVG(alertInfoSVG)
	alertWarningGlyph = ui.MustParseSVG(alertWarningSVG)
)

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

// Painter.Line only supports horizontal and vertical lines.
func drawLine(p *ui.Painter, x0, y0, x1, y1, width float32, color ui.Color) {
	path := ui.Path{}
	path.MoveTo(x0, y0).LineTo(x1, y1)
	p.StrokePath(&path, width, color)
}
