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

func TestSayrelActivityCalendarAndNavigation(t *testing.T) {
	activity := history.ActivityStatistics{Today: "2026-11-05", Days: []history.ActivityDay{{Date: "2026-10-29", Count: 1}, {Date: "2026-10-31", Count: 3}, {Date: "2026-11-01", Count: 6}, {Date: "2026-11-02", Count: 10}, {Date: "2026-11-05", Count: 4}, {Date: "2026-11-06", Count: 50}}}
	cells := sayrelActivityCells(activity)
	if len(cells) != 182 || cells[0].key != "2026-05-10" || cells[181].key != "2026-11-07" {
		t.Fatalf("wrong SayRel 26-week range: %+v..%+v", cells[0], cells[181])
	}
	want := map[string]heatmapCell{"2026-05-10": {}, "2026-10-29": {level: 1}, "2026-10-31": {level: 2}, "2026-11-01": {level: 3}, "2026-11-02": {level: 4}, "2026-11-05": {level: 2}, "2026-11-06": {variant: "future"}}
	for _, cell := range cells {
		if expected, ok := want[cell.key]; ok {
			if cell.level != expected.level || cell.variant != expected.variant {
				t.Errorf("%s=%+v want %+v", cell.key, cell, expected)
			}
			delete(want, cell.key)
		}
	}
	if len(want) > 0 {
		t.Fatalf("missing dates: %v", want)
	}
	for _, tt := range []struct {
		index int
		key   ui.Key
		want  int
	}{{179, ui.KeyRight, -1}, {179, ui.KeyLeft, 172}, {175, ui.KeyUp, -1}, {179, ui.KeyDown, -1}, {25, ui.KeyHome, 4}, {11, ui.KeyEnd, 179}, {12, ui.KeyEnd, 173}} {
		if got := sayrelFocusIndex(tt.index, tt.key, cells); got != tt.want {
			t.Errorf("focus(%d,%v)=%d want %d", tt.index, tt.key, got, tt.want)
		}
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
		if tt.HasText("更早的活动") || tt.HasText("较近的活动") {
			t.Fatal("SayRel calendar must show a fixed 26-week range")
		}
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
	if a.statistics.hadActivity || tt.HasText("洞察") || !tt.HasText("活跃天数") {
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
	if a.statistics.hadActivity || tt.HasText("洞察") || !tt.HasText("活跃天数") {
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

func TestSayrelActivityDayDetailsAndKeyboard(t *testing.T) {
	a := insightsFixture()
	activity := history.ActivityStatistics{Today: "2026-11-05", ActiveDays: 1, CurrentStreak: 1, LongestStreak: 1, Days: []history.ActivityDay{{Date: "2026-11-05", Count: 4}}}
	a.statistics.value.LocalActivity = activity
	a.statistics.hadActivity = false // Exercise the transplanted home region.
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Advance(time.Second)
	today := activityDayDescription("zh-CN", "2026-11-05", 4)
	r, ok := tt.Find(today)
	if !ok {
		t.Fatal("today's recording cell missing")
	}
	pixel := tt.Image().RGBAAt(int(r.X+r.W/2), int(r.Y+r.H/2))
	expected := sayrelActivityColorForTest(2)
	if pixel.R != expected.R || pixel.G != expected.G || pixel.B != expected.B {
		t.Fatalf("today is not colored: %v want %v", pixel, expected)
	}
	if err := tt.Click(today); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	previous := activityDayDescription("zh-CN", "2026-10-29", 0)
	if !tt.Focused(previous) || !tt.HasText(previous) {
		t.Fatal("left arrow did not select previous week and update caption")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.Focused(today) {
		t.Fatal("End did not return to latest nonfuture Thursday")
	}
	tt.Move(20, 20)
	tt.Frame()
	save(t, os.Getenv("SAYREL_SHOTS"), "home-sayrel-today", tt)
}

func sayrelActivityColorForTest(level int) ui.Color {
	return ui.RGBA(52, 107, 255, 1).Alpha([]float32{.04, .12, .30, .55, 1}[level]).Over(paletteFor(false).backgroundTopLayer)
}
