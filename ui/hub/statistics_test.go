package hub

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

func TestStatisticsFormattingMatchesTypeless(t *testing.T) {
	for _, tt := range []struct {
		n    float64
		want string
	}{{0, "0"}, {999, "999"}, {1000, "1K"}, {12345, "12.3K"}, {100000, "100K"}, {999999, "1000K"}, {1000000, "1M"}, {12345678, "12.3M"}, {100000000, "100M"}, {1000000000, "1B"}} {
		if got := compactStatistic(tt.n); got != tt.want {
			t.Errorf("compact(%v)=%q want %q", tt.n, got, tt.want)
		}
	}
	for _, tt := range []struct {
		min  float64
		want []statisticPart
	}{{.5, []statisticPart{{"0", "分钟"}}}, {59, []statisticPart{{"59", "分钟"}}}, {60, []statisticPart{{"1", "小时"}, {"0", "分钟"}}}, {89, []statisticPart{{"1", "小时"}, {"29", "分钟"}}}, {90, []statisticPart{{"1", "小时"}}}, {60000, []statisticPart{{"1,000", "小时"}}}} {
		parts := durationStatistic(tt.min * 60000)
		if len(parts) != len(tt.want) {
			t.Fatalf("duration(%v)=%v", tt.min, parts)
		}
		for i := range parts {
			if parts[i] != tt.want[i] {
				t.Errorf("duration(%v)=%v want %v", tt.min, parts, tt.want)
			}
		}
	}
}

func TestHeatmapCalendarAndSourceVariants(t *testing.T) {
	a := history.ActivityStatistics{Today: "2026-11-05", Days: []history.ActivityDay{{Date: "2026-10-29", Count: 1}, {Date: "2026-10-30", Count: 2}, {Date: "2026-10-31", Count: 3}, {Date: "2026-11-01", Count: 6}, {Date: "2026-11-02", Count: 10}, {Date: "2026-11-05", Count: 4}}}
	cells := heatmapCells(a, 34)
	if len(cells) != 238 {
		t.Fatal("initial calendar is not 34 weeks")
	}
	first, _ := time.Parse(time.DateOnly, cells[0].key)
	last, _ := time.Parse(time.DateOnly, cells[len(cells)-1].key)
	if first.Weekday() != time.Sunday || last.Weekday() != time.Saturday || last.Format(time.DateOnly) != "2026-11-07" {
		t.Fatalf("calendar range=%v..%v", first, last)
	}
	want := map[string]heatmapCell{"2026-10-28": {variant: "noData"}, "2026-10-29": {level: 1}, "2026-10-30": {level: 1}, "2026-10-31": {level: 2}, "2026-11-01": {level: 3}, "2026-11-02": {level: 4}, "2026-11-03": {level: 0}, "2026-11-05": {variant: "blank"}, "2026-11-06": {variant: "blank"}}
	for _, cell := range cells {
		if expected, ok := want[cell.key]; ok {
			if cell.variant != expected.variant || cell.level != expected.level {
				t.Errorf("cell %s=%+v want %+v", cell.key, cell, expected)
			}
			delete(want, cell.key)
		}
	}
	if len(want) != 0 {
		t.Fatal("calendar omitted expected days")
	}
	more := heatmapCells(a, 38)
	if len(more) != len(cells)+28 || more[28].key != cells[0].key || more[len(more)-1].key != cells[len(cells)-1].key {
		t.Fatal("earlier page shifted existing dates")
	}
}

func insightsFixture() *App {
	a := NewApp()
	a.SetSettings(SettingsView{Language: "zh-CN", HistoryEnabled: true, DictationShortcut: "Fn", TranslationShortcut: "Fn+LeftShift", AskAnythingShortcut: "Fn+Space"})
	a.SetVersion("0.1.0")
	now := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	speed := 167
	stats := history.HomeStatistics{Usage: history.UsageStatistics{DictationCount: 800, Words: 12345, DurationMs: 4440000, SavedTimeMs: 7200000, WordsPerMinute: &speed}, Activity: history.ActivityStatistics{Today: now.Format(time.DateOnly), ActiveDays: 190, CurrentStreak: 4, LongestStreak: 21}}
	for day := 400; day > 0; day-- {
		if day%3 == 0 {
			continue
		}
		stats.Activity.Days = append(stats.Activity.Days, history.ActivityDay{Date: now.AddDate(0, 0, -day).Format(time.DateOnly), Count: day%12 + 1})
	}
	a.statistics.value = &stats
	a.statistics.hadActivity = true
	return a
}

func TestInsightsNavigationAndScreenshots(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		a := insightsFixture()
		tt := ui.NewTester(a.View, 1080, 750)
		tt.SetLocale("zh-CN")
		tt.SetDark(dark)
		tt.Advance(time.Second)
		for _, label := range []string{"洞察", "口述字数", "总口述时间", "节省时间", "平均口述速度", "活跃天数", "当前连续天数", "最长连续天数", "口述", "翻译", "问任何问题"} {
			if !tt.HasText(label) {
				t.Errorf("insights missing %q", label)
			}
		}
		if tt.HasText("将口述的想法转化为精致、格式良好的邮件，听起来像你。") {
			t.Fatal("returning-user layout still shows new-user grid")
		}
		mode := "light"
		if dark {
			mode = "dark"
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-"+mode, tt)
		for i := 0; i < 6; i++ {
			if err := tt.Click("更早的活动"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(350 * time.Millisecond)
		}
		if a.statistics.heatmapWeeks <= 34 || a.statistics.heatmapOffset <= 0 {
			t.Fatal("earlier navigation failed to load four-week blocks")
		}
		before := a.statistics.heatmapOffset
		if err := tt.Click("较近的活动"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		if a.statistics.heatmapOffset >= before {
			t.Fatal("later navigation did not move toward today")
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-earlier-"+mode, tt)
		tt.SetSize(750, 520)
		tt.Frame()
		tt.Advance(time.Second)
		if footer, ok := tt.Find("版本 v0.1.0"); !ok || footer.X >= sidebarWidth || footer.Y < 400 || footer.Y+footer.H > 520 {
			t.Fatalf("narrow-window footer must stay in bottom-left sidebar: %+v", footer)
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-small-"+mode, tt)
		tt.SetSize(1080, 750)
		tt.SetLocale("en")
		tt.Advance(time.Second)
		if !tt.HasText("Insights") || !tt.HasText("Active days") || !tt.HasText("words") {
			t.Fatal("English statistics not localized")
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-en-"+mode, tt)
		footer, _ := tt.Find("Version v0.1.0")
		tt.Scroll(500, 500, 0, 1000)
		tt.Advance(time.Second)
		after, _ := tt.Find("Version v0.1.0")
		if footer != after {
			t.Fatal("statistics scrolling moved fixed footer")
		}
		if err := tt.Click("View report"); err != nil {
			t.Fatal(err)
		}
		if !a.modalOpen || a.menu != MenuPersonal {
			t.Fatal("personal report does not open existing page")
		}
	}
}

type statisticsLibrary struct {
	*history.Store
	fail bool
}

func (s *statisticsLibrary) HomeStatistics(ctx context.Context) (history.HomeStatistics, error) {
	if s.fail {
		return history.HomeStatistics{}, errors.New("fixture")
	}
	return s.Store.HomeStatistics(ctx)
}
func waitStatistics(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for a.statistics.loading && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if a.statistics.loading {
		t.Fatal("statistics request timed out")
	}
	tt.Advance(time.Second)
}

func TestHomeStatisticsRefreshFailureAndEmptyTransition(t *testing.T) {
	s, err := history.Open(context.Background(), filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	lib := &statisticsLibrary{Store: s}
	a := NewApp()
	a.SetLibrary(lib)
	defer func() {
		if a.statistics.cancel != nil {
			a.statistics.cancel()
		}
	}()
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	waitStatistics(t, a, tt)
	if a.statistics.hadActivity || tt.HasText("洞察") || !tt.HasText("热力图") || a.statistics.heatmapWeeks != 34 {
		t.Fatal("empty history replaced first-use home")
	}
	duration := 1000.0
	if err := s.Upsert(context.Background(), history.UpsertInput{ID: "new", Status: history.Str(history.StatusCompleted), RefinedText: history.Str("hello world"), Duration: &duration}); err != nil {
		t.Fatal(err)
	}
	a.RefreshHistory()
	waitStatistics(t, a, tt)
	if !a.statistics.hadActivity || a.statistics.value.Usage.Words != 2 || !tt.HasText("洞察") {
		t.Fatal("new completed dictation did not update home")
	}
	lib.fail = true
	a.RefreshHistory()
	waitStatistics(t, a, tt)
	if a.statistics.value != nil || !tt.HasText("无法加载统计，请重试。") || !a.statistics.hadActivity {
		t.Fatal("failed request shows stale totals or lost insights layout")
	}
	lib.fail = false
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	waitStatistics(t, a, tt)
	if a.statistics.value == nil || a.statistics.error != "" {
		t.Fatal("retry did not recover statistics")
	}
	s.Clear(context.Background())
	a.RefreshHistory()
	waitStatistics(t, a, tt)
	if a.statistics.hadActivity || tt.HasText("洞察") || !tt.HasText("热力图") || a.statistics.heatmapWeeks != 34 {
		t.Fatal("cleared history retained fabricated activity")
	}
}

func TestStatisticsIgnoreStaleResults(t *testing.T) {
	a := NewApp()
	a.statistics.generation = 2
	a.statistics.results = make(chan statisticsResult, 2)
	a.statistics.results <- statisticsResult{generation: 1, value: history.HomeStatistics{Usage: history.UsageStatistics{Words: 999}}}
	a.statistics.results <- statisticsResult{generation: 2, value: history.HomeStatistics{Usage: history.UsageStatistics{Words: 7}}}
	a.collectStatistics()
	if a.statistics.value == nil || a.statistics.value.Usage.Words != 7 {
		t.Fatal("late request replaced newer statistics")
	}
}
