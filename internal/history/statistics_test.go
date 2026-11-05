package history

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"testing"
	"time"
)

func TestUsageUnitsMatchSourceIntlSegmentation(t *testing.T) {
	// Expected values obtained from the original Intl.Segmenter('en')
	// algorithm, including contractions, numbers, punctuation and mixed CJK.
	for _, tt := range []struct {
		text       string
		cjk, words int
	}{
		{"Hello, world!", 0, 2}, {"don't stop; 123.45", 0, 3},
		{"你好 world，今日はテスト 한글 🙂", 10, 1},
		{"l’amour café co-operate", 0, 4}, {"👩‍💻 € $ _ 42", 0, 1},
		{"hello_world test@example.com", 0, 3}, {"", 0, 0},
	} {
		cjk, words, err := usageTextUnits(tt.text)
		if err != nil || cjk != tt.cjk || words != tt.words {
			t.Errorf("units(%q)=%d,%d,%v want %d,%d", tt.text, cjk, words, err, tt.cjk, tt.words)
		}
	}
	if runtime.GOOS == "darwin" {
		_, words, err := usageTextUnits("ภาษาไทยทดสอบ")
		if err != nil || words != 3 {
			t.Fatalf("ICU dictionary word count=%d,%v want 3", words, err)
		}
	}
}

func seedStatisticsRow(t *testing.T, s *Store, id, status, mode, text, created, meta string, duration float64) {
	t.Helper()
	err := s.Upsert(context.Background(), UpsertInput{ID: id, Status: Str(status), Mode: Str(mode), RefinedText: Str(text), Duration: &duration, ModeMeta: []byte(meta)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Execute(context.Background(), `UPDATE history_v2 SET created_at=? WHERE id=?`, created, id); err != nil {
		t.Fatal(err)
	}
}

func TestHomeStatisticsFiltersModesDatesAndUntimedWords(t *testing.T) {
	s := openTestStore(t)
	now := time.Date(2026, 11, 5, 14, 0, 0, 0, time.UTC)
	const final = `{"asr":{"kind":"final"}}`
	seedStatisticsRow(t, s, "dictation", StatusCompleted, "voice_transcript", "你好 world", "2026-11-05T12:00:00Z", final, 1000)
	seedStatisticsRow(t, s, "translation", StatusCompleted, "translation", "one two three", "2026-11-05T12:01:00Z", final, 2000)
	seedStatisticsRow(t, s, "untimed", StatusCompleted, "voice_transcript", "untimed", "2026-11-04T23:59:00Z", "legacy malformed", 0)
	for _, mode := range []string{"ask_anything", "voice_command"} {
		seedStatisticsRow(t, s, mode, StatusCompleted, mode, "answer text must not inflate dictation", "2026-11-03T10:00:00Z", final, 900000)
	}
	for _, status := range []string{StatusFailed, StatusCancelled, StatusProcessing} {
		seedStatisticsRow(t, s, status, status, "voice_transcript", "ignored words", "2026-11-02T10:00:00Z", final, 5000)
	}
	seedStatisticsRow(t, s, "empty", StatusCompleted, "voice_transcript", "silence", "2026-11-01T10:00:00Z", `{"asr":{"kind":"empty"}}`, 5000)
	seedStatisticsRow(t, s, "future", StatusCompleted, "voice_transcript", "future", "2026-11-05T15:00:00Z", final, 5000)
	seedStatisticsRow(t, s, "bad-date", StatusCompleted, "voice_transcript", "invalid", "not-a-date", final, 5000)
	stats, err := s.homeStatisticsAt(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	u := stats.Usage
	if u.DictationCount != 3 || u.Words != 7 || u.DurationMs != 3000 || u.WordsPerMinute == nil || *u.WordsPerMinute != 120 || math.Abs(u.SavedTimeMs-4000) > .001 {
		t.Fatalf("usage=%+v", u)
	}
	a := stats.Activity
	if a.ActiveDays != 3 || a.CurrentStreak != 3 || a.LongestStreak != 3 || len(a.Days) != 3 || a.Days[0].Count != 2 || a.Today != "2026-11-05" {
		t.Fatalf("activity=%+v", a)
	}
}

func TestStatisticsUseAllHistoryAndTrackUpdatesAndDeletion(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now().Add(time.Second)
	for i := 0; i < 205; i++ {
		seedStatisticsRow(t, s, fmt.Sprint(i), StatusCompleted, "voice_transcript", "hello", "2026-01-01T12:00:00Z", `{"asr":{"kind":"final"}}`, 1000)
	}
	u, err := s.homeStatisticsAt(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if u.Usage.Words != 205 || u.Usage.DictationCount != 205 || u.Activity.Days[0].Count != 205 {
		t.Fatalf("pagination truncated statistics: %+v", u)
	}
	if err := s.UpdateExisting(ctx, UpsertInput{ID: "0", RefinedText: Str("two words")}); err != nil {
		t.Fatal(err)
	}
	u, _ = s.homeStatisticsAt(ctx, now)
	if u.Usage.Words != 206 || u.Usage.DictationCount != 205 {
		t.Fatal("reprocessing duplicated a recording or stale text used")
	}
	s.Delete(ctx, "0")
	u, _ = s.homeStatisticsAt(ctx, now)
	if u.Usage.Words != 204 || u.Usage.DictationCount != 204 {
		t.Fatal("deleted recording still counted")
	}
	s.Clear(ctx)
	u, _ = s.homeStatisticsAt(ctx, now)
	if u.Usage.Words != 0 || u.Activity.ActiveDays != 0 || u.Usage.WordsPerMinute != nil {
		t.Fatalf("cleared history retained statistics: %+v", u)
	}
}

func TestActivityStreakCalendarBoundaries(t *testing.T) {
	zone := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 3, 10, 1, 0, 0, 0, zone) // UTC March 9
	for _, tt := range []struct {
		name                     string
		counts                   map[string]int
		current, longest, active int
	}{
		{"today", map[string]int{"2026-03-07": 1, "2026-03-08": 1, "2026-03-09": 1}, 3, 3, 3},
		{"yesterday grace", map[string]int{"2026-03-07": 1, "2026-03-08": 2}, 2, 2, 2},
		{"gap", map[string]int{"2026-03-05": 1, "2026-03-06": 1, "2026-03-07": 1, "2026-03-09": 1}, 1, 3, 4},
		{"future ignored", map[string]int{"2026-03-10": 1}, 0, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			a := buildActivityStatistics(tt.counts, now)
			if a.Today != "2026-03-09" || a.CurrentStreak != tt.current || a.LongestStreak != tt.longest || a.ActiveDays != tt.active {
				t.Fatalf("%+v", a)
			}
		})
	}
}

func TestLocalActivityUsesSayrelLocalDate(t *testing.T) {
	s := openTestStore(t)
	zone := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 11, 6, 1, 0, 0, 0, zone)
	seedStatisticsRow(t, s, "today", StatusCompleted, "voice_transcript", "hi", "2026-11-05T16:15:00Z", `{"asr":{"kind":"final"}}`, 1000)
	stats, err := s.homeStatisticsAt(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if stats.LocalActivity.Today != "2026-11-06" || len(stats.LocalActivity.Days) != 1 || stats.LocalActivity.Days[0].Date != "2026-11-06" || stats.LocalActivity.CurrentStreak != 1 {
		t.Fatalf("local activity: %+v", stats.LocalActivity)
	}
	if stats.Activity.Today != "2026-11-05" || stats.Activity.Days[0].Date != "2026-11-05" {
		t.Fatalf("UTC compatibility aggregate changed: %+v", stats.Activity)
	}
}
