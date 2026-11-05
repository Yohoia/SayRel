package hub

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// maxShortcutBindings is Ht in DyuUATRn.js: up to four bindings a feature.
const maxShortcutBindings = 4

// shortcutFeatures lists the settings rows in Typeless order with the darwin
// defaults from nn (DOsqn1Op.js:1003-1008).
var shortcutFeatures = []struct{ key, fallback string }{
	{"dictate", "Fn"},
	{"translate", "Fn+LeftShift"},
	{"ask", "Fn+Space"},
}

func defaultShortcut(key string) string {
	for _, f := range shortcutFeatures {
		if f.key == key {
			return f.fallback
		}
	}
	return ""
}

// splitShortcut is ea (DOsqn1Op.js:870): split on "+" except NumpadAdd.
func splitShortcut(value string) []string {
	if value == "" {
		return nil
	}
	return strings.Split(value, "+")
}

// sortShortcuts is the Typeless binding sort: drop empty values, then fewer
// keys first, keeping the original order between equal counts.
func sortShortcuts(values []string) []string {
	out := slices.DeleteFunc(slices.Clone(values), func(v string) bool { return v == "" })
	slices.SortStableFunc(out, func(a, b string) int { return len(splitShortcut(a)) - len(splitShortcut(b)) })
	return out
}

// typelessKeyName maps the native helper's names to Typeless key names so
// the reserved list tf and the labels Fs read the same as the original.
func typelessKeyName(key string) string {
	switch key {
	case "LeftCommand":
		return "LeftCmd"
	case "RightCommand":
		return "RightCmd"
	case "LeftControl":
		return "LeftCtrl"
	case "RightControl":
		return "RightCtrl"
	case "LeftAlt":
		return "LeftOption"
	case "RightAlt":
		return "RightOption"
	case "KeyCode179", "KeyCode63", "Globe":
		return "Fn"
	}
	if n, ok := strings.CutPrefix(key, "Mouse"); ok {
		if _, err := strconv.Atoi(n); err == nil {
			return "MouseButton" + n
		}
	}
	return key
}

var leftRightKey = regexp.MustCompile(`^(Left|Right)([A-Z])`)
var mouseButtonKey = regexp.MustCompile(`^MouseButton(\d+)$`)

// shortcutKeyLabel is Fs (DOsqn1Op.js:853): "Mouse N", or a space after a
// Left/Right prefix, applied to the Typeless key name.
func shortcutKeyLabel(key string) string {
	key = typelessKeyName(key)
	if mouseButtonKey.MatchString(key) {
		return mouseButtonKey.ReplaceAllString(key, "Mouse $1")
	}
	return leftRightKey.ReplaceAllString(key, "$1 $2")
}

// reservedShortcuts is tf (DOsqn1Op.js:1036-1098).
var reservedShortcuts = []string{
	"LeftCmd+C", "LeftCmd+V", "LeftCmd+X", "LeftCmd+A", "LeftCmd+S", "LeftCmd+Z", "LeftCmd+Y", "LeftCmd+W",
	"LeftCmd+Q", "LeftCmd+R", "LeftCmd+N", "LeftCmd+O", "LeftCmd+F", "LeftCmd+G", "LeftCmd+H", "LeftCmd+Tab",
	"LeftCmd+LeftShift+Tab", "LeftCmd+Space", "LeftCmd+LeftOption+Escape", "LeftCmd+,",
	"LeftCtrl+C", "LeftCtrl+V", "LeftCtrl+X", "LeftCtrl+A", "LeftCtrl+S", "LeftCtrl+Z", "LeftCtrl+Y", "LeftCtrl+W",
	"LeftCtrl+Q", "LeftCtrl+R", "LeftCtrl+N", "LeftCtrl+O", "LeftCtrl+F", "LeftCtrl+G", "LeftCtrl+Tab",
	"LeftCtrl+LeftShift+Tab", "LeftOption+Tab", "LeftOption+F4",
	"F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8", "F9", "F10", "F11", "F12",
	"Escape", "Enter", "Return", "Delete", "Backspace", "Tab", "Space", "CapsLock", "Pause",
}

var singleAlnum = regexp.MustCompile("^[a-zA-Z0-9`]$")
var singleLetterOrDigit = regexp.MustCompile(`^[a-zA-Z0-9]$`)
var singleLetter = regexp.MustCompile(`^[a-zA-Z]$`)
var singleDigit = regexp.MustCompile(`^[0-9]$`)

func shortcutIdentity(value string) string {
	keys := splitShortcut(value)
	for i, key := range keys {
		keys[i] = strings.TrimSpace(key)
	}
	slices.Sort(keys)
	return strings.Join(keys, "+")
}

// validateShortcut is the Typeless rule chain (DyuUATRn.js:1798-1870) in its
// original order. bindings holds every feature's current values; the slot
// being edited (key, index) is skipped by the duplicate check. The result is
// the zh-CN source string of the error, or "" when the keys are accepted.
func validateShortcut(keys []string, bindings map[string][]string, key string, index int) string {
	if len(keys) == 0 {
		return ""
	}
	if !slices.ContainsFunc(keys, func(k string) bool { return !singleAlnum.MatchString(k) }) {
		return "快捷键不能只包含字母和数字"
	}
	if len(keys) > 3 {
		return "快捷键必须包含3个或更少的键"
	}
	named := make([]string, len(keys))
	for i, k := range keys {
		named[i] = typelessKeyName(k)
	}
	if slices.Contains(reservedShortcuts, strings.Join(named, "+")) {
		return "此快捷键已保留供系统使用"
	}
	var alnum []string
	for _, k := range keys {
		if singleLetterOrDigit.MatchString(k) {
			alnum = append(alnum, k)
		}
	}
	if len(alnum) >= 2 {
		var letters []string
		for _, k := range alnum {
			if singleLetter.MatchString(k) {
				letters = append(letters, strings.ToLower(k))
			}
		}
		if len(letters) >= 2 {
			slices.Sort(letters)
			for i := 0; i < len(letters)-1; i++ {
				if letters[i+1][0]-letters[i][0] == 1 {
					return "不能使用连续字母"
				}
			}
		}
		var digits []int
		for _, k := range alnum {
			if singleDigit.MatchString(k) {
				n, _ := strconv.Atoi(k)
				digits = append(digits, n)
			}
		}
		if len(digits) >= 2 {
			slices.Sort(digits)
			for i := 0; i < len(digits)-1; i++ {
				if digits[i+1]-digits[i] == 1 {
					return "不能使用连续数字"
				}
			}
		}
	}
	identity := shortcutIdentity(strings.Join(keys, "+"))
	for feature, values := range bindings {
		for i, value := range values {
			if value == "" || (feature == key && i == index) {
				continue
			}
			if shortcutIdentity(value) == identity {
				return "此快捷键已在使用中"
			}
		}
	}
	return ""
}
