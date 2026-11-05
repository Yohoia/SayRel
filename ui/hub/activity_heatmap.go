package hub

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// The Typeless insights heatmap (DgIickWL.mjs:169362-169460, 172189-172700):
// 14px cells 8 apart, seven rows Sunday first, 34 columns in view, and four
// more weeks for each step back.
const (
	heatmapRows       = 7  // G5
	heatmapPageWeeks  = 4  // BP
	heatmapCellSize   = 14 // Z4
	heatmapGap        = 8  // kr
	heatmapStep       = heatmapCellSize + heatmapGap
	heatmapPage       = heatmapPageWeeks * heatmapStep // so
	heatmapInitWeeks  = 34
	heatmapRevealStep = 20 * time.Millisecond // lj1
)

// heatmapTrackWidth is FP: n columns of 14 with 8 between them.
func heatmapTrackWidth(columns int) float32 {
	if columns <= 0 {
		return 0
	}
	return float32(columns*heatmapCellSize + (columns-1)*heatmapGap)
}

// heatmapViewportMax is Qp = FP(34).
var heatmapViewportMax = heatmapTrackWidth(heatmapInitWeeks)

type heatmapCell struct {
	key     string
	level   int
	variant string // "blank" (today and later), "noData" (before history), "" (a level)
}

// heatmapWindow is WP's renderWindow: the week holding today ends on its
// Saturday, and 34 weeks run back from there (24 latest + 10 history).
func heatmapWindow(today string) (start, end string) {
	t, err := time.Parse(time.DateOnly, today)
	if err != nil {
		now := time.Now().UTC()
		t = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
	last := t.AddDate(0, 0, 6-int(t.Weekday()))
	first := last.AddDate(0, 0, -heatmapInitWeeks*heatmapRows+1)
	return first.Format(time.DateOnly), last.Format(time.DateOnly)
}

// heatmapEarlier is WH1: the four weeks before start.
func heatmapEarlier(start string) string {
	t, _ := time.Parse(time.DateOnly, start)
	return t.AddDate(0, 0, -heatmapPageWeeks*heatmapRows).Format(time.DateOnly)
}

// heatmapLevel maps a day to the five Typeless levels. Typeless's server
// sends a 0–100 level graded by GH1 (≤25, ≤50, ≤75, above); with no
// server, SayRel's local recording-count bands stand in for it.
func heatmapLevel(count int) int {
	switch {
	case count <= 0:
		return 0
	case count < 3:
		return 1
	case count < 6:
		return 2
	case count < 10:
		return 3
	}
	return 4
}

// heatmapCells is GP: one cell a day from start to end, blank from today
// on, hatched before the first day with history, otherwise its level.
func heatmapCells(activity history.ActivityStatistics, start, end string) []heatmapCell {
	counts := map[string]int{}
	first := ""
	for _, day := range activity.Days {
		if day.Date < start || day.Date > end || day.Count <= 0 {
			continue
		}
		counts[day.Date] += day.Count
		if first == "" || day.Date < first {
			first = day.Date
		}
	}
	from, _ := time.Parse(time.DateOnly, start)
	to, _ := time.Parse(time.DateOnly, end)
	days := int(to.Sub(from).Hours()/24) + 1
	cells := make([]heatmapCell, 0, days)
	for i := 0; i < days; i++ {
		key := from.AddDate(0, 0, i).Format(time.DateOnly)
		switch {
		case key >= activity.Today:
			cells = append(cells, heatmapCell{key: key, variant: "blank"})
		case first == "" || key < first:
			cells = append(cells, heatmapCell{key: key, variant: "noData"})
		default:
			cells = append(cells, heatmapCell{key: key, level: heatmapLevel(counts[key])})
		}
	}
	return cells
}

// heatmapMonths is $P: the first column holding the 1st of each month.
func heatmapMonths(cells []heatmapCell) []struct{ column, month int } {
	var out []struct{ column, month int }
	for column := 0; column*heatmapRows < len(cells); column++ {
		for row := 0; row < heatmapRows; row++ {
			i := column*heatmapRows + row
			if i >= len(cells) {
				break
			}
			if t, err := time.Parse(time.DateOnly, cells[i].key); err == nil && t.Day() == 1 {
				out = append(out, struct{ column, month int }{column, int(t.Month()) - 1})
				break
			}
		}
	}
	return out
}

var heatmapMonthNames = []string{"一月", "二月", "三月", "四月", "五月", "六月", "七月", "八月", "九月", "十月", "十一月", "十二月"}

// heatmapLevelLabels is JH1.
var heatmapLevelLabels = []string{"没有活动", "轻度使用", "中度使用", "高使用频率", "强力使用"}

// heatmapColor is cf: fill.container.thin, accent.decorate1/2/3.tr and
// accent.hover.
func heatmapColor(c *ui.Context, p palette, level int) ui.Color {
	if level <= 0 {
		return p.fillContainerThin
	}
	if level >= 4 {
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

// heatmapState is the insights atom with mj1's offset: the oldest loaded
// day, how far the track is moved right, whether earlier weeks may hold
// history, and the reveal delays fixed at the first render (vj1).
type heatmapState struct {
	start    string
	offset   float32
	viewport float32
	reveal   map[string]time.Duration
	revealed bool
}

func (s *heatmapState) reset() { *s = heatmapState{} }

// heatmapActivity is the source of jj1's cells and summary.
func (a *App) heatmapActivity() (history.ActivityStatistics, bool) {
	if a.statistics.value == nil {
		return history.ActivityStatistics{Today: time.Now().UTC().Format(time.DateOnly)}, false
	}
	return a.statistics.value.Activity, true
}

// heatmapHasMoreBefore is has_more_before: some recorded day is older
// than the oldest one loaded.
func heatmapHasMoreBefore(activity history.ActivityStatistics, start string) bool {
	for _, day := range activity.Days {
		if day.Count > 0 && day.Date < start {
			return true
		}
	}
	return false
}

// homeActivityPanel is jj1: the three day counts over Mj1 and the legend,
// on background.topLayer, radius 16, padding 16, 24 apart.
func (a *App) homeActivityPanel(c *ui.Context, p palette, width float32) {
	activity, ready := a.heatmapActivity()
	ui.Column(c.Key("home-activity")).FillWidth().MinWidth(0).Padding(16).Radius(16).Gap(24).Background(p.backgroundTopLayer).Children(func() {
		a.heatmapSummary(c, p, activity, !ready)
		ui.Column(c).FillWidth().MinWidth(0).Gap(16).Children(func() {
			a.homeHeatmap(c, p, activity, width-32, !ready)
			heatmapLegend(c, p)
		})
	})
}

// heatmapSummary is gj1: active days, current and longest streak, 24/28
// weight 590 with a 12/22 weight 510 unit, "--" until loaded.
func (a *App) heatmapSummary(c *ui.Context, p palette, activity history.ActivityStatistics, missing bool) {
	ui.Row(c).FillWidth().Gap(16).Children(func() {
		for _, metric := range []struct {
			key, label string
			value      int
		}{{"active", "活跃天数", activity.ActiveDays}, {"current", "当前连续天数", activity.CurrentStreak}, {"longest", "最长连续天数", activity.LongestStreak}} {
			column := ui.Column(c.Key("activity-" + metric.key)).Grow(1).Basis(0).MinWidth(0).Gap(8)
			value := float64(column.AnimateTo("number", float32(metric.value), statisticAnimation))
			column.Children(func() {
				// unit__day / unit__days ("天" in Chinese).
				unit := "天"
				if strings.HasPrefix(c.Locale(), "en") && metric.value == 1 {
					unit = "day"
				}
				statisticParts(c, p, []statisticPart{{compactStatistic(value), unit}}, missing, 24, 28)
				hubText(c, metric.label).FontSize(12).FixedLineHeight(14).TextColor(p.textTertiary).Wrap()
			})
		}
	})
}

// heatmapLegend is Vj1: "Less", the four colored levels 12px radius 2, "More".
func heatmapLegend(c *ui.Context, p palette) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		hubText(c, "更少").FontSize(12).FixedLineHeight(12).TextColor(p.textTertiary)
		ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
			for level := 1; level <= 4; level++ {
				ui.Box(c).Size(12, 12).Shrink(0).Radius(2).Background(heatmapColor(c, p, level))
			}
		})
		hubText(c, "更多").FontSize(12).FixedLineHeight(12).TextColor(p.textTertiary)
	})
}

// homeHeatmap is Mj1 with mj1's paging: weekday letters, a right-aligned
// viewport over the track, month labels below, and the earlier/later
// chevrons at the bottom corners.
func (a *App) homeHeatmap(c *ui.Context, p palette, activity history.ActivityStatistics, width float32, missing bool) {
	s := &a.statistics.heatmap
	start, end := heatmapWindow(activity.Today)
	if s.start == "" || s.start > start {
		s.start = start
	}
	cells := heatmapCells(activity, s.start, end)
	if missing {
		// showDefaultValue: every cell blank while the data loads.
		for i := range cells {
			cells[i].variant = "blank"
		}
	}
	if !missing && !s.revealed {
		// vj1: each column of the first data render reveals 20ms after
		// the one before; later earlier-loads append without replaying it.
		s.reveal = map[string]time.Duration{}
		for i, cell := range cells {
			s.reveal[cell.key] = time.Duration(i/heatmapRows) * heatmapRevealStep
		}
		s.revealed = true
	}
	columns := len(cells) / heatmapRows
	track := heatmapTrackWidth(columns)
	// The weekday column (8) and its 8 gap sit left of the viewport.
	viewport := max(heatmapCellSize, min(heatmapViewportMax, width-16))
	s.viewport = viewport
	extent := max(0, track-viewport)
	s.offset = min(s.offset, extent)
	hasMore := !missing && heatmapHasMoreBefore(activity, s.start)
	loading := a.statistics.loading && missing
	earlierDisabled := s.offset >= extent && !hasMore
	laterDisabled := s.offset <= 0
	root := ui.Box(c.Key("home-heatmap")).FillWidth()
	offset := root.AnimateTo("offset", s.offset, ui.Animation{Duration: 320 * time.Millisecond, Ease: ui.CubicBezier(.22, .61, .36, 1)})
	root.Children(func() {
		// The weekday column is as tall as the cells (146), so it lines up
		// with them at the top, not centred against the month labels.
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Width(8).Height(146).Shrink(0).Justify(ui.SpaceBetween).Children(func() {
				for i, day := range []string{"S", "M", "T", "W", "T", "F", "S"} {
					ui.Text(c.Key("weekday-"+itoa(i)), day).Width(8).Height(heatmapCellSize).FontSize(8).FixedLineHeight(heatmapCellSize).
						TextAlign(ui.Center).TextColor(p.textTertiary)
				}
			})
			ui.Column(c).Width(viewport).Shrink(0).Gap(heatmapGap).Children(func() {
				ui.Box(c.Key("heatmap-viewport")).Width(viewport).Height(146).Clip().Children(func() {
					left := viewport - track + offset
					for i, cell := range cells {
						x := left + float32(i/heatmapRows*heatmapStep)
						if x < -heatmapCellSize || x > viewport {
							continue
						}
						a.heatmapDay(c, p, cell, x, float32(i%heatmapRows*heatmapStep), !missing)
					}
				})
				// Month labels clip 22px short of the right edge, as
				// clip-path inset(0 22px 0 0).
				ui.Box(c.Key("heatmap-months")).Width(viewport - heatmapStep).Height(10).Clip().Children(func() {
					left := viewport - track + offset
					for _, m := range heatmapMonths(cells) {
						x := left + float32(m.column*heatmapStep)
						if x < -60 || x > viewport {
							continue
						}
						hubText(c, heatmapMonthNames[m.month]).Absolute().Left(x).Top(0).FontSize(8).FixedLineHeight(10).
							TextColor(p.textTertiary).SingleLine().PassThrough()
					}
				})
			})
		})
		earlier := heatmapArrow(c, p, "heatmap-earlier", "更早的活动", "heatmap-left", earlierDisabled || loading).Absolute().Left(-1).Bottom(0)
		if earlier.Clicked() {
			// handleEarlier: scroll within loaded weeks, else load four more.
			if extent-s.offset > 0 {
				s.offset = min(extent, s.offset+heatmapPage)
			} else if hasMore {
				s.start = heatmapEarlier(s.start)
				s.offset += heatmapPage
			}
		}
		later := heatmapArrow(c, p, "heatmap-later", "较近的活动", "heatmap-right", laterDisabled || loading).Absolute().Right(0).Bottom(0)
		if later.Clicked() {
			s.offset = max(0, s.offset-heatmapPage)
		}
	})
}

// heatmapArrow is the 10×10 text.tertiary IconButton with a 16px chevron.
func heatmapArrow(c *ui.Context, p palette, key, label, icon string, disabled bool) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(10, 10).Center().Label(localized(c, label)).Disabled(disabled).FocusRing(false)
	// MUI IconButton: action.disabled while disabled.
	color := p.textTertiary
	if disabled {
		color = ui.RGBA(0, 0, 0, .26)
		if c.Theme().Dark {
			color = ui.RGBA(255, 255, 255, .3)
		}
	}
	b.Children(func() { ui.Icon(c, referenceIcons[icon]).Size(16, 16).Shrink(0).TextColor(color).PassThrough() })
	return b
}

// heatmapDay is tV1 inside uj1: the cell, its date and level tooltip, and
// the reveal (scale 1→1.2→1 under a blank cell fading out).
func (a *App) heatmapDay(c *ui.Context, p palette, cell heatmapCell, x, y float32, animate bool) {
	box := ui.Box(c.Key("day-"+cell.key)).Absolute().Left(x).Top(y).Size(heatmapCellSize, heatmapCellSize).Radius(4)
	switch cell.variant {
	case "blank":
		box.Background(p.backgroundTopLayer).Border(1, p.borderThin)
		return
	case "noData":
		box.Background(p.backgroundTopLayer).Clip()
		stripe := p.borderThick
		box.Draw(func(painter *ui.Painter, r ui.Rect) {
			// ZP: 3px border.thick lines at 45°, 5.25 apart.
			painter.Clip(r, 4, func() {
				// The pattern's 3-unit stroke scales by 5.25/15 to 1.05px.
				for d := float32(-14); d < 28; d += 5.25 {
					painter.StrokePolyline([][2]float32{{r.X + d, r.Y + r.H}, {r.X + d + r.W, r.Y}}, 1.05, stripe)
				}
			})
		})
	default:
		box.Background(heatmapColor(c, p, cell.level))
	}
	label := heatmapLevelLabels[cell.level]
	if cell.variant == "noData" {
		label = "暂无数据"
	}
	description := statisticDayLabel(c.Locale(), cell.key) + "\n" + localized(c, label)
	box.Tooltip(description).Label(description)
	delay, ok := a.statistics.heatmap.reveal[cell.key]
	if !animate || !ok {
		return
	}
	ease := ui.CubicBezier(.22, .61, .36, 1)
	options := ui.KeyframeOptions{Delay: delay}
	scale := box.Keyframes("reveal-scale", []ui.Keyframe{{Value: 1}, {At: 150 * time.Millisecond, Value: 1.2, Ease: ease}, {At: 300 * time.Millisecond, Value: 1, Ease: ease}}, options)
	mask := box.Keyframes("reveal-mask", []ui.Keyframe{{Value: 1}, {At: 150 * time.Millisecond, Value: 0, Ease: ease}, {At: 300 * time.Millisecond, Value: 0}}, options)
	box.Scale(scale, scale)
	if mask > 0 {
		box.Children(func() {
			ui.Box(c).Absolute().Left(0).Top(0).Size(heatmapCellSize, heatmapCellSize).Radius(4).Background(p.backgroundTopLayer).
				Border(1, p.borderThin).Opacity(mask).PassThrough()
		})
	}
}
