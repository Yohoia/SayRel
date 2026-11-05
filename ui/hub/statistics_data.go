package hub

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/history"
)

type statisticsSource interface {
	HomeStatistics(context.Context) (history.HomeStatistics, error)
}
type statisticsResult struct {
	generation int
	value      history.HomeStatistics
	err        error
}
type statisticsState struct {
	value       *history.HomeStatistics
	error       string
	hadActivity bool
	loading     bool
	generation  int
	cancel      context.CancelFunc
	results     chan statisticsResult
	heatmap     heatmapState
}

func (a *App) refreshStatistics() {
	source, ok := a.library.(statisticsSource)
	if !ok {
		return
	}
	if a.statistics.cancel != nil {
		a.statistics.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.statistics.cancel = cancel
	a.statistics.generation++
	a.statistics.loading = true
	a.statistics.error = ""
	if a.statistics.results == nil {
		a.statistics.results = make(chan statisticsResult, 1)
	}
	generation, results, win := a.statistics.generation, a.statistics.results, a.win
	go func() {
		value, err := source.HomeStatistics(ctx)
		if ctx.Err() != nil {
			return
		}
		select {
		case results <- statisticsResult{generation, value, err}:
		case <-ctx.Done():
			return
		}
		if win != nil {
			win.Invalidate()
		}
	}()
}

func (a *App) collectStatistics() {
	if a.statistics.results == nil {
		return
	}
	for {
		select {
		case result := <-a.statistics.results:
			if result.generation != a.statistics.generation {
				continue
			}
			a.statistics.loading = false
			if result.err != nil {
				a.statistics.error = "无法加载统计，请重试。"
				a.statistics.value = nil
				continue
			}
			a.statistics.value = &result.value
			a.statistics.error = ""
			had := a.statistics.hadActivity
			a.statistics.hadActivity = result.value.Activity.ActiveDays > 0
			// Keep the page across refreshes (Show, Dock reopen, route
			// changes); start over only when the history was cleared.
			if had && !a.statistics.hadActivity {
				a.statistics.heatmap.reset()
			}
		default:
			return
		}
	}
}

type statisticPart struct{ value, unit string }

// Typeless Dr/Oa: compact K/M/B notation, shared across interface locales.
func compactStatistic(value float64) string {
	value = math.Round(max(0, value))
	switch {
	case value < 1000:
		return strconv.FormatFloat(value, 'f', 0, 64)
	case value < 100000:
		return roundedStatistic(value/1000, 1) + "K"
	case value < 1000000:
		return roundedStatistic(value/1000, 0) + "K"
	case value < 100000000:
		return roundedStatistic(value/1000000, 1) + "M"
	case value < 1000000000:
		return roundedStatistic(value/1000000, 0) + "M"
	default:
		return roundedStatistic(value/1000000000, 1) + "B"
	}
}
func roundedStatistic(v float64, decimals int) string {
	power := math.Pow10(decimals)
	v = math.Round(v*power) / power
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// Typeless fP: whole minutes, hr + min for 60–89 minutes, then whole hours.
func durationStatistic(ms float64) []statisticPart {
	minutes := math.Floor(max(0, ms) / 60000)
	if minutes < 60 {
		return []statisticPart{{strconv.FormatFloat(minutes, 'f', 0, 64), "分钟"}}
	}
	hours := math.Floor(minutes / 60)
	if minutes < 90 {
		return []statisticPart{{strconv.FormatFloat(hours, 'f', 0, 64), "小时"}, {strconv.FormatFloat(math.Mod(minutes, 60), 'f', 0, 64), "分钟"}}
	}
	if hours >= 999999 {
		return []statisticPart{{"999,999+", "小时"}}
	}
	raw := strconv.FormatFloat(hours, 'f', 0, 64)
	for i := len(raw) - 3; i > 0; i -= 3 {
		raw = raw[:i] + "," + raw[i:]
	}
	return []statisticPart{{raw, "小时"}}
}

func statisticDayLabel(locale, key string) string {
	date, err := time.Parse(time.DateOnly, key)
	if err != nil {
		return key
	}
	if strings.HasPrefix(locale, "zh") {
		return date.Format("2006年1月2日")
	}
	return date.Format("January 2, 2006")
}
