package hub

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

type AnswerPayload struct{ UserPrompt, SelectedText, Answer string }
type AnswerView struct {
	payload                        AnswerPayload
	close                          func()
	onHeight                       func(float32)
	lastHeight                     float32
	expanded                       bool
	copiedUntil, promptCopiedUntil time.Time
	markdown                       markdown.Options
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
}
func (a *AnswerView) SetOnHeight(fn func(float32)) { a.onHeight = fn }
func (a *AnswerView) View(c *ui.Context) {
	c.SetTheme(Theme(c.Theme().Dark))
	c.Root().Background(ui.Transparent)
	p := paletteFor(c.Theme().Dark)
	ui.Column(c).Fill().Padding(24, 8, 64, 8).AlignItems(ui.Center).Justify(ui.End).Children(func() { a.card(c, p) })
	if c.Shortcut(0, ui.KeyEscape) && a.close != nil {
		a.close()
	}
}

// Typeless BKM3Eizp.js ue/ce/se: 744px, 400–700px high, 16px
// outer padding/gaps, a two-line prompt, and the 51px answer header.
func (a *AnswerView) card(c *ui.Context, p palette) ui.Element {
	_, height := c.Size()
	maxHeight := min(700, height-88)
	card := ui.Column(c).Width(744).MaxWidthPercent(100).MinHeight(min(400, maxHeight)).MaxHeight(maxHeight).Padding(16).Gap(16).Radius(16).Border(1, ui.RGBA(119, 119, 119, 0.3)).Background(p.backgroundBottomLayer).Shadow(0, 25, 30, 0, ui.RGBA(17, 17, 17, 0.25))
	if a.onHeight != nil {
		card.Draw(func(_ *ui.Painter, r ui.Rect) {
			if a.lastHeight == 0 || abs(r.H-a.lastHeight) > 10 {
				a.lastHeight = r.H
				a.onHeight(r.H + 88)
			}
		})
	}
	card.Children(func() {
		ui.Row(c).Height(20).Children(func() {
			ui.Box(c).Grow(1).Center().Children(func() {
				hubText(c, "SayRel").Font("Prompt").FontSize(18).FixedLineHeight(20).FontWeight(600).TextColor(p.textPrimary)
			})
			if compactIcon(c, p, "answer-close", "关闭答案", "close").Size(24, 24).Tooltip(localized(c, "关闭 · Esc")).Clicked() && a.close != nil {
				a.close()
			}
		})
		ui.Scroll(c.Key("answer-content")).Shrink(1).Children(func() {
			ui.Column(c).Gap(16).Children(func() {

				if a.payload.UserPrompt != "" {
					ui.Column(c).PaddingX(12).Gap(4).Children(func() {
						w, _ := c.Size()
						width := min(744, w-16) - 32 - 24 - 14 - 22 - 16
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
								icon, label := "copy", "复制提问"
								if c.Now().Before(a.promptCopiedUntil) {
									icon, label = "check", "已复制"
								}
								if compactIcon(c, p, "answer-copy-prompt", label, icon).Size(22, 22).Clicked() {
									c.WriteClipboard(strings.TrimSpace(a.payload.UserPrompt + "\n" + a.payload.SelectedText))
									a.promptCopiedUntil = c.Now().Add(3 * time.Second)
									c.After(3 * time.Second)
								}
							})
							if a.payload.SelectedText != "" {
								ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
									ui.Box(c).Size(14, 22).Draw(func(painter *ui.Painter, r ui.Rect) {
										painter.Line(r.X+5, r.Y+4, r.X+5, r.Y+14, 1, p.textTertiary)
										painter.Line(r.X+5, r.Y+14, r.X+12, r.Y+14, 1, p.textTertiary)
									})
									hubText(c, a.payload.SelectedText).Grow(1).Basis(0).FontSize(14).FixedLineHeight(22).TextColor(p.textTertiary).Wrap().Selectable()
									ui.Box(c).Size(22, 22)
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
							btn := ui.ButtonBase(c.Key("answer-expand")).Margin(0, 0, 0, 22).Label("显示更少")
							btn.Children(func() { hubText(c, "显示更少").FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary) })
							if btn.Clicked() {
								a.expanded = false
							}
						}
					})
				}

				ui.Column(c).Radius(12).Border(1, p.borderThin).Clip().Background(p.backgroundMain).Children(func() {
					ui.Row(c).Height(51).Padding(12, 12, 12, 16).Gap(8).BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin).Children(func() {
						ui.Icon(c, referenceIcons["sparkle"]).Size(14, 14).TextColor(p.textSecondary)
						hubText(c, "回答").Grow(1).FontSize(16).FixedLineHeight(20).FontWeight(590).TextColor(p.textSecondary)
						icon, label := "copy", "复制答案"
						if c.Now().Before(a.copiedUntil) {
							icon, label = "check", "已复制"
						}
						if compactIcon(c, p, "answer-copy", label, icon).Size(22, 22).Clicked() {
							c.WriteClipboard(answerPlainText(a.payload.Answer))
							a.copiedUntil = c.Now().Add(3 * time.Second)
							c.After(3 * time.Second)
						}
					})
					a.markdown.Theme = &markdown.Theme{FontSize: 17, LineHeight: 28.0 / 17, Text: p.textPrimary, Muted: p.textTertiary, BlockSpacing: 16.0 / 17}
					ui.Box(c).Padding(12, 16).Children(func() { markdown.View(c, a.payload.Answer, &a.markdown) })
				})
			})
		})
	})
	return card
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
