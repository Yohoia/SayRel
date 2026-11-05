package history

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"time"
	"unicode"

	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

// UsageStatistics ports SayRel shared/usage.ts. Typeless supplies these
// metrics through its cloud API; the local edition derives them from SQLite.
type UsageStatistics struct {
	DictationCount int
	DurationMs     float64
	Words          int
	WordsPerMinute *int
	SavedTimeMs    float64
}
type ActivityDay struct {
	Date  string
	Count int
}
type ActivityStatistics struct {
	Days                                     []ActivityDay
	Today                                    string
	ActiveDays, CurrentStreak, LongestStreak int
}
type HomeStatistics struct {
	Usage         UsageStatistics
	Activity      ActivityStatistics
	LocalActivity ActivityStatistics
}

func (s *Store) HomeStatistics(ctx context.Context) (HomeStatistics, error) {
	return s.homeStatisticsAt(ctx, time.Now())
}

func (s *Store) homeStatisticsAt(ctx context.Context, now time.Time) (HomeStatistics, error) {
	// This query deliberately has no history-list pagination. Only completed
	// records are read; invalid/future timestamps and explicit empty ASR are
	// excluded below, matching SayRel's history aggregation filters.
	rows, err := s.db.Query(ctx, `SELECT refined_text, duration, mode, created_at, mode_meta FROM history_v2 WHERE status = ?`, StatusCompleted)
	if err != nil {
		return HomeStatistics{}, err
	}
	out := HomeStatistics{}
	counts := map[string]int{}
	localCounts := map[string]int{}
	timedWords, typingMs := 0, 0.0
	for _, row := range rows.Values {
		if err := ctx.Err(); err != nil {
			return HomeStatistics{}, err
		}
		at, err := time.Parse(time.RFC3339Nano, cellStr(row[3]))
		if err != nil || !at.Before(now) {
			continue
		}
		var meta struct {
			Asr *struct {
				Kind string `json:"kind"`
			} `json:"asr"`
		}
		// Older records can have no metadata (or malformed legacy metadata).
		// They remain eligible, as in the source SQL's json_valid fallback.
		if json.Unmarshal([]byte(cellStr(row[4])), &meta) == nil && meta.Asr != nil && meta.Asr.Kind == "empty" {
			continue
		}
		// Typeless WP/GP renders UTC calendar dates, regardless of OS zone.
		counts[at.UTC().Format(time.DateOnly)]++
		localCounts[at.In(now.Location()).Format(time.DateOnly)]++
		mode := cellStr(row[2])
		if mode == "ask_anything" || mode == "voice_command" {
			continue
		}
		cjk, words, err := usageTextUnits(cellStr(row[0]))
		if err != nil {
			return HomeStatistics{}, err
		}
		units := cjk + words
		out.Usage.DictationCount++
		out.Usage.Words += units
		duration := cellF64(row[1])
		if duration <= 0 || math.IsNaN(duration) || math.IsInf(duration, 0) {
			continue
		}
		out.Usage.DurationMs += duration
		timedWords += units
		// Source estimate: 120 CJK characters/min, 40 other words/min.
		typingMs += (float64(cjk)/120 + float64(words)/40) * 60000
	}
	if out.Usage.DurationMs > 0 {
		speed := int(math.Round(float64(timedWords) * 60000 / out.Usage.DurationMs))
		out.Usage.WordsPerMinute = &speed
	}
	out.Usage.SavedTimeMs = max(0, typingMs-out.Usage.DurationMs)
	out.Activity = buildActivityStatistics(counts, now)
	out.LocalActivity = buildActivityStatistics(localCounts, time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC))
	return out, nil
}

// Replace each CJK script character with a space before UAX#29 word
// segmentation, as the source does before Intl.Segmenter('en').
func usageTextUnits(text string) (cjk, other int, err error) {
	runes := []rune(text)
	for i, r := range runes {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hangul, r) {
			cjk++
			runes[i] = ' '
		}
	}
	other, err = textutil.WordCount(string(runes))
	return
}

// The local streak algorithm follows SayRel shared/activity.ts. Calendar
// arithmetic uses dates, not 24-hour local durations, so DST cannot skip days.
func buildActivityStatistics(counts map[string]int, now time.Time) ActivityStatistics {
	today := now.UTC().Format(time.DateOnly)
	out := ActivityStatistics{Today: today, Days: []ActivityDay{}}
	keys := make([]string, 0, len(counts))
	for key, n := range counts {
		if n > 0 && key <= today {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	streak := 0
	var previous time.Time
	for _, key := range keys {
		date, err := time.Parse(time.DateOnly, key)
		if err != nil {
			continue
		}
		out.Days = append(out.Days, ActivityDay{Date: key, Count: counts[key]})
		if !previous.IsZero() && previous.AddDate(0, 0, 1).Equal(date) {
			streak++
		} else {
			streak = 1
		}
		out.LongestStreak = max(out.LongestStreak, streak)
		previous = date
	}
	out.ActiveDays = len(out.Days)
	cursor, _ := time.Parse(time.DateOnly, today)
	if counts[today] == 0 {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for counts[cursor.Format(time.DateOnly)] > 0 {
		out.CurrentStreak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return out
}
