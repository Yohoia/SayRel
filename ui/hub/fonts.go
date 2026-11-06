package hub

import (
	_ "embed"
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Prompt is Typeless's brand typeface for display headings. The four faces
// are copied verbatim from Typeless 2.10.0's renderer assets; body text keeps
// using the macOS system font (SF Pro with PingFang fallback), exactly like
// Typeless.
//
// Source asset: fonts/DiBzP1oc.ttf
//
//go:embed fonts/prompt-regular.ttf
var promptRegular []byte

// Source asset: fonts/D10sta-M.ttf
//
//go:embed fonts/prompt-medium.ttf
var promptMedium []byte

// Source asset: fonts/CjAZVCPa.ttf
//
//go:embed fonts/prompt-semibold.ttf
var promptSemibold []byte

// Source asset: fonts/C-Ht9nTF.ttf
//
//go:embed fonts/prompt-bold.ttf
var promptBold []byte

// RegisterFonts installs the Typeless brand fonts mygo can render with
// ui.Text(...).Font("Prompt").
func RegisterFonts() error {
	for _, f := range []struct {
		data []byte
		name string
	}{
		{promptRegular, "Prompt"},
		{promptMedium, "Prompt"},
		{promptSemibold, "Prompt"},
		{promptBold, "Prompt"},
	} {
		if err := ui.RegisterFont(f.data, f.name); err != nil {
			return fmt.Errorf("register %s: %w", f.name, err)
		}
	}
	return nil
}
