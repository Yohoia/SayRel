package textutil

// WordRange identifies a word using UTF-16 offsets, matching input snapshots.
type WordRange struct {
	Start, End int
}
