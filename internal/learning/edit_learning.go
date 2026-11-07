// Package learning ports SayRel's dictionary learning: the pure word-diff
// helpers from src/shared/editLearning.ts and the tracker from
// src/main/services/dictionaryLearning.ts.
package learning

import (
	"math"
	"regexp"
	"strings"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

var (
	// wordShapeRe mirrors the original's Unicode letter/mark shape check:
	// start and end with a letter or combining mark, with letters, marks,
	// spaces, dots, apostrophes and hyphens in between.
	wordShapeRe = regexp.MustCompile(`^[\pL\pM][\pL\pM .'-]*[\pL\pM]$`)
	// hanRe detects CJK ideographs, mirroring /\p{Script=Han}/u.
	hanRe   = regexp.MustCompile(`\p{Han}`)
	latinRe = regexp.MustCompile(`\p{Latin}`)
	// forbiddenRe rejects words containing digits, newlines, or the original's
	// disallowed characters @ : / \.
	forbiddenRe = regexp.MustCompile(`[0-9\n\r@:/\\]`)
)

// DictatedRegion extracts the text that now occupies the region where the
// dictation was inserted, mirroring dictatedRegion in editLearning.ts. It
// returns nil when the before/after snapshots do not describe the same target
// or the edit region is empty.
func DictatedRegion(before, after insertion.InputSnapshot) *string {
	if before.TargetID != after.TargetID || after.HasMarkedText || after.SecureInput {
		return nil
	}
	prefix := textutil.UTF16Substring(before.Value, 0, before.CaretLocation)
	suffix := textutil.UTF16Substring(before.Value, before.CaretLocation+before.SelectionLength, textutil.UTF16Len(before.Value))
	if !strings.HasPrefix(after.Value, prefix) || !strings.HasSuffix(after.Value, suffix) {
		return nil
	}
	prefixLen := textutil.UTF16Len(prefix)
	suffixLen := textutil.UTF16Len(suffix)
	afterLen := textutil.UTF16Len(after.Value)
	if afterLen < prefixLen+suffixLen {
		return nil
	}
	var text string
	if suffix == "" {
		text = textutil.UTF16Substring(after.Value, prefixLen, afterLen)
	} else {
		text = textutil.UTF16Substring(after.Value, prefixLen, afterLen-suffixLen)
	}
	text = strings.TrimSpace(text)
	if text == "" || textutil.UTF16Len(text) > 1000 {
		return nil
	}
	return &text
}

// CorrectedWords returns up to five short replacement words learned from a
// user edit, mirroring correctedWords in editLearning.ts.
func CorrectedWords(inserted, edited string) []string {
	before := strings.TrimSpace(inserted)
	after := strings.TrimSpace(edited)
	beforeLen := textutil.UTF16Len(before)
	afterLen := textutil.UTF16Len(after)
	if before == "" || before == after || beforeLen > 1000 || afterLen > 1000 ||
		float64(afterLen) < float64(beforeLen)*0.5 || float64(afterLen) > float64(beforeLen)*2 {
		return nil
	}

	changes := diffWordsWithSpace(before, after)
	unchanged := 0
	for _, c := range changes {
		if !c.Added && !c.Removed {
			unchanged += textutil.UTF16Len(c.Value)
		}
	}
	maxLen := beforeLen
	if afterLen > maxLen {
		maxLen = afterLen
	}
	if float64(unchanged) < float64(maxLen)*0.6 {
		return nil
	}

	var candidates []string
	positions := make([]int, len(changes))
	position := 0
	for i, change := range changes {
		positions[i] = position
		if !change.Removed {
			position += textutil.UTF16Len(change.Value)
		}
	}
	for i := 0; i < len(changes)-1; i++ {
		old, replacement := changes[i], changes[i+1]
		if !old.Removed || !replacement.Added {
			continue
		}
		word := strings.TrimSpace(replacement.Value)
		removed := strings.TrimSpace(old.Value)
		if hanRe.MatchString(word) {
			if latinRe.MatchString(word) {
				continue
			}
			start := positions[i+1]
			end := start + textutil.UTF16Len(replacement.Value)
			if ranges, err := textutil.WordRanges(after); err == nil {
				for _, wordRange := range ranges {
					if wordRange.Start < start && start < wordRange.End {
						start = wordRange.Start
					}
					if wordRange.Start < end && end < wordRange.End {
						end = wordRange.End
					}
				}
				word = strings.TrimSpace(textutil.UTF16Substring(after, start, end))
			}
		}
		wordLen := textutil.UTF16Len(word)
		removedLen := textutil.UTF16Len(removed)
		if removed == "" || removedLen > 60 || wordLen < 2 || wordLen > 60 || forbiddenRe.MatchString(word) {
			continue
		}
		if !wordShapeRe.MatchString(word) || len(strings.FieldsFunc(word, isJSWhitespace)) > 3 {
			continue
		}
		if strings.ToLower(word) == strings.ToLower(removed) {
			continue
		}
		if hanRe.MatchString(word) {
			// Some editors expose uncommitted pinyin as ordinary AX text.
			// Conservatively skip mixed Han/Latin corrections such as 青nan;
			// genuine mixed-script terms can still be added manually.
			if wordLen > 8 || latinRe.MatchString(word) {
				continue
			}
		}
		candidates = append(candidates, word)
	}

	seen := make(map[string]struct{}, len(candidates))
	out := make([]string, 0, 5)
	for _, word := range candidates {
		if _, ok := seen[word]; ok {
			continue
		}
		seen[word] = struct{}{}
		out = append(out, word)
		if len(out) == 5 {
			break
		}
	}
	return out
}

// isExtendedWordChar mirrors the extendedWordChars character class from
// jsdiff's word.js.
func isExtendedWordChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_' ||
		r == 0x00AD ||
		(r >= 0x00C0 && r <= 0x00D6) ||
		(r >= 0x00D8 && r <= 0x00F6) ||
		(r >= 0x00F8 && r <= 0x02C6) ||
		(r >= 0x02C8 && r <= 0x02D7) ||
		(r >= 0x02DE && r <= 0x02FF) ||
		(r >= 0x1E00 && r <= 0x1EFF)
}

// isJSWhitespace mirrors ECMAScript's Unicode \s set (with the u flag).
func isJSWhitespace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ',
		0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// tokenizeWordsWithSpace mirrors jsdiff's WordsWithSpaceDiff.tokenize: one
// token per newline, per run of extended word characters, per run of
// non-newline whitespace, and one token per remaining character.
func tokenizeWordsWithSpace(s string) []string {
	runes := []rune(s)
	var tokens []string
	for i := 0; i < len(runes); {
		r := runes[i]
		if r == '\r' && i+1 < len(runes) && runes[i+1] == '\n' {
			tokens = append(tokens, "\r\n")
			i += 2
			continue
		}
		if r == '\n' {
			tokens = append(tokens, "\n")
			i++
			continue
		}
		if isExtendedWordChar(r) {
			j := i
			for j < len(runes) && isExtendedWordChar(runes[j]) {
				j++
			}
			tokens = append(tokens, string(runes[i:j]))
			i = j
			continue
		}
		if isJSWhitespace(r) && r != '\n' && r != '\r' {
			j := i
			for j < len(runes) && isJSWhitespace(runes[j]) && runes[j] != '\n' && runes[j] != '\r' {
				j++
			}
			tokens = append(tokens, string(runes[i:j]))
			i = j
			continue
		}
		tokens = append(tokens, string(r))
		i++
	}
	return tokens
}

type diffChange struct {
	Value   string
	Added   bool
	Removed bool
}

type diffComponent struct {
	count    int
	added    bool
	removed  bool
	previous *diffComponent
}

type diffPath struct {
	oldPos        int
	lastComponent *diffComponent
}

// diffWordsWithSpace mirrors jsdiff's diffWordsWithSpace: tokenize both
// strings and run the Myers diff over tokens.
func diffWordsWithSpace(oldStr, newStr string) []diffChange {
	return diffTokens(tokenizeWordsWithSpace(oldStr), tokenizeWordsWithSpace(newStr))
}

func diffTokens(oldTokens, newTokens []string) []diffChange {
	oldLen := len(oldTokens)
	newLen := len(newTokens)
	editLength := 1
	maxEditLength := oldLen + newLen

	bestPath := make(map[int]*diffPath)
	seed := &diffPath{oldPos: -1}
	newPos := extractCommon(seed, newTokens, oldTokens, 0)
	bestPath[0] = seed
	if seed.oldPos+1 >= oldLen && newPos+1 >= newLen {
		return buildDiffValues(seed.lastComponent, newTokens, oldTokens)
	}

	minDiagonal := math.MinInt
	maxDiagonal := math.MaxInt
	for editLength <= maxEditLength {
		lo := -editLength
		if lo < minDiagonal {
			lo = minDiagonal
		}
		hi := editLength
		if hi > maxDiagonal {
			hi = maxDiagonal
		}
		for diagonal := lo; diagonal <= hi; diagonal += 2 {
			removePath := bestPath[diagonal-1]
			addPath := bestPath[diagonal+1]
			if removePath != nil {
				delete(bestPath, diagonal-1)
			}
			canAdd := false
			addPathNewPos := 0
			if addPath != nil {
				addPathNewPos = addPath.oldPos - diagonal
				canAdd = addPathNewPos >= 0 && addPathNewPos < newLen
			}
			canRemove := removePath != nil && removePath.oldPos+1 < oldLen
			if !canAdd && !canRemove {
				delete(bestPath, diagonal)
				continue
			}
			var base *diffPath
			if !canRemove || (canAdd && removePath.oldPos < addPath.oldPos) {
				base = addToDiffPath(addPath, true, false, 0)
			} else {
				base = addToDiffPath(removePath, false, true, 1)
			}
			newPos = extractCommon(base, newTokens, oldTokens, diagonal)
			if base.oldPos+1 >= oldLen && newPos+1 >= newLen {
				return buildDiffValues(base.lastComponent, newTokens, oldTokens)
			}
			bestPath[diagonal] = base
			if base.oldPos+1 >= oldLen {
				if diagonal-1 < maxDiagonal {
					maxDiagonal = diagonal - 1
				}
			}
			if newPos+1 >= newLen {
				if diagonal+1 > minDiagonal {
					minDiagonal = diagonal + 1
				}
			}
		}
		editLength++
	}
	return nil
}

func extractCommon(base *diffPath, newTokens, oldTokens []string, diagonal int) int {
	oldLen := len(oldTokens)
	newLen := len(newTokens)
	oldPos := base.oldPos
	newPos := oldPos - diagonal
	commonCount := 0
	for newPos+1 < newLen && oldPos+1 < oldLen && oldTokens[oldPos+1] == newTokens[newPos+1] {
		newPos++
		oldPos++
		commonCount++
	}
	if commonCount > 0 {
		base.lastComponent = &diffComponent{
			count:    commonCount,
			added:    false,
			removed:  false,
			previous: base.lastComponent,
		}
	}
	base.oldPos = oldPos
	return newPos
}

func addToDiffPath(path *diffPath, added, removed bool, oldPosInc int) *diffPath {
	last := path.lastComponent
	if last != nil && last.added == added && last.removed == removed {
		return &diffPath{
			oldPos: path.oldPos + oldPosInc,
			lastComponent: &diffComponent{
				count:    last.count + 1,
				added:    added,
				removed:  removed,
				previous: last.previous,
			},
		}
	}
	return &diffPath{
		oldPos: path.oldPos + oldPosInc,
		lastComponent: &diffComponent{
			count:    1,
			added:    added,
			removed:  removed,
			previous: last,
		},
	}
}

func buildDiffValues(lastComponent *diffComponent, newTokens, oldTokens []string) []diffChange {
	var components []*diffComponent
	for c := lastComponent; c != nil; c = c.previous {
		components = append(components, c)
	}
	for i, j := 0, len(components)-1; i < j; i, j = i+1, j-1 {
		components[i], components[j] = components[j], components[i]
	}

	out := make([]diffChange, 0, len(components))
	newPos, oldPos := 0, 0
	for _, comp := range components {
		var value string
		if !comp.removed {
			value = strings.Join(newTokens[newPos:newPos+comp.count], "")
			newPos += comp.count
			if !comp.added {
				oldPos += comp.count
			}
		} else {
			value = strings.Join(oldTokens[oldPos:oldPos+comp.count], "")
			oldPos += comp.count
		}
		out = append(out, diffChange{Value: value, Added: comp.added, Removed: comp.removed})
	}
	return out
}
