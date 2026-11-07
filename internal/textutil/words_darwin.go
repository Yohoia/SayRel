package textutil

import (
	"fmt"
	"runtime"
	"sync"
	"unicode/utf16"

	"github.com/ebitengine/purego"
)

var wordICU struct {
	once   sync.Once
	err    error
	open   func(int32, string, *uint16, int32, *int32) uintptr
	next   func(uintptr) int32
	status func(uintptr) int32
	close  func(uintptr)
}

// WordCount mirrors Intl.Segmenter('en', {granularity:'word'}). ICU is the
// same boundary-analysis engine used by the source Electron application,
// including dictionary segmentation for Thai and other unspaced scripts.
// Each call owns its iterator; only immutable function pointers are shared.
func WordCount(text string) (int, error) {
	ranges, err := WordRanges(text)
	return len(ranges), err
}

// WordRanges uses the same local ICU dictionaries as WordCount, retaining
// boundaries so a correction cannot cut a Chinese word at a shared character.
func WordRanges(text string) ([]WordRange, error) {
	if text == "" {
		return nil, nil
	}
	wordICU.once.Do(func() {
		h, err := purego.Dlopen("/usr/lib/libicucore.A.dylib", purego.RTLD_LAZY|purego.RTLD_LOCAL)
		if err != nil {
			wordICU.err = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"ubrk_open", &wordICU.open}, {"ubrk_next", &wordICU.next}, {"ubrk_getRuleStatus", &wordICU.status}, {"ubrk_close", &wordICU.close},
		} {
			address, err := purego.Dlsym(h, bind.name)
			if err != nil {
				wordICU.err = err
				return
			}
			purego.RegisterFunc(bind.fn, address)
		}
	})
	if wordICU.err != nil {
		return nil, fmt.Errorf("word segmentation unavailable: %w", wordICU.err)
	}
	encoded := utf16.Encode([]rune(text))
	var status int32
	iterator := wordICU.open(1, "en", &encoded[0], int32(len(encoded)), &status) // UBRK_WORD
	if iterator == 0 || status > 0 {
		if iterator != 0 {
			wordICU.close(iterator)
		}
		return nil, fmt.Errorf("word segmentation failed: ICU status %d", status)
	}
	defer func() { wordICU.close(iterator); runtime.KeepAlive(encoded) }()
	var ranges []WordRange
	start := 0
	for end := wordICU.next(iterator); end != -1; end = wordICU.next(iterator) {
		if wordICU.status(iterator) >= 100 {
			ranges = append(ranges, WordRange{Start: start, End: int(end)})
		}
		start = int(end)
	} // UBRK_WORD_NONE_LIMIT
	return ranges, nil
}
