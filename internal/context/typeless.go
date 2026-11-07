package context

import (
	"net/url"
	"regexp"
	"strings"
	"unicode/utf16"
)

// Ports from Typeless 2.10.0 main.index.deobf.js / BHIm7wKJ.mjs. JavaScript
// strings index UTF-16 code units, so every length and slice below works on
// UTF-16 units to keep the original's cut points.

// SelectedTextMaxTokens is Vo's default limit (0x1388), used by
// getSelectedText and collectFocusedInputInfo.
const SelectedTextMaxTokens = 5000

// selectedTextMaxUnits is Vo's first slice(0, 0x7530).
const selectedTextMaxUnits = 30000

// VisibleTextMaxUnits and visibleTextTimeoutMs are the visibleTextParams the
// renderer passes when it refreshes the audio context: [0x2710, {timeout:
// 0x1f4}]. The native call appends "..." when the text reaches the limit.
const (
	VisibleTextMaxUnits  = 10000
	visibleTextTimeoutMs = 500
)

var (
	whitespaceRun = regexp.MustCompile(`\s+`)
	cjkIdeograph  = regexp.MustCompile(`[\x{4e00}-\x{9fff}]`)
)

// EstimateTokens ports Ts: when CJK ideographs exceed 30% of the length the
// estimate is ceil(len/1.3), otherwise ceil(max(words*1.3, len/4)).
func EstimateTokens(s string) int {
	n := utf16Len(s)
	if n == 0 {
		return 0
	}
	words := 0
	for _, w := range whitespaceRun.Split(s, -1) {
		if w != "" {
			words++
		}
	}
	cjk := len(cjkIdeograph.FindAllStringIndex(s, -1))
	if float64(cjk)/float64(n) > 0.3 {
		return ceil(float64(n) / 1.3)
	}
	return ceil(max(float64(words)*1.3, float64(n)/4))
}

// TruncateMiddle ports Vo(text, maxTokens, "..."): cap at 30000 units, then
// keep the head and tail within the token budget around "...".
func TruncateMiddle(s string, maxTokens int) string {
	if s == "" {
		return s
	}
	text := utf16Slice(s, 0, selectedTextMaxUnits)
	if EstimateTokens(text) <= maxTokens {
		return text
	}
	const ellipsis = "..."
	ellipsisTokens := EstimateTokens(ellipsis)
	if maxTokens <= ellipsisTokens {
		return truncateStart(text, max(0, maxTokens-ellipsisTokens)) + "..."
	}
	budget := maxTokens - ellipsisTokens
	head := truncateStart(text, ceil(float64(budget)/2))
	tail := truncateEnd(text, budget/2)
	return head + ellipsis + tail
}

// truncateStart ports zo: binary-search the longest prefix within tokens,
// over [0.8, 1.2] of the proportional estimate, at most 10 iterations.
func truncateStart(s string, tokens int) string {
	if tokens <= 0 {
		return ""
	}
	n := utf16Len(s)
	total := EstimateTokens(s)
	if total <= tokens {
		return s
	}
	estimate := int(float64(n) * float64(tokens) / float64(total))
	lo := max(0, int(float64(estimate)*0.8))
	hi := min(n, ceil(float64(estimate)*1.2))
	best := 0
	for i := 0; lo <= hi && i < 10; i++ {
		mid := (lo + hi) / 2
		if EstimateTokens(utf16Slice(s, 0, mid)) <= tokens {
			best, lo = mid, mid+1
		} else {
			hi = mid - 1
		}
	}
	return utf16Slice(s, 0, best)
}

// truncateEnd ports vf: binary-search the longest suffix within tokens.
func truncateEnd(s string, tokens int) string {
	if tokens <= 0 {
		return ""
	}
	n := utf16Len(s)
	total := EstimateTokens(s)
	if total <= tokens {
		return s
	}
	keep := int(float64(n) * float64(tokens) / float64(total))
	start := n - keep
	lo := max(0, int(float64(start)*0.8))
	hi := min(n, ceil(float64(start)*1.2))
	best := n
	for i := 0; lo <= hi && i < 10; i++ {
		mid := (lo + hi) / 2
		if EstimateTokens(utf16Slice(s, mid, n)) <= tokens {
			best, hi = mid, mid-1
		} else {
			lo = mid + 1
		}
	}
	return utf16Slice(s, best, n)
}

// larkInvisible is vo's list of code points Lark puts into copied text.
var larkInvisible = map[rune]bool{
	0x200b: true, 0x200c: true, 0x200d: true, 0x200e: true, 0x200f: true,
	0x2028: true, 0x2029: true, 0x2060: true, 0xfeff: true, 0x180e: true,
}

// IsLark reports the app identifiers the renderer normalizes (_0xf9d8bf).
func IsLark(bundleID string) bool {
	return bundleID == "com.larksuite.larkApp" || bundleID == "com.electron.lark"
}

// NormalizeLarkSelection ports vo(text) || text: replace each invisible
// separator with a newline, returning the input unchanged when none occur.
func NormalizeLarkSelection(s string) string {
	var b strings.Builder
	found := false
	for _, r := range s {
		if larkInvisible[r] {
			found = true
			b.WriteByte('\n')
			continue
		}
		b.WriteRune(r)
	}
	if !found {
		return s
	}
	return b.String()
}

// PrepareSelectedText ports the renderer's _0xf9d8bf without its session
// bookkeeping: trim, apply the Lark normalization, trim again. Typeless
// returns "" when there is no cursor state; callers only pass text that came
// from a focused input.
func PrepareSelectedText(text, bundleID string) string {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return ""
	}
	if IsLark(bundleID) {
		trimmed = NormalizeLarkSelection(trimmed)
	}
	return strings.TrimSpace(trimmed)
}

// DisableSimulateCopy ports Do(appName, bundleId): Finder never gets a
// simulated copy, and Mo (the app-name list) is empty in 2.10.0.
func DisableSimulateCopy(appName, bundleID string) bool {
	return bundleID == "com.apple.finder"
}

// HostOf ports Sf: the URL hostname, or "" when it does not parse.
func HostOf(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Hostname()
}

func ceil(v float64) int {
	i := int(v)
	if float64(i) < v {
		i++
	}
	return i
}

func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

// utf16Slice is String.prototype.slice on UTF-16 units. A cut through a
// surrogate pair drops the orphaned half, as Go strings cannot hold it.
func utf16Slice(s string, start, end int) string {
	units := utf16.Encode([]rune(s))
	start = max(0, min(start, len(units)))
	end = max(start, min(end, len(units)))
	return string(utf16.Decode(units[start:end]))
}

// Text-capture blacklist: the bundled Sp (version 1.0.3) macOS entries.
// collectFullContext computes isTextCaptureBlockedByBlacklist from
// app_blacklist (so: case-insensitive exact or regex on the bundle id) and
// url_blacklist (no: exact, regex or case-insensitive prefix on the page URL),
// and then skips visible text and surrounding content. Typeless refreshes the
// list from /app/get_blacklist_domain; this port only has the bundled copy.
// The whitelists belong to post-insertion edit tracking, not to capture.
var (
	appBlacklistExact = []string{
		"com.sublimetext.4",
		"com.tencent.xinWeChat",
		"com.alibaba.DingTalkMac",
		"com.microsoft.Excel",
		"com.kingsoft.wpsoffice.mac",
		"dev.zed.Zed",
		"com.meta.endo",
	}
	urlBlacklistPrefix = []string{
		"https://docs.google.com/document/d",
		"https://docs.qq.com/doc/",
		"https://docs.qq.com/sheet/",
	}
)

// TextCaptureBlocked ports isTextCaptureBlockedByBlacklist for the bundled
// config.
func TextCaptureBlocked(bundleID, pageURL string) bool {
	if bundleID != "" {
		for _, id := range appBlacklistExact {
			if strings.EqualFold(id, bundleID) {
				return true
			}
		}
	}
	if pageURL != "" {
		lower := strings.ToLower(pageURL)
		for _, prefix := range urlBlacklistPrefix {
			if strings.HasPrefix(lower, strings.ToLower(prefix)) {
				return true
			}
		}
	}
	return false
}
