package hub

import (
	_ "embed"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/yohoia/mygo-sayrel/internal/grounding"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/ui/brand"
)

type AnswerPayload struct {
	UserPrompt, SelectedText, Answer string
	WebMetadata                      *grounding.Metadata
	Insertion                        *insertion.Outcome
}
type AnswerView struct {
	payload                        AnswerPayload
	close                          func()
	onHeight                       func(float32)
	lastHeight                     float32
	expanded                       bool
	copiedUntil, promptCopiedUntil time.Time
	markdown                       markdown.Options
	measureMarkdown                markdown.Options
	headingMarkdown                [3]markdown.Options
	measureHeadings                [3]markdown.Options
	visibleAfter                   time.Time
	citationExpanded               map[int]bool
	citationMarkdown               markdown.Options
}

func NewAnswerView(payload AnswerPayload, close func()) *AnswerView {
	return &AnswerView{payload: payload, close: close}
}
func (a *AnswerView) SetPayload(payload AnswerPayload) {
	a.payload = payload
	a.expanded = false
	a.copiedUntil = time.Time{}
	a.promptCopiedUntil = time.Time{}
	a.lastHeight = 0
	a.visibleAfter = time.Time{}
	a.citationExpanded = nil
}
func (a *AnswerView) SetOnHeight(fn func(float32)) { a.onHeight = fn }
func (a *AnswerView) View(c *ui.Context) {
	c.SetTheme(Theme(c.Theme().Dark))
	c.Root().Background(ui.Transparent)
	p := paletteFor(c.Theme().Dark)
	// BLoXaKuQ measures a separate, hidden tree unconstrained by the
	// current window height. Without it a short card can never grow again.
	width, _ := c.Size()
	var measured ui.Element
	ui.Column(c.Key("answer-measure")).Absolute().Left(-24000).Top(0).Width(max(1, width-16)).Height(700).Invisible().AlignItems(ui.Center).Justify(ui.End).Children(func() {
		measured = a.cardSurface(c, p, 700, true)
	})
	if a.onHeight != nil {
		if r := measured.Bounds(); r.H > 0 {
			if a.lastHeight == 0 || abs(r.H-a.lastHeight) > 10 {
				a.lastHeight = r.H
				a.onHeight(r.H + 88)
				a.visibleAfter = c.Now().Add(150 * time.Millisecond)
				c.After(150 * time.Millisecond)
			}
		} else {
			c.AnimationFrame()
		}
	}
	root := ui.Column(c).Fill().Padding(24, 8, 64, 8).AlignItems(ui.Center).Justify(ui.End)
	if a.onHeight != nil && (a.visibleAfter.IsZero() || c.Now().Before(a.visibleAfter)) {
		root.Invisible()
	}
	root.Children(func() { a.card(c, p) })
	if c.Shortcut(0, ui.KeyEscape) && a.close != nil {
		a.close()
	}
}

// Typeless BKM3Eizp.js ue/ce/se: 744px, 400–700px high, 16px
// outer padding/gaps, a two-line prompt, and the 51px answer header.
func (a *AnswerView) card(c *ui.Context, p palette) ui.Element {
	_, height := c.Size()
	return a.cardSurface(c, p, max(1, min(700, height-88)), false)
}

func (a *AnswerView) cardSurface(c *ui.Context, p palette, maxHeight float32, measuring bool) ui.Element {
	card := ui.Column(c).Key("answer-card").Width(744).MaxWidthPercent(100).MinHeight(min(400, maxHeight)).MaxHeight(maxHeight).Padding(16).Gap(16).Radius(16).Border(1, ui.RGBA(119, 119, 119, 0.3)).Background(p.backgroundBottomLayer)
	if !measuring {
		card.Shadow(0, 25, 30, 0, ui.RGBA(17, 17, 17, 0.25)).Shadow(0, 0, 20, 0, ui.RGBA(17, 17, 17, .15))
	}
	card.Children(func() {
		ui.Row(c).Height(20).Shrink(0).AlignItems(ui.Center).Children(func() {
			ui.Row(c).Grow(1).Justify(ui.Center).AlignItems(ui.Center).Children(func() { brand.Answer(c) })
			if compactIcon(c, p, "answer-close", "关闭答案", "close").Size(24, 24).Tooltip(localized(c, "关闭 · Esc")).Clicked() && a.close != nil {
				a.close()
			}
		})
		scroll(c.Key("answer-content")).Column().Grow(1).Shrink(1).Gap(16).Children(func() {
			var promptSurface ui.Element

			if a.payload.UserPrompt != "" {
				promptSurface = ui.Column(c).Padding(0, 12, 0, 16).Gap(4)
				promptSurface.Children(func() {
					w, _ := c.Size()
					width := min(744, w-16) - 34 - 28 - 14 - 22 - 16
					promptHeight := answerTextHeight(c, width, a.payload.UserPrompt)
					selectedHeight := answerTextHeight(c, width, a.payload.SelectedText)
					overflow := promptHeight+selectedHeight > 44
					collapsed := ui.Column(c).FillWidth().Clip()
					if !a.expanded {
						collapsed.MaxHeight(44)
					}
					collapsed.Children(func() {
						ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
							ui.Icon(c, referenceIcons["mic"]).Size(14, 22).TextColor(p.textTertiary)
							hubText(c, a.payload.UserPrompt).Grow(1).Basis(0).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).Wrap().Selectable()
							label := "复制提问"
							if c.Now().Before(a.promptCopiedUntil) {
								label = "已复制"
							}
							if answerCopy(c, p, "answer-copy-prompt", label, c.Now().Before(a.promptCopiedUntil)).Clicked() && !measuring {
								c.WriteClipboard(strings.TrimSpace(a.payload.UserPrompt + "\n" + a.payload.SelectedText))
								a.promptCopiedUntil = c.Now().Add(3 * time.Second)
								c.After(3 * time.Second)
							}
						})
						if a.payload.SelectedText != "" {
							ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
								ui.Box(c).Size(14, 22).Draw(func(painter *ui.Painter, r ui.Rect) {
									painter.Fill(ui.Rect{X: r.X + 6.5, Y: r.Y + 4, W: 1, H: 14}, p.fillSelected, 1)
								})
								hubText(c, a.payload.SelectedText).Grow(1).Basis(0).FontSize(14).FixedLineHeight(22).TextColor(p.textTertiary).Wrap().Selectable()
								ui.Box(c).Size(26, 22)
							})
						}
						if overflow && !a.expanded {
							ui.Row(c).Absolute().Bottom(3).Right(22).AlignItems(ui.Center).Children(func() {
								ui.Box(c).Size(50, 16).Gradient(ui.Transparent, p.backgroundBottomLayer, 90)
								btn := ui.ButtonBase(c.Key("answer-expand")).PaddingX(4).Background(p.backgroundBottomLayer).Label("...更多")
								btn.Children(func() { hubText(c, "...更多").FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary) })
								if btn.Clicked() {
									a.expanded = true
								}
							})
						}
					})
					if overflow && a.expanded {
						btn := ui.ButtonBase(c.Key("answer-expand")).AlignSelf(ui.Start).Padding(0).Margin(0, 0, 0, 22).Label("显示更少")
						btn.Children(func() { hubText(c, "显示更少").FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary) })
						if btn.Clicked() {
							a.expanded = false
						}
					}
				})
			}

			// se grows to fill the card's minimum height in Typeless. A mygo
			// scroll container lays children out at their intrinsic height, so
			// account for the 16px padding/gaps and 20px logo row explicitly.
			minimumAnswerHeight := min(400, maxHeight) - 34 - 20 - 16
			if a.payload.UserPrompt != "" {
				minimumAnswerHeight -= promptSurface.Bounds().H + 16
			}
			ui.Column(c).MinHeight(max(0, minimumAnswerHeight)).Grow(1).Shrink(0).Radius(12).Border(1, p.borderThin).Clip().Background(p.backgroundMain).Children(func() {
				if message := insertion.StatusText(a.payload.Insertion); message != nil {
					hubText(c, *message).Padding(12, 16).FontSize(13).FixedLineHeight(20).TextColor(p.errorMain).Wrap().BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin)
				}
				ui.Row(c).Height(51).Shrink(0).AlignItems(ui.Center).Padding(12, 12, 12, 16).Gap(8).BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin).Children(func() {
					ui.Icon(c, answerSparkle).Size(14, 14).TextColor(p.textSecondary)
					hubText(c, "回答").Grow(1).FontSize(16).FixedLineHeight(20).FontWeight(590).TextColor(p.textSecondary)
					label := "复制答案"
					if c.Now().Before(a.copiedUntil) {
						label = "已复制"
					}
					if answerCopy(c, p, "answer-copy", label, c.Now().Before(a.copiedUntil)).Clicked() && !measuring {
						c.WriteClipboard(answerPlainText(a.payload.Answer))
						a.copiedUntil = c.Now().Add(3 * time.Second)
						c.After(3 * time.Second)
					}
				})
				options, headings := &a.markdown, &a.headingMarkdown
				if measuring {
					options, headings = &a.measureMarkdown, &a.measureHeadings
				}
				configureAnswerMarkdown(options, headings, p)
				headingBlock := options.Block
				options.Block = func(c *ui.Context, d *parser.Document, i int) bool {
					if headingBlock(c, d, i) {
						return true
					}
					return a.citationParagraph(c, p, d, i, options.Theme, measuring)
				}
				ui.Box(c).Padding(12, 16).Children(func() { markdown.View(c, a.payload.Answer, options) })
			})
		})
	})
	return card
}

// Original SVG paths from BKM3Eizp.js (K/re).
//
//go:embed assets/answer-copy.svg
var answerCopySVG []byte

//go:embed assets/answer-sparkle.svg
var answerSparkleSVG []byte

var answerCopyIcon = ui.MustParseSVG(answerCopySVG)
var answerSparkle = ui.MustParseSVG(answerSparkleSVG)

func answerCopy(c *ui.Context, p palette, key, label string, copied bool) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(22, 22).Radius(4).Center().Label(localized(c, label)).Tooltip(localized(c, label))
	color, icon := p.textTertiary, answerCopyIcon
	if copied {
		color, icon = c.Theme().Success, referenceIcons["check"]
		b.Background(p.fillSelected)
	} else if b.Hovered() {
		b.Background(p.fillHover)
	}
	b.Children(func() { ui.Icon(c, icon).Size(14, 14).TextColor(color) })
	return b
}

func configureAnswerMarkdown(options *markdown.Options, headings *[3]markdown.Options, p palette) {
	text, heading, strong := ui.RGBA(0, 0, 0, .87), ui.Hex("#111827"), ui.Hex("#0f172a")
	if p.backgroundBottomLayer == ui.Hex("#111111") {
		text, heading, strong = ui.Hex("#d1d5db"), ui.Hex("#ffffff"), ui.Hex("#ffffff")
	}
	options.Theme = &markdown.Theme{FontSize: 17, LineHeight: 28.0 / 17, Text: text, Muted: heading, Strong: strong, BlockSpacing: 16.0 / 17, StrongWeight: 600, ItemSpacing: 0.001, ListIndent: 1.5}
	for i, size := range []float32{30, 24, 20} {
		options.Theme.Headings[i] = markdown.HeadingStyle{Size: size / 17, Weight: 700, Bottom: size * .5 / 17, Color: heading}
		line := []float32{34, 28, 24}[i]
		copy := *options.Theme
		copy.LineHeight = line / size
		headings[i].Theme = &copy
		headings[i].ShareSelection = true
	}
	// Keep the framework's inline Markdown and selection handling, while
	// applying Typeless's explicit 30/34, 24/28 and 20/24 heading metrics.
	options.Block = func(c *ui.Context, d *parser.Document, i int) bool {
		b := d.Block(i)
		if b.Kind != parser.Heading || b.Level > 3 {
			return false
		}
		markdown.View(c, d.Source()[b.Start:b.End], &headings[b.Level-1])
		return true
	}
}
func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
func answerPlainText(source string) string {
	d := parser.Parse(source)
	parts := []string{}
	for i := 0; i < d.Len(); i++ {
		b := d.Block(i)
		if in := d.Inlines(i); len(in) > 0 {
			parts = append(parts, parser.PlainText(in))
		} else if b.Kind == parser.CodeBlock {
			parts = append(parts, strings.TrimRight(d.Lines(i), "\n"))
		}
	}
	return strings.Join(parts, "\n\n")
}

func (a *App) answerDialogView(c *ui.Context, p palette) {
	ui.DialogBase(c, &a.answerDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Column().MaxWidthPercent(94)
		if a.answer != nil {
			panel.Children(func() { a.answer.card(c, p) })
		}
	})
}

func answerTextHeight(c *ui.Context, width float32, value string) float32 {
	if value == "" {
		return 0
	}
	_, single := c.MeasureText(0, ui.Span{Text: "M", Size: 14})
	_, height := c.MeasureText(width, ui.Span{Text: value, Size: 14})
	if single <= 0 {
		return height
	}
	return float32(math.Ceil(float64(height/single))) * 22
}
