package providers

import (
	"regexp"
	"strings"
)

// normalizeText mirrors normalizeText: normalize line endings and trim.
func normalizeText(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
}

var trailingSpace = regexp.MustCompile(`\s$`)

// EnsureTrailingSpace mirrors ensureTrailingSpace.
func EnsureTrailingSpace(text string, enabled bool) string {
	if !enabled || text == "" || trailingSpace.MatchString(text) {
		return text
	}
	return text + " "
}
