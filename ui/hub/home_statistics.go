package hub

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

var statisticAnimation = ui.Animation{Duration: 250 * time.Millisecond, Ease: func(t float32) float32 { return 1 - (1-t)*(1-t)*(1-t) }}

func (a *App) homeInsights(c *ui.Context, p palette, width float32) {
	ui.Column(c).FillWidth().MinHeight(514).Gap(16).Children(func() {
		hubText(c, "洞察").Font("Prompt").FontSize(24).FixedLineHeight(28).FontWeight(500).TextColor(p.textTertiary)
		ui.Grid(c).Columns(2).Gap(16).Children(func() {
			u := history.UsageStatistics{}
			if a.statistics.value != nil {
				u = a.statistics.value.Usage
			}
			for _, metric := range []struct {
				key, label string
				target     float64
				kind       string
			}{
				{"words", "口述字数", float64(u.Words), "number"},
				{"saved", "节省时间", u.SavedTimeMs, "duration"},
				{"speed", "平均口述速度", float64(valueOrZero(u.WordsPerMinute)), "speed"},
				{"duration", "总口述时间", u.DurationMs, "duration"},
			} {
				card := ui.Column(c.Key("statistic-" + metric.key)).MinWidth(0).Padding(16).Gap(8).Radius(20).Background(p.backgroundTopLayer)
				value := float64(card.AnimateTo("value", float32(metric.target), statisticAnimation))
				parts := []statisticPart{{compactStatistic(value), "字"}}
				if metric.kind == "duration" {
					parts = durationStatistic(value)
				} else if metric.kind == "speed" {
					parts = []statisticPart{{compactStatistic(value), "每分钟字数"}}
				}
				missing := a.statistics.value == nil || metric.kind == "speed" && u.WordsPerMinute == nil
				card.Children(func() {
					statisticParts(c, p, parts, missing, 24, 28)
					hubText(c, metric.label).FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary).MaxLines(2).Wrap()
				})
			}
		})
		a.homeActivityPanel(c, p, width)
		a.homePersonalSummary(c, p)
	})
}
func valueOrZero(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

func statisticParts(c *ui.Context, p palette, parts []statisticPart, missing bool, size, line float32) {
	ui.Row(c).Height(line).Gap(4).AlignItems(ui.End).Children(func() {
		if missing {
			hubText(c, "--").FontSize(size).FixedLineHeight(line).FontWeight(590).TextColor(p.textTertiary)
			return
		}
		for _, part := range parts {
			ui.Text(c, part.value).FontSize(size).FixedLineHeight(line).FontWeight(590).TextColor(p.textPrimary).MaxLines(1)
			if part.unit != "" {
				hubText(c, part.unit).FontSize(12).FixedLineHeight(22).FontWeight(510).TextColor(p.textPrimary).MaxLines(1)
			}
		}
	})
}

// Only the activity component follows SayRel; the surrounding home keeps
// Typeless shortcuts, usage statistics and personal summary.
func (a *App) homeHeatmapSection(c *ui.Context, p palette, width float32) {
	a.sayrelActivityPanel(c, p, width)
}
func (a *App) homeActivityPanel(c *ui.Context, p palette, width float32) {
	a.sayrelActivityPanel(c, p, width)
}

func heatmapColor(c *ui.Context, p palette, level int) ui.Color {
	if level == 0 {
		return p.fillContainerThin
	}
	if level == 4 {
		if c.Theme().Dark {
			return ui.RGBA(101, 138, 255, 1)
		}
		return ui.RGBA(52, 107, 255, 1)
	}
	opacity := []float32{0, .1, .3, .5}[level]
	if c.Theme().Dark {
		opacity += .1
	}
	return ui.RGBA(52, 107, 255, opacity)
}

func (a *App) homeInsightsSidebar(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Gap(24).Children(func() {
		ui.Column(c).FillWidth().Padding(20).Gap(16).Radius(16).Background(p.fillContainerThin).Children(func() {
			for _, item := range []struct{ label, binding string }{{"口述", a.settings.DictationShortcut}, {"翻译", a.settings.TranslationShortcut}, {"问任何问题", a.settings.AskAnythingShortcut}} {
				if item.binding == "" {
					continue
				}
				ui.Column(c).Gap(8).Children(func() {
					hubText(c, item.label).FontSize(12).FixedLineHeight(14).TextColor(p.textSecondary)
					ui.Row(c).Gap(8).Wrap().Children(func() {
						for _, key := range strings.Split(item.binding, "+") {
							ui.Box(c).Height(24).MinWidth(24).Padding(0, 6).Shrink(0).Radius(6).Border(1, ui.RGBA(119, 119, 119, .15)).Background(p.backgroundTopLayer).Center().Children(func() {
								hubText(c, homeKeyLabel(key)).FontSize(14).FixedLineHeight(22).FontWeight(600).TextColor(p.textPrimary)
							})
						}
					})
				})
			}
		})
		if pillButton(c, p, "insights-use-cases", "热门使用案例", false).Height(40).Radius(16).FillWidth().Background(p.fillContainerThin).Clicked() {
			c.OpenURL("https://typeless.com/use-cases")
		}
	})
}

func (a *App) homePersonalSummary(c *ui.Context, p palette) {
	// Lj1/HP: preserve the genuine unavailable-data state. Dictionary entries
	// are not a denominator for Typeless's cloud personalization percentage.
	ui.Row(c).Height(242).Padding(16).Gap(16).Radius(20).Background(p.backgroundTopLayer).Children(func() {
		ui.Column(c).Width(221).Shrink(0).Gap(16).Children(func() {
			ui.Row(c).Gap(8).Children(func() {
				ui.Icon(c, homeStatIcons["personal"]).Size(24, 24).TextColor(p.textTertiary)
				hubText(c, "--").FontSize(24).FixedLineHeight(28).FontWeight(590).TextColor(p.textTertiary)
			})
			hubText(c, "个性化").FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary)
			if pillButton(c, p, "home-personal-report", "查看报告", false).Height(26).Clicked() {
				a.OpenMenu(MenuPersonal)
			}
		})
		ui.Box(c).Grow(1).Height(210).Draw(func(painter *ui.Painter, r ui.Rect) { drawPersonalPlaceholder(painter, r, p) })
	})
}

func drawPersonalPlaceholder(painter *ui.Painter, r ui.Rect, p palette) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := min(r.W, r.H) / 2 / 1.05
	for i := 0; i < 14; i++ {
		start := math.Pi + float64(i)*2*math.Pi/14
		end := start + 2*math.Pi/14 - .5*math.Pi/180
		var path ui.Path
		path.MoveTo(cx, cy)
		for step := 0; step <= 20; step++ {
			angle := start + (end-start)*float64(step)/20
			path.LineTo(cx+radius*float32(math.Cos(angle)), cy+radius*float32(math.Sin(angle)))
		}
		path.Close()
		painter.FillPath(&path, p.fillContainerThin)
	}
}
