// Package textutil provides UTF-16 helpers that mirror JavaScript string
// semantics. macOS accessibility APIs report caret and selection ranges as
// UTF-16 code-unit offsets (NSString NSRange), so slicing text by byte index
// would corrupt non-ASCII strings.
package textutil

import "strings"

// UTF16Len reports the number of UTF-16 code units in s, mirroring
// JavaScript's String.prototype.length.
func UTF16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xFFFF {
			n += 2
		} else {
			n++
		}
	}
	return n
}

// UTF16Substring returns s[start:end] measured in UTF-16 code units, matching
// JavaScript's String.prototype.slice. Offsets are clamped to the string
// bounds, and an offset that would split a surrogate pair is rounded to the
// enclosing rune so the result is always valid UTF-8.
func UTF16Substring(s string, start, end int) string {
	total := UTF16Len(s)
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = 0
	}
	if start > total {
		start = total
	}
	if end > total {
		end = total
	}
	if start >= end {
		return ""
	}
	var b strings.Builder
	pos := 0
	for _, r := range s {
		width := 1
		if r > 0xFFFF {
			width = 2
		}
		if pos < end && pos+width > start {
			b.WriteRune(r)
		}
		pos += width
		if pos >= end {
			break
		}
	}
	return b.String()
}
