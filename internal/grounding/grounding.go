// Package grounding ports Typeless's web_metadata contract and paragraph
// source lookup from BKM3Eizp.js (q, ne, se). Offsets use JavaScript UTF-16
// code units, rather than Go byte offsets.
package grounding

import (
	"net/url"
	"strings"
	"unicode/utf16"
)

type Metadata struct {
	Chunks   []Chunk   `json:"grounding_chunks"`
	Supports []Support `json:"grounding_supports"`
}

type Chunk struct {
	Web *Web `json:"web,omitempty"`
}

type Web struct {
	Domain  string `json:"domain"`
	Title   string `json:"title"`
	URI     string `json:"uri"`
	IconURL string `json:"icon_url,omitempty"`
}

type Support struct {
	Segment      Segment `json:"segment"`
	ChunkIndices []int   `json:"grounding_chunk_indices"`
}

type Segment struct {
	EndIndex int `json:"end_index"`
}

// SourcesForRange mirrors se's exclusive start/inclusive end lookup, with
// stable ordering and per-block URI deduplication. Reject non-web destinations
// at the local adapter boundary before they reach clickable citations.
func (m *Metadata) SourcesForRange(start, end int) []Web {
	if m == nil || start < 0 || end <= start {
		return nil
	}
	var sources []Web
	seen := map[string]bool{}
	for _, support := range m.Supports {
		if support.Segment.EndIndex <= start || support.Segment.EndIndex > end {
			continue
		}
		for _, index := range support.ChunkIndices {
			if index < 0 || index >= len(m.Chunks) {
				continue
			}
			web := m.Chunks[index].Web
			if web == nil || seen[web.URI] || !IsWebURL(web.URI) {
				continue
			}
			seen[web.URI] = true
			sources = append(sources, *web)
		}
	}
	return sources
}

func IsWebURL(value string) bool {
	u, err := url.Parse(value)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil && u.Opaque == "" && !strings.ContainsAny(value, "\r\n\t")
}

func UTF16Length(value string) int {
	return len(utf16.Encode([]rune(value)))
}
