package webaction

import "testing"

func TestCanonicalSearchTargets(t *testing.T) {
	for _, test := range []struct{ target, spoken, want string }{
		{"https://google.com/search?q=Go+%E6%95%99%E7%A8%8B", "搜索 Go 教程", "https://www.google.com/search?q=Go+%E6%95%99%E7%A8%8B"},
		{"https://www.youtube.com/results?search_query=Go+%E6%95%99%E7%A8%8B", "在 YouTube 搜索Go教程", "https://www.youtube.com/results?search_query=Go+%E6%95%99%E7%A8%8B"},
		{"https://www.amazon.com/s?k=Patagonia+jackets", "Search Patagonia jackets on Amazon", "https://www.amazon.com/s?k=Patagonia+jackets"},
		{"https://github.com/search?q=go+sqlite", "Search GitHub for Go SQLite", "https://github.com/search?q=go+sqlite"},
		{"https://example.org/a?b=c", "打开 https://example.org/a?b=c", "https://example.org/a?b=c"},
	} {
		got, err := CanonicalTarget(test.target, test.spoken)
		if err != nil || got != test.want {
			t.Fatalf("%s: got=%s err=%v", test.target, got, err)
		}
	}
}

func TestRejectsUnsupportedOrContextDerivedTargets(t *testing.T) {
	for _, target := range []string{
		"javascript:alert(1)", "file:///tmp/file", "mailto:user@example.com", "https://user:secret@www.google.com/search?q=Go",
		"https://www.google.com.evil.test/search?q=Go", "https://www.google.com:444/search?q=Go", "https://www.google.com/search?q=private+selected+text",
		"https://www.google.com/search?q=Go&context=private", "https://www.google.com/search?q=Go&q=private", "https://www.google.com/search?q=Go#private",
		"https://www.youtube.com/watch?v=Go", "https://unknown.example/search?q=Go", "https://www.google.com/search?q=%GG", "https://www.google.com/search?q=",
	} {
		if _, err := CanonicalTarget(target, "搜索 Go"); err == nil {
			t.Fatalf("accepted %s", target)
		}
	}
}
