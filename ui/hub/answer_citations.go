package hub

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/yohoia/mygo-sayrel/internal/grounding"
)

type citationPiece struct {
	span ui.Span
	link string
}

// Keep normal Markdown unchanged. Only paragraphs with grounding supports
// need the inline-object adapter; mygo's text children retain wrapping,
// links, selection, tooltip and keyboard interaction in one paragraph.
func (a *AnswerView) citationParagraph(c *ui.Context, p palette, d *parser.Document, i int, theme *markdown.Theme, measuring bool) bool {
	b := d.Block(i)
	if b.Kind != parser.Paragraph || a.payload.WebMetadata == nil {
		return false
	}
	sources := a.payload.WebMetadata.SourcesForRange(grounding.UTF16Length(d.Source()[:b.Start]), grounding.UTF16Length(d.Source()[:b.End]))
	if len(sources) == 0 {
		return false
	}
	pieces, supported := citationPieces(d.Inlines(i), theme)
	if !supported {
		// Complex inline HTML/math/footnotes keep the framework renderer;
		// sources follow below rather than losing their existing semantics.
		a.citationMarkdown.Theme = theme
		markdown.View(c, d.Lines(i), &a.citationMarkdown)
		pieces = nil
	}
	a.citationText(c, p, b.Start, pieces, sources, theme, measuring)
	return true
}

func citationPieces(in []parser.Inline, theme *markdown.Theme) ([]citationPiece, bool) {
	var result []citationPiece
	supported := true
	var visit func(int, int, ui.Span, string)
	visit = func(start, end int, style ui.Span, link string) {
		for k := start; k < end; k = in[k].Next {
			n := in[k]
			switch n.Kind {
			case parser.Emphasis, parser.Strong, parser.Strikethrough, parser.Link:
				next := style
				dest := link
				if n.Kind == parser.Emphasis {
					next.Italic = true
				}
				if n.Kind == parser.Strong {
					next.Weight = 600
					next.Color = theme.Strong
				}
				if n.Kind == parser.Strikethrough {
					next.Strikethrough = true
				}
				if n.Kind == parser.Link {
					dest = n.Dest
				}
				visit(k+1, n.Next, next, dest)
			case parser.Text, parser.SoftBreak, parser.LineBreak, parser.Code:
				s := style
				s.Text = n.Text
				if n.Kind == parser.SoftBreak {
					s.Text = " "
				}
				if n.Kind == parser.LineBreak {
					s.Text = "\n"
				}
				if n.Kind == parser.Code {
					s.Font = "monospace"
					s.Background = theme.CodeBackground
					s.Color = theme.Code
					s.Radius = 3
				}
				result = append(result, citationPiece{s, link})
			default:
				supported = false
			}
		}
	}
	visit(0, len(in), ui.Span{}, "")
	return result, supported
}

type citationObject struct {
	title       string
	more, hover bool
	width       float32
}

func (a *AnswerView) citationText(c *ui.Context, p palette, key int, pieces []citationPiece, sources []grounding.Web, theme *markdown.Theme, measuring bool) {
	objects := map[int]citationObject{}
	position := 0
	text := ""
	root := ui.RichText(c).FontSize(17).FixedLineHeight(28).TextColor(theme.Text).Wrap().Selectable()
	root.Children(func() {
		for _, piece := range pieces {
			position += utf8.RuneCountInString(piece.span.Text)
			text += piece.span.Text
			if piece.link != "" && grounding.IsWebURL(piece.link) {
				ui.Link(c, "", piece.link).Children(func() { ui.RichText(c, piece.span) })
			} else {
				ui.RichText(c, piece.span)
			}
		}
		gap := func(width float32) {
			if width > 0 {
				ui.RichText(c, ui.Span{Text: "\ufffc", ObjectWidth: width, ObjectHeight: 1})
				position++
			}
		}
		last, _ := utf8.DecodeLastRuneInString(strings.TrimSpace(text))
		if text != "" && !citationCJKPunctuation(last) {
			gap(6)
		}
		visible := min(3, len(sources))
		if a.citationExpanded[key] {
			visible = len(sources)
		}
		for index, source := range sources[:visible] {
			if index > 0 {
				gap(6)
			}
			label := source.Title
			if label == "" {
				label = source.Domain
			}
			if label == "" {
				label = source.URI
			}
			link := ui.Link(c.Key(fmt.Sprintf("citation-%d-%d", key, index)), "", source.URI).Label(label).Tooltip(label)
			link.Children(func() { ui.RichText(c, ui.Span{Text: "\ufffc", ObjectWidth: 20, ObjectHeight: 16, ObjectDescent: 4}) })
			objects[position] = citationObject{title: label, hover: link.Hovered()}
			position++
		}
		if len(sources) > visible {
			gap(6)
			label := fmt.Sprintf("+%d more", len(sources)-visible)
			width, _ := c.MeasureText(0, ui.Span{Text: label, Size: 9})
			width += 10
			more := ui.Link(c.Key(fmt.Sprintf("citation-more-%d", key)), "", "").Role(ui.RoleButton).Label(label)
			more.Children(func() {
				ui.RichText(c, ui.Span{Text: "\ufffc", ObjectWidth: width, ObjectHeight: 16, ObjectDescent: 4})
			})
			objects[position] = citationObject{title: label, more: true, hover: more.Hovered(), width: width}
			position++
			if !measuring && (more.Clicked() || more.Shortcut(0, ui.KeySpace)) {
				if a.citationExpanded == nil {
					a.citationExpanded = map[int]bool{}
				}
				a.citationExpanded[key] = true
			}
		}
	})
	root.DrawObjects(func(painter *ui.Painter, at int, r ui.Rect) {
		object, ok := objects[at]
		if !ok {
			return
		}
		pill := ui.Rect{X: r.X, Y: r.Y, W: 20, H: 20}
		if object.more {
			pill.W = object.width
		}
		if object.hover {
			painter.Fill(pill, p.fillHover, 9999)
		}
		painter.Stroke(pill, p.borderThick, 9999, 1)
		if object.more {
			painter.Text(r.X+5, r.Y+3, object.title, 9, p.textSecondary)
		} else {
			painter.Fill(ui.Rect{X: r.X + 3, Y: r.Y + 3, W: 14, H: 14}, p.fillSelected, 7)
			painter.Text(r.X+6, r.Y+5, "🔗", 8, p.textSecondary)
		}
	})
}

func citationCJKPunctuation(r rune) bool {
	return r >= 0x3000 && r <= 0x303f || r >= 0xff00 && r <= 0xffef || r >= 0x2018 && r <= 0x201f || r == 0x2014 || r == 0x2026
}
