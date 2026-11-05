package hub

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// SayRel shared/activity.ts: 26 weeks, Sunday first, today included.
func sayrelActivityCells(activity history.ActivityStatistics) []heatmapCell {
	today, err := time.Parse(time.DateOnly, activity.Today)
	if err != nil {
		now := time.Now()
		today = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	}
	start := today.AddDate(0, 0, -int(today.Weekday())-25*7)
	counts := map[string]int{}
	for _, day := range activity.Days {
		if day.Date <= today.Format(time.DateOnly) && day.Count > 0 {
			counts[day.Date] += day.Count
		}
	}
	cells := make([]heatmapCell, 182)
	for i := range cells {
		key := start.AddDate(0, 0, i).Format(time.DateOnly)
		n := counts[key]
		level := 0
		switch {
		case n >= 10:
			level = 4
		case n >= 6:
			level = 3
		case n >= 3:
			level = 2
		case n > 0:
			level = 1
		}
		variant := ""
		if key > today.Format(time.DateOnly) {
			variant = "future"
		}
		cells[i] = heatmapCell{key: key, level: level, variant: variant}
	}
	return cells
}

// CSS color-mix percentages from SayRel home.css; surfaces and accent use
// the surrounding Typeless theme so the transplanted component fits the app.
func sayrelActivityColor(c *ui.Context, p palette, level int) ui.Color {
	accent := heatmapColor(c, p, 4)
	return accent.Alpha([]float32{.04, .12, .30, .55, 1}[level]).Over(p.backgroundTopLayer)
}

func activityDayDescription(locale, key string, count int) string {
	date := statisticDayLabel(locale, key)
	if strings.HasPrefix(locale, "zh") {
		return fmt.Sprintf("%s，%d 次录音", date, count)
	}
	noun := "recordings"
	if count == 1 {
		noun = "recording"
	}
	return fmt.Sprintf("%d %s on %s", count, noun, date)
}

func (a *App) sayrelActivityPanel(c *ui.Context, p palette, width float32) {
	now := time.Now()
	activity := history.ActivityStatistics{Today: now.Format(time.DateOnly)}
	ready := a.statistics.value != nil
	if ready {
		activity = a.statistics.value.LocalActivity
		if activity.Today == "" {
			activity = a.statistics.value.Activity
		}
	}
	cells := sayrelActivityCells(activity)
	counts := map[string]int{}
	for _, day := range activity.Days {
		counts[day.Date] += day.Count
	}
	total := 0
	for _, cell := range cells {
		if cell.variant != "future" {
			total += counts[cell.key]
		}
	}
	// The transplanted region is below SayRel's 680px single-column breakpoint.
	// Measure this component's width rather than the whole Typeless hub window.
	narrow := width <= 680
	calendarWidth := width
	if !narrow {
		calendarWidth = (width - 30) / 2
	}
	step := (calendarWidth-28-25*4)/26 + 4
	cellSize := step - 4
	gridHeight := 7*step - 4
	selected := ""
	ui.Column(c.Key("sayrel-activity")).FillWidth().Gap(22).Label(localized(c, "录音活动")).Children(func() {
		ui.Row(c).AlignItems(ui.Stretch).Gap(30).Children(func() {
			ui.Column(c).Width(calendarWidth).Shrink(0).Children(func() {
				ui.Box(c).Height(18).Margin(0, 0, 4, 28).Children(func() {
					for i, cell := range cells {
						date, _ := time.Parse(time.DateOnly, cell.key)
						endFirst, _ := time.Parse(time.DateOnly, cells[6].key)
						if cell.variant == "future" || !(i == 0 && date.Month() == endFirst.Month() || date.Day() == 1) {
							continue
						}
						month := date.Format("Jan")
						if strings.HasPrefix(c.Locale(), "zh") {
							month = fmt.Sprintf("%d月", date.Month())
						}
						ui.Text(c, month).Absolute().Left(float32(i/7) * step).FontSize(13).FixedLineHeight(18).TextColor(p.textTertiary)
					}
				})
				grid := ui.Box(c).Height(gridHeight).FillWidth()
				if a.statistics.loading {
					grid.Opacity(.6)
				}
				grid.Children(func() {
					for weekday := 0; weekday < 7; weekday++ {
						name := []string{"S", "M", "T", "W", "T", "F", "S"}[weekday]
						if strings.HasPrefix(c.Locale(), "zh") {
							name = []string{"日", "一", "二", "三", "四", "五", "六"}[weekday]
						}
						ui.Text(c, name).Absolute().Left(0).Top(float32(weekday) * step).Width(16).Height(cellSize).FontSize(13).FixedLineHeight(cellSize).TextAlign(ui.Center).TextColor(p.textTertiary)
					}
					for i, cell := range cells {
						enabled := ready && cell.variant != "future" && !a.statistics.loading
						label := activityDayDescription(c.Locale(), cell.key, counts[cell.key])
						box := ui.ButtonBase(c.Key("sayrel-day-"+cell.key)).Absolute().Left(28+float32(i/7)*step).Top(float32(i%7)*step).Size(cellSize, cellSize).Padding(0).Radius(3).Label(label).Disabled(!enabled)
						box.Ref(&a.statistics.sayrelDays[i])
						if cell.variant == "future" {
							box.Background(ui.Transparent).Border(1, p.borderThin)
						} else {
							level := cell.level
							if !ready {
								level = 0
							}
							box.Background(sayrelActivityColor(c, p, level))
						}
						focused := a.statistics.sayrelDays[i].Focused(c)
						if enabled && (box.Hovered() || focused) {
							box.Border(1, heatmapColor(c, p, 4)).Scale(1.12, 1.12)
							selected = label
						}
						if enabled {
							box.Tooltip(label)
						}
						for _, key := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd} {
							next := sayrelFocusIndex(i, key, cells)
							box.OnShortcut(0, key, func() {
								if next >= 0 {
									a.statistics.sayrelDays[next].Focus(c)
								}
							})
						}
					}
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Padding(8, 0, 0, 28).Children(func() {
					detail := localized(c, "首次录音将开启你的使用记录。")
					switch {
					case a.statistics.loading:
						detail = localized(c, "加载中…")
					case a.statistics.error != "":
						detail = localized(c, "无法加载活动。")
					case selected != "":
						detail = selected
					case activity.ActiveDays > 0:
						if strings.HasPrefix(c.Locale(), "zh") {
							detail = fmt.Sprintf("26 周内共 %d 次录音", total)
						} else {
							noun := "recordings"
							if total == 1 {
								noun = "recording"
							}
							detail = fmt.Sprintf("%d %s in 26 weeks", total, noun)
						}
					}
					hubText(c, detail).Grow(1).MinWidth(0).FontSize(13).FixedLineHeight(20.8).TextColor(p.textTertiary).Wrap()
					if a.statistics.error != "" {
						if pillButton(c, p, "sayrel-activity-retry", "重试", false).Clicked() {
							a.refreshStatistics()
						}
					} else {
						ui.Row(c).Gap(3).AlignItems(ui.Center).Children(func() {
							hubText(c, "更少").FontSize(13).TextColor(p.textTertiary).Margin(0, 3, 0, 0)
							for level := 0; level <= 4; level++ {
								ui.Box(c).Size(8, 8).Radius(1).Background(sayrelActivityColor(c, p, level))
							}
							hubText(c, "更多").FontSize(13).TextColor(p.textTertiary).Margin(0, 0, 0, 3)
						})
					}
				})
			})
			if !narrow {
				a.sayrelActivityMetrics(c, p, activity, ready, false)
			}
		})
		if narrow {
			a.sayrelActivityMetrics(c, p, activity, ready, true)
		}
	})
}

func sayrelFocusIndex(index int, key ui.Key, cells []heatmapCell) int {
	next := -1
	switch key {
	case ui.KeyLeft:
		next = index - 7
	case ui.KeyRight:
		next = index + 7
	case ui.KeyUp:
		if index%7 > 0 {
			next = index - 1
		}
	case ui.KeyDown:
		if index%7 < 6 {
			next = index + 1
		}
	case ui.KeyHome:
		next = index % 7
	case ui.KeyEnd:
		next = 25*7 + index%7
		if cells[next].variant == "future" {
			next -= 7
		}
	}
	if next < 0 || next >= len(cells) || cells[next].variant == "future" {
		return -1
	}
	return next
}
func (a *App) sayrelActivityMetrics(c *ui.Context, p palette, activity history.ActivityStatistics, ready, narrow bool) {
	row := ui.Row(c).FillWidth().Gap(12)
	if narrow {
		row.Padding(20, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(p.borderThin)
	} else {
		row.Grow(1).Padding(18, 0, 18, 24).Margin(28, 0).BorderWidth(0, 0, 0, 1).BorderColor(p.borderThin).AlignItems(ui.Center)
	}
	row.Children(func() {
		for _, metric := range []struct {
			label string
			value int
		}{{"活跃天数", activity.ActiveDays}, {"当前连续天数", activity.CurrentStreak}, {"最长连续天数", activity.LongestStreak}} {
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).AlignItems(ui.Center).Gap(13).Children(func() {
				ui.Row(c).AlignItems(ui.End).Gap(6).Children(func() {
					value := "—"
					if ready {
						value = fmt.Sprint(metric.value)
					}
					ui.Text(c, value).Font("Prompt").FontSize(48).FixedLineHeight(48).FontWeight(500).TextColor(heatmapColor(c, p, 4))
					unit := "天"
					if strings.HasPrefix(c.Locale(), "en") {
						unit = "days"
						if metric.value == 1 {
							unit = "day"
						}
					}
					ui.Text(c, unit).FontSize(13).FixedLineHeight(18).TextColor(p.textSecondary)
				})
				hubText(c, metric.label).FontSize(13).FixedLineHeight(18).TextColor(p.textTertiary).Wrap()
			})
		}
	})
}
