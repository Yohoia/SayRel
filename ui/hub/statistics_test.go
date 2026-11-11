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
	start, end := heatmapWindow(a.Today)
	cells := heatmapCells(a, start, end)
	if len(cells) != 34*7 || start != "2026-03-15" || end != "2026-11-07" {
		t.Fatalf("Typeless window is 34 weeks ending Saturday: %s..%s (%d)", start, end, len(cells))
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
		t.Fatalf("calendar omitted %v", want)
	}
	earlier := heatmapEarlier(start)
	more := heatmapCells(a, earlier, end)
	if earlier != "2026-02-15" || len(more) != len(cells)+28 || more[28].key != cells[0].key {
		t.Fatalf("earlier page must prepend four weeks: %s %d", earlier, len(more))
	}
	months := heatmapMonths(cells)
	if len(months) == 0 || months[0].month != 3 || months[0].column != 2 {
		t.Fatalf("first month label = %+v, want April", months)
	}
	if heatmapHasMoreBefore(a, start) || !heatmapHasMoreBefore(a, "2026-11-01") {
		t.Fatal("has_more_before must follow history older than the loaded start")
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
		// ey1: insight tiles and activity left, compact shortcuts right.
		for _, label := range []string{"洞察", "随时随地大小说", "活跃天数", "当前连续天数", "最长连续天数", "口述", "翻译", "问任何问题", "12.3K", "1", "小时", "14", "分钟", "167", "每分钟字数"} {
			if !tt.HasText(label) {
				t.Errorf("home missing %q", label)
			}
		}
		for _, label := range []string{"Gmail", "杂乱的想法 → 清晰的文字", "个性化", "查看报告"} {
			if tt.HasText(label) {
				t.Errorf("home must not show %q", label)
			}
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
		if a.statistics.heatmap.start >= "2026-03-15" || a.statistics.heatmap.offset <= 0 {
			t.Fatalf("earlier navigation did not load four-week blocks: %+v", a.statistics.heatmap.start)
		}
		before := a.statistics.heatmap.offset
		if err := tt.Click("较近的活动"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		if a.statistics.heatmap.offset >= before {
			t.Fatal("later navigation did not move toward today")
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-earlier-"+mode, tt)
		tt.SetSize(750, 520)
		tt.Frame()
		tt.Advance(time.Second)
		if footer, ok := tt.Find("v0.1.0"); !ok || footer.X >= sidebarWidth || footer.Y < 400 || footer.Y+footer.H > 520 {
			t.Fatalf("narrow-window footer must stay in bottom-left sidebar: %+v", footer)
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-small-"+mode, tt)
		tt.SetSize(1080, 750)
		tt.SetLocale("en")
		tt.Advance(time.Second)
		if !tt.HasText("Active days") || !tt.HasText("words") || !tt.HasText("WPM") || !tt.HasText("Say Real thing everywhere") {
			t.Fatal("English statistics not localized")
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "insights-en-"+mode, tt)
		footer, _ := tt.Find("v0.1.0")
		tt.Scroll(500, 500, 0, 1000)
		tt.Advance(time.Second)
		after, _ := tt.Find("v0.1.0")
		if footer != after {
			t.Fatal("statistics scrolling moved fixed footer")
		}
		// Personalization stays available through Settings after removing its home card.
		a.SetRoute(RouteHistory)
		a.OpenMenu(MenuSettings)
		tt.Frame()
		if err := tt.Click("Personalization"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if !a.modalOpen || a.menu != MenuPersonal {
			t.Fatal("Settings must keep the personalization page")
		}
		a.closeModal()
		a.modalOpen = false
		tt.SetLocale("zh-CN")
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
	if a.statistics.hadActivity || !tt.HasText("活跃天数") || !tt.HasText("--") {
		t.Fatal("empty history must keep the heatmap and empty stats")
	}
	duration := 1000.0
	if err := s.Upsert(context.Background(), history.UpsertInput{ID: "new", Status: history.Str(history.StatusCompleted), RefinedText: history.Str("hello world"), Duration: &duration}); err != nil {
		t.Fatal(err)
	}
	a.RefreshHistory()
	waitStatistics(t, a, tt)
	if !a.statistics.hadActivity || a.statistics.value.Usage.Words != 2 || !tt.HasText("2") || !tt.HasText("洞察") {
		t.Fatal("new completed dictation did not update insights")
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
	if a.statistics.hadActivity || a.statistics.value.Usage.Words != 0 || !tt.HasText("活跃天数") {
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

func TestHeatmapWeekdaysAlignAndPagingSurvivesRefresh(t *testing.T) {
	a := NewApp()
	a.SetSettings(SettingsView{DictationShortcut: "Fn"})
	a.statistics.value = &history.HomeStatistics{Activity: history.ActivityStatistics{Today: "2026-11-05"}}
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Advance(2 * time.Second)
	sunday, ok := tt.Find(statisticDayLabel("zh-CN", "2026-11-01") + "\n暂无数据")
	monday, _ := tt.Find(statisticDayLabel("zh-CN", "2026-11-02") + "\n暂无数据")
	s, _ := tt.Find("S")
	m, _ := tt.Find("M")
	if !ok || s.Y != sunday.Y || m.Y != monday.Y {
		t.Fatalf("weekday labels must line up with their rows: S %v / Sun %v, M %v / Mon %v", s.Y, sunday.Y, m.Y, monday.Y)
	}
	if err := tt.Click("更早的活动"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.statistics.heatmap.offset != heatmapPage {
		t.Fatalf("earlier did not page: %v", a.statistics.heatmap.offset)
	}
	// A background refresh (as on Show or a Dock reopen) is in flight and
	// then returns the same empty history: the page and the arrows stay.
	a.statistics.loading = true
	tt.Frame()
	if err := tt.Click("更早的活动"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.statistics.heatmap.offset != 2*heatmapPage {
		t.Fatalf("arrows must stay usable during a refresh: %v", a.statistics.heatmap.offset)
	}
	a.statistics.results = make(chan statisticsResult, 1)
	a.statistics.results <- statisticsResult{generation: a.statistics.generation, value: history.HomeStatistics{Activity: history.ActivityStatistics{Today: "2026-11-05"}}}
	tt.Frame()
	if a.statistics.heatmap.offset != 2*heatmapPage {
		t.Fatalf("a refresh with no history reset the page: %v", a.statistics.heatmap.offset)
	}
	if err := tt.Click("较近的活动"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.statistics.heatmap.offset != heatmapPage {
		t.Fatalf("later did not page back: %v", a.statistics.heatmap.offset)
	}
}

func TestHomeNewUserUsesAccountStateInsteadOfHistory(t *testing.T) {
	a := insightsFixture()
	a.SetHomeNewUser(true)
	launched := ""
	a.SetOnLaunchHomeApp(func(name, url string) { launched = name + " " + url })
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Advance(time.Second)
	if !tt.HasText("Codex") || !tt.HasText("热门使用案例") || tt.HasText("洞察") {
		t.Fatal("new account layout does not match gy1")
	}
	if err := tt.Click("Claude"); err != nil {
		t.Fatal(err)
	}
	if launched != "Claude https://claude.ai/" {
		t.Fatalf("launch=%q", launched)
	}
	save(t, os.Getenv("SAYREL_SHOTS"), "home-new-user", tt)
	a.SetHomeNewUser(false)
	a.statistics.value = nil
	tt.Frame()
	if !tt.HasText("洞察") || tt.HasText("Gmail") {
		t.Fatal("missing statistics incorrectly reset account layout")
	}
}
