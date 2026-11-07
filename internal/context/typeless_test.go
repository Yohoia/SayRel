package context

import (
	"strings"
	"testing"
)

// Expected values are computed by hand from the Typeless 2.10.0 functions
// (Ts, Vo, zo, vf, vo, Do, Sf) in main.index.deobf.js / BHIm7wKJ.mjs.

func TestEstimateTokensMatchesTs(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 0},
		{"hello world", 3},            // max(2*1.3, 11/4)=2.75 → 3
		{"a", 2},                      // max(1.3, 0.25) → 2
		{"你好世界", 4},                   // CJK 100% → ceil(4/1.3)=4
		{strings.Repeat("中", 13), 10}, // ceil(13/1.3)=10
		{"ab 你", 3},                   // CJK 1/4 ≤ .3 → ceil(max(2*1.3, 4/4))=3
	}
	for _, c := range cases {
		if got := EstimateTokens(c.in); got != c.want {
			t.Errorf("EstimateTokens(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestTruncateMiddleKeepsShortTextAndCapsUnits(t *testing.T) {
	if got := TruncateMiddle("short selection", SelectedTextMaxTokens); got != "short selection" {
		t.Fatalf("short text changed: %q", got)
	}
	if got := TruncateMiddle("", 10); got != "" {
		t.Fatalf("empty = %q", got)
	}
	// slice(0, 30000) applies before the token check.
	long := strings.Repeat("中", 35000)
	got := TruncateMiddle(long, 1_000_000)
	if utf16Len(got) != 30000 {
		t.Fatalf("units = %d, want 30000", utf16Len(got))
	}
}

func TestTruncateMiddleKeepsHeadAndTailWithinBudget(t *testing.T) {
	words := make([]string, 0, 3000) // stays under the 30000-unit cap
	for i := 0; i < 3000; i++ {
		words = append(words, "word")
	}
	text := "START " + strings.Join(words, " ") + " END"
	got := TruncateMiddle(text, 100)
	if !strings.HasPrefix(got, "START") || !strings.HasSuffix(got, "END") || !strings.Contains(got, "...") {
		t.Fatalf("truncated = %.60q … %.60q", got, got[max(0, len(got)-60):])
	}
	head, tail, _ := strings.Cut(got, "...")
	budget := 100 - EstimateTokens("...")
	if EstimateTokens(head) > (budget+1)/2 || EstimateTokens(tail) > budget/2 {
		t.Fatalf("head %d / tail %d tokens exceed budget %d", EstimateTokens(head), EstimateTokens(tail), budget)
	}
	// Tiny budgets follow the maxTokens <= ellipsis branch.
	if got := TruncateMiddle(text, 1); got != "..." {
		t.Fatalf("tiny budget = %q, want ...", got)
	}
}

func TestLarkNormalizationMatchesVo(t *testing.T) {
	in := "first\u200bsecond\u2028third\ufefffourth"
	if got := NormalizeLarkSelection(in); got != "first\nsecond\nthird\nfourth" {
		t.Fatalf("got %q", got)
	}
	if got := NormalizeLarkSelection("plain"); got != "plain" {
		t.Fatalf("plain = %q", got)
	}
	if got := PrepareSelectedText("  a\u200bb  ", "com.larksuite.larkApp"); got != "a\nb" {
		t.Fatalf("lark prepare = %q", got)
	}
	if got := PrepareSelectedText("  a\u200bb  ", "com.apple.Notes"); got != "a\u200bb" {
		t.Fatalf("non-lark prepare = %q", got)
	}
	if !IsLark("com.electron.lark") || IsLark("com.lark.other") {
		t.Fatal("IsLark ids")
	}
}

func TestDisableSimulateCopyOnlyForFinder(t *testing.T) {
	if !DisableSimulateCopy("Finder", "com.apple.finder") {
		t.Fatal("Finder must not simulate copy")
	}
	if DisableSimulateCopy("Finder", "com.example.finder") || DisableSimulateCopy("Safari", "com.apple.Safari") {
		t.Fatal("Mo is empty; only the Finder bundle id disables copy")
	}
}

func TestHostOfMatchesSf(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.example.com/a?b=1": "www.example.com",
		"http://localhost:8080/x":       "localhost",
		"":                              "",
		"not a url":                     "",
		"example.com/path":              "",
	} {
		if got := HostOf(in); got != want {
			t.Errorf("HostOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTextCaptureBlacklistMatchesBundledConfig(t *testing.T) {
	blocked := []struct{ bundle, url string }{
		{"com.tencent.xinWeChat", ""},
		{"COM.MICROSOFT.EXCEL", ""},
		{"dev.zed.Zed", ""},
		{"com.google.Chrome", "https://docs.google.com/document/d/abc/edit"},
		{"com.apple.Safari", "HTTPS://DOCS.QQ.COM/sheet/xyz"},
	}
	for _, c := range blocked {
		if !TextCaptureBlocked(c.bundle, c.url) {
			t.Errorf("TextCaptureBlocked(%q, %q) = false", c.bundle, c.url)
		}
	}
	allowed := []struct{ bundle, url string }{
		{"com.apple.Notes", ""},
		{"com.google.Chrome", "https://docs.google.com/spreadsheets/d/abc"},
		{"com.tinyspeck.slackmacgap", ""}, // whitelisted for edit tracking, not a capture block
		{"", ""},
	}
	for _, c := range allowed {
		if TextCaptureBlocked(c.bundle, c.url) {
			t.Errorf("TextCaptureBlocked(%q, %q) = true", c.bundle, c.url)
		}
	}
}

func TestCaptureKeepsPageURLAndDerivesDomain(t *testing.T) {
	app := `{"appName":"Safari","bundleId":"com.apple.Safari","webTitle":"Docs","webDomain":"stale","webUrl":"https://docs.example.com/p?q=1"}`
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true}, stubFetchers(app, `{"role":"AXWebArea"}`, `{"visibleText":"page"}`, nil, nil, nil))
	if snap.FocusedApp.WebURL != "https://docs.example.com/p?q=1" || snap.FocusedApp.WebDomain != "docs.example.com" {
		t.Fatalf("app = %+v", snap.FocusedApp)
	}
	bad := `{"appName":"App","bundleId":"x","webDomain":"kept","webUrl":"::bad"}`
	snap = capture(Config{SendFocusedAppContext: true}, stubFetchers(bad, `{}`, `{}`, nil, nil, nil))
	if snap.FocusedApp.WebURL != "" || snap.FocusedApp.WebDomain != "kept" {
		t.Fatalf("unparseable URL kept: %+v", snap.FocusedApp)
	}
}

func TestCaptureSkipsVisibleTextForBlacklistedTargets(t *testing.T) {
	for _, app := range []string{
		`{"appName":"WeChat","bundleId":"com.tencent.xinWeChat"}`,
		`{"appName":"Chrome","bundleId":"com.google.Chrome","webUrl":"https://docs.qq.com/doc/abc"}`,
	} {
		snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true}, stubFetchers(app, `{"role":"AXTextArea"}`, `{"visibleText":"secret"}`, nil, nil, nil))
		if snap.VisibleText != "" {
			t.Fatalf("visible text captured for %s", app)
		}
	}
}

func TestVisibleTextLimitAppendsEllipsis(t *testing.T) {
	short := strings.Repeat("a", VisibleTextMaxUnits-1)
	if got := limitVisibleText(short); got != short {
		t.Fatal("text under the limit changed")
	}
	got := limitVisibleText(strings.Repeat("a", VisibleTextMaxUnits+50))
	if utf16Len(got) != VisibleTextMaxUnits+3 || !strings.HasSuffix(got, "...") {
		t.Fatalf("limited length = %d", utf16Len(got))
	}
}

func TestCaptureTruncatesLongSelection(t *testing.T) {
	long := strings.Repeat("word ", 8000)
	el := `{"role":"AXTextArea","selectedText":"` + long + `"}`
	snap := capture(Config{SendFocusedAppContext: true}, stubFetchers(`{"appName":"Notes"}`, el, `{}`, nil, nil, nil))
	if got := snap.FocusedInput.SelectedText; !strings.Contains(got, "...") || EstimateTokens(got) > SelectedTextMaxTokens {
		t.Fatalf("selection not truncated: %d tokens", EstimateTokens(got))
	}
}
