package hub

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

// reference-icons.json is copied verbatim from the original SayRel
// (src/renderer/shared/reference-icons.json), whose comment notes that the
// paths and viewBoxes come from the shipped Typeless UI. It is the single
// source of truth for the navigation and page icons.
//
//go:embed reference-icons.json
var referenceIconsJSON []byte

type iconSpec struct {
	ViewBox string           `json:"viewBox"`
	Paths   []map[string]any `json:"paths"`
}

// referenceIcons holds every icon parsed from reference-icons.json.
var referenceIcons = loadReferenceIcons()

func loadReferenceIcons() map[string]*ui.SVG {
	var spec map[string]iconSpec
	if err := json.Unmarshal(referenceIconsJSON, &spec); err != nil {
		panic("hub: reference-icons.json: " + err.Error())
	}
	out := make(map[string]*ui.SVG, len(spec))
	for name, s := range spec {
		out[name] = ui.MustParseSVG([]byte(buildSVG(s)))
	}
	return out
}

// buildSVG turns an iconSpec into an SVG document mygo can parse. React
// camelCase attributes are spelled out in their SVG names.
func buildSVG(s iconSpec) string {
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="`)
	b.WriteString(s.ViewBox)
	b.WriteString(`">`)
	for _, p := range s.Paths {
		b.WriteString(`<path`)
		keys := make([]string, 0, len(p))
		for k := range p {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			attr := svgAttribute(k)
			if attr == "" {
				continue
			}
			v, ok := p[k].(string)
			if !ok {
				continue
			}
			b.WriteByte(' ')
			b.WriteString(attr)
			b.WriteString(`="`)
			b.WriteString(escapeSVGAttr(v))
			b.WriteByte('"')
		}
		b.WriteString(`/>`)
	}
	b.WriteString(`</svg>`)
	return b.String()
}

// svgAttribute maps the JSON's React attribute names to SVG attributes.
func svgAttribute(name string) string {
	switch name {
	case "d", "fill", "stroke":
		return name
	case "fillRule":
		return "fill-rule"
	case "clipRule":
		return "clip-rule"
	case "strokeWidth":
		return "stroke-width"
	case "strokeLinecap":
		return "stroke-linecap"
	case "strokeLinejoin":
		return "stroke-linejoin"
	case "shapeRendering":
		return "shape-rendering"
	default:
		return ""
	}
}

func escapeSVGAttr(s string) string {
	if !strings.ContainsAny(s, `"&<>`) {
		return s
	}
	r := strings.NewReplacer(
		`"`, "&quot;",
		`&`, "&amp;",
		`<`, "&lt;",
		`>`, "&gt;",
	)
	return r.Replace(s)
}
