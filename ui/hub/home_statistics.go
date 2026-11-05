package hub

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

var statisticAnimation = ui.Animation{Duration: 250 * time.Millisecond, Ease: func(t float32) float32 { return 1 - (1-t)*(1-t)*(1-t) }}
var heatmapSlide = ui.Animation{Duration: 320 * time.Millisecond, Ease: ui.CubicBezier(.22, .61, .36, 1)}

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

// homeHeatmapSection replaces only the new-user use-case grid. Keep the
// calendar visible before any activity, using Typeless's no-data cells.
func (a *App) homeHeatmapSection(c *ui.Context, p palette, width float32) {
	activity := history.ActivityStatistics{Today: time.Now().UTC().Format(time.DateOnly)}
	missing := a.statistics.value == nil
	if !missing {
		activity = a.statistics.value.Activity
	}
	ui.Column(c).FillWidth().Gap(16).Children(func() {
		hubText(c, "热力图").Font("Prompt").FontSize(24).FixedLineHeight(28).FontWeight(500).TextColor(p.textTertiary)
		ui.Column(c).FillWidth().Padding(16).Radius(16).Gap(16).Background(p.backgroundTopLayer).Children(func() {
			a.homeHeatmap(c, p, activity, width-32, missing)
			heatmapLegend(c, p)
		})
	})
}

func heatmapLegend(c *ui.Context, p palette) {
	ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
		hubText(c, "更少").FontSize(12).FixedLineHeight(12).TextColor(p.textTertiary)
		for level := 1; level <= 4; level++ {
			ui.Box(c).Size(12, 12).Radius(2).Background(heatmapColor(c, p, level))
		}
		hubText(c, "更多").FontSize(12).FixedLineHeight(12).TextColor(p.textTertiary)
	})
}

func (a *App) homeActivityPanel(c *ui.Context, p palette, width float32) {
	activity := history.ActivityStatistics{Today: time.Now().UTC().Format(time.DateOnly)}
	missing := a.statistics.value == nil
	if !missing {
		activity = a.statistics.value.Activity
	}
	ui.Column(c).FillWidth().Padding(16).Radius(16).Gap(24).Background(p.backgroundTopLayer).Children(func() {
		ui.Row(c).Gap(16).Children(func() {
			for _, metric := range []struct {
				key, label string
				value      int
			}{{"active", "活跃天数", activity.ActiveDays}, {"current", "当前连续天数", activity.CurrentStreak}, {"longest", "最长连续天数", activity.LongestStreak}} {
				column := ui.Column(c.Key("activity-" + metric.key)).Grow(1).Basis(0).MinWidth(0).Gap(8)
				value := float64(column.AnimateTo("number", float32(metric.value), statisticAnimation))
				column.Children(func() {
					unit := "天"
					if metric.value == 1 && strings.HasPrefix(c.Locale(), "en") {
						unit = "day"
					}
					statisticParts(c, p, []statisticPart{{compactStatistic(value), unit}}, missing, 24, 28)
					hubText(c, metric.label).FontSize(12).FixedLineHeight(14).TextColor(p.textTertiary).Wrap()
				})
			}
		})
		ui.Column(c).Gap(16).Children(func() {
			a.homeHeatmap(c, p, activity, width-32, missing)
			heatmapLegend(c, p)
		})
	})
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

func (a *App) homeHeatmap(c *ui.Context, p palette, activity history.ActivityStatistics, width float32, missing bool) {
	if a.statistics.heatmapWeeks == 0 {
		a.statistics.heatmapWeeks = 34
	}
	cells := heatmapCells(activity, a.statistics.heatmapWeeks)
	viewport := max(14, min(740, width-16))
	track := float32(a.statistics.heatmapWeeks*22 - 8)
	extent := max(0, track-viewport)
	a.statistics.heatmapOffset = min(a.statistics.heatmapOffset, extent)
	root := ui.Column(c.Key("home-heatmap")).Gap(8).FillWidth()
	offset := root.AnimateTo("offset", a.statistics.heatmapOffset, heatmapSlide)
	hasEarlier := len(activity.Days) > 0 && activity.Days[0].Date < cells[0].key
	root.Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Column(c).Width(8).Shrink(0).Gap(8).Children(func() {
				for _, day := range []string{"S", "M", "T", "W", "T", "F", "S"} {
					ui.Text(c, day).Width(8).Height(14).FontSize(8).FixedLineHeight(14).TextAlign(ui.Center).TextColor(p.textTertiary)
				}
			})
			ui.Box(c).Width(viewport).Height(146).Clip().Children(func() {
				for i, cell := range cells {
					x := float32(i/7*22) + viewport - track + offset
					y := float32(i % 7 * 22)
					variant := cell.variant
					if missing {
						variant = "blank"
					}
					box := ui.Box(c.Key("day-"+cell.key)).Absolute().Left(x).Top(y).Size(14, 14).Radius(4)
					label := []string{"没有活动", "轻度使用", "中度使用", "高使用频率", "强力使用"}[cell.level]
					if variant == "noData" {
						label = "暂无数据"
					}
					if variant != "blank" {
						description := statisticDayLabel(c.Locale(), cell.key) + "\n" + localized(c, label)
						box.Tooltip(description).Label(description)
					}
					switch variant {
					case "blank":
						box.Background(p.backgroundTopLayer).Border(1, p.borderThin)
					case "noData":
						stripe := ui.RGBA(119, 119, 119, .15)
						if c.Theme().Dark {
							stripe = ui.RGBA(242, 241, 240, .1)
						}
						box.Background(p.backgroundTopLayer).Draw(func(painter *ui.Painter, r ui.Rect) {
							painter.Clip(r, 4, func() {
								for x := float32(-14); x < 28; x += 5.25 {
									painter.Line(r.X+x, r.Y+14, r.X+x+14, r.Y, 1.05, stripe)
								}
							})
						})
					default:
						box.Background(heatmapColor(c, p, cell.level))
					}
					// Typeless uj1: a 300ms reveal with a 20ms stagger per
					// initial column. Earlier appended columns do not replay it.
					initialColumn := i/7 - (a.statistics.heatmapWeeks - 34)
					if !missing && initialColumn >= 0 {
						options := ui.KeyframeOptions{Delay: time.Duration(initialColumn) * 20 * time.Millisecond}
						ease := ui.CubicBezier(.22, .61, .36, 1)
						scale := box.Keyframes("reveal-scale", []ui.Keyframe{{Value: 1}, {At: 150 * time.Millisecond, Value: 1.2, Ease: ease}, {At: 300 * time.Millisecond, Value: 1, Ease: ease}}, options)
						opacity := box.Keyframes("reveal-mask", []ui.Keyframe{{Value: 1}, {At: 150 * time.Millisecond, Value: 0, Ease: ease}, {At: 300 * time.Millisecond, Value: 0}}, options)
						box.Scale(scale, scale).Children(func() {
							ui.Box(c).Absolute().Left(0).Top(0).Size(14, 14).Radius(4).Background(p.backgroundTopLayer).Border(1, p.borderThin).Opacity(opacity).PassThrough()
						})
					}
				}
			})
		})
		ui.Row(c).Height(10).Gap(6).AlignItems(ui.Center).Children(func() {
			if ui.ButtonBase(c.Key("heatmap-earlier")).Size(10, 10).Label(localized(c, "更早的活动")).Disabled(missing || a.statistics.loading || a.statistics.heatmapOffset >= extent && !hasEarlier).Children(func() { ui.Text(c, "‹").FontSize(12).TextColor(p.textTertiary) }).Clicked() {
				if a.statistics.heatmapOffset >= extent && hasEarlier {
					a.statistics.heatmapWeeks += 4
				}
				newExtent := max(0, float32(a.statistics.heatmapWeeks*22-8)-viewport)
				a.statistics.heatmapOffset = min(newExtent, a.statistics.heatmapOffset+88)
			}
			ui.Box(c).Grow(1).Height(10).Clip().Children(func() {
				for i, cell := range cells {
					date, _ := time.Parse(time.DateOnly, cell.key)
					if date.Day() != 1 {
						continue
					}
					x := float32(i/7*22) + viewport - track + offset
					if x < 0 || x > viewport-22 {
						continue
					}
					month := date.Format("Jan")
					if strings.HasPrefix(c.Locale(), "zh") {
						month = []string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}[date.Month()-1]
					}
					ui.Text(c, month).Absolute().Left(x).Top(0).FontSize(8).FixedLineHeight(10).TextColor(p.textTertiary)
				}
			})
			if ui.ButtonBase(c.Key("heatmap-later")).Size(10, 10).Label(localized(c, "较近的活动")).Disabled(missing || a.statistics.heatmapOffset <= 0).Children(func() { ui.Text(c, "›").FontSize(12).TextColor(p.textTertiary) }).Clicked() {
				a.statistics.heatmapOffset = max(0, a.statistics.heatmapOffset-88)
			}
		})
	})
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
