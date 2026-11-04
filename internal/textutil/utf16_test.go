package textutil

import "testing"

func TestUTF16Len(t *testing.T) {
	cases := map[string]int{
		"":       0,
		"abc":    3,
		"你好":     2,
		"👋":      2,
		"a👋b":    4,
		"𝄞music": 7,
	}
	for s, want := range cases {
		if got := UTF16Len(s); got != want {
			t.Errorf("UTF16Len(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestUTF16Substring(t *testing.T) {
	cases := []struct {
		s, want string
		start   int
		end     int
	}{
		{"a你好b", "你好", 1, 3},
		{"a👋b", "👋", 1, 3},
		{"hello", "ell", 1, 4},
		{"hello", "", 0, 0},
		{"hello", "hello", 0, 99},
		{"hello", "hello", -5, 99},
	}
	for _, c := range cases {
		if got := UTF16Substring(c.s, c.start, c.end); got != c.want {
			t.Errorf("UTF16Substring(%q, %d, %d) = %q, want %q", c.s, c.start, c.end, got, c.want)
		}
	}
}
