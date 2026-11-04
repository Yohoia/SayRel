// Package theme mirrors the SayRel "paper / Hermes blue" palette from
// src/renderer/shared/styles/base.css :root. Values are the exact CSS
// colors so the Go floating bar matches the original pixel for pixel.
package theme

import "github.com/egoist/mygo/ui"

var (
	// Ink and its alpha steps.
	Ink         = ui.Hex("#0000c2")
	InkSoft     = ui.Hex("#0000c2d9")
	InkTertiary = ui.Hex("#0000c2b3")
	InkDisabled = ui.Hex("#0000c270")

	// Paper surfaces.
	Paper         = ui.Hex("#f2f2f2")
	PaperElevated = ui.Hex("#fafafa")
	PaperBottom   = ui.Hex("#e9e9f2")

	// Fills and lines.
	FillHover    = ui.Hex("#0000c20c")
	FillSelected = ui.Hex("#0000c21a")
	Line         = ui.Hex("#0000c22b")
	LineSoft     = ui.Hex("#0000c21c")
	LineStrong   = ui.Hex("#0000c275")

	// Accent (the capsule's fill) and its ink (text on top of it).
	Accent    = ui.Hex("#0000c2")
	AccentInk = ui.Hex("#f2f2f2")

	// Semantic colors.
	Error   = ui.Hex("#b52249")
	Success = ui.Hex("#08775f")
)
