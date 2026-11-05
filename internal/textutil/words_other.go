//go:build !darwin

package textutil

import "github.com/go-text/typesetting/segmenter"

// Non-macOS tooling uses Unicode word boundaries. Shipping macOS builds use
// ICU, including its language dictionaries, in words_darwin.go.
func WordCount(text string) (int, error) {
	var sg segmenter.Segmenter
	sg.InitWithString(text)
	it := sg.WordIterator()
	count := 0
	for it.Next() {
		count++
	}
	return count, nil
}
