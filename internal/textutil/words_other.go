//go:build !darwin

package textutil

import "github.com/go-text/typesetting/segmenter"

// Non-macOS tooling uses Unicode word boundaries. Shipping macOS builds use
// ICU, including its language dictionaries, in words_darwin.go.
func WordCount(text string) (int, error) {
	ranges, err := WordRanges(text)
	return len(ranges), err
}

func WordRanges(text string) ([]WordRange, error) {
	runes := []rune(text)
	offsets := make([]int, len(runes)+1)
	for i, r := range runes {
		offsets[i+1] = offsets[i] + 1
		if r > 0xffff {
			offsets[i+1]++
		}
	}
	var sg segmenter.Segmenter
	sg.InitWithString(text)
	it := sg.WordIterator()
	var ranges []WordRange
	for it.Next() {
		word := it.Word()
		ranges = append(ranges, WordRange{Start: offsets[word.Offset], End: offsets[word.Offset+len(word.Text)]})
	}
	return ranges, nil
}
