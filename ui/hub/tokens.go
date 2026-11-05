package hub

import "github.com/egoist/mygo/ui"

// Typeless 2.10.0 hub layout constants. Every value is read from the
// shipped renderer, Typeless/analysis/beautified/renderer/static/mjs/
// DgIickWL.mjs (line numbers below), or js/CIShNn6_.js; none is designed.
const (
	// Window: 1080×750 (08-渲染层全量提取.md §3.2), traffic lights (26,24).
	windowWidth  = 1080
	windowHeight = 750

	// titleBarHeight is the drag strip height A = 0x2c (js/CIShNn6_.js).
	titleBarHeight = 44

	// Sidebar drawer Vf1 (:161623): width Mf1 0xca + 8, paper padding
	// "8px 0 8px 8px", inner card radius 20, px 12, pb 8, pt = title bar.
	sidebarCardWidth = 202
	sidebarWidth     = sidebarCardWidth + 8
	sidebarRadius    = 20
	sidebarPadX      = 12

	// Nav item Zp (:160923): radius 8, inner padding 10, gap 10, 14/16
	// weight 400; list qp gap 2.
	navRadius  = 8
	navPad     = 10
	navGap     = 10
	navFont    = 14
	navListGap = 2

	// Bottom icon buttons Ba (:160983): 32×32, radius 6, icon 16.
	iconButtonSize   = 32
	iconButtonRadius = 6
	iconSize         = 16

	// Main pane wy1 (:174385): px CO = 24, min width 540, top inset
	// _y1 = 0x24 while online (A = 44 offline).
	contentPadX   = 24
	contentPadTop = 36
	// homeTitleNudge corrects mygo's line box, which puts a fixed line
	// height's extra space above the glyphs where CSS splits it; measured
	// against a Typeless 2.10.0 screenshot (title ink top 39 vs 48.5).
	homeTitleNudge  = -9.5
	contentMinWidth = 540
	// Home jO/ry1/fO/Jj1. Column widths use the original CSS clamps in
	// home.go, rather than freezing one viewport's computed dimensions.
	statsRailWidth      = 186
	statsRailPad        = 8
	shortcutPillSize    = 30
	bannerWidth         = 162
	bannerMinHeight     = 96
	bannerArrowSize     = 26
	viewAllButtonHeight = 32

	// Page title jM1 (:165214): Prompt 36/40 weight 500. The home page
	// title uses yM1 (:165233): Prompt 48/54 weight 500.
	pageTitleSize = 36
	pageTitleLine = 40
	homeTitleSize = 48
	homeTitleLine = 54

	// Settings modal vf1 (:160950): paper 940×652 max, radius 12, margin
	// 40; left menu lf1 202 wide, padding 20/12; right pane rf1 padding
	// 24/36 on background.topLayer; close button 24×24 at (12,12).
	modalWidth      = 940
	modalHeight     = 652
	modalRadius     = 12
	modalMenuWidth  = 202
	modalMenuPadY   = 20
	modalBodyPadY   = 24
	modalBodyPadX   = 36
	modalCloseSize  = 24
	modalCloseInset = 12

	// Settings page sf1 (:160666): section gap 40, title 24/32 weight 500.
	sectionGap     = 40
	modalTitleSize = 24
	modalTitleLine = 32

	// Section header Na (:160632): 16/24 weight 500 tertiary, 1px thin
	// border below, padding-bottom 16, margin-bottom 4, gap 8.
	sectionHeaderSize = 16
	sectionHeaderPadB = 16
	sectionHeaderMarB = 4

	// Setting row P5 (:87087): py 9, gap 8; title 14/20 weight 500
	// primary; description 14/20 weight 400 tertiary, 6 below the title.
	rowPadY     = 9
	rowGap      = 8
	rowTextSize = 14
	rowTextGap  = 6
)

// palette holds the Typeless business tokens for one appearance
// (js/DGFxDefo.js:29038-29287, summarised in 03-渲染层与设计规范.md §2.4).
type palette struct {
	textPrimary, textSecondary, textTertiary ui.Color

	backgroundMain, backgroundTopLayer, backgroundBottomLayer ui.Color

	fillContainerThin, fillHover, fillSelected ui.Color

	borderThin ui.Color
	scrim      ui.Color

	// Shortcut input So (DyuUATRn.js:1600-1660): border.alert,
	// border.thick.{default,hover,focusTough}, shadow.focus, error.main
	// (= error.default) and error.decorate1.tr.
	borderAlert, borderThick, borderThickHover, borderFocusTough ui.Color
	shadowFocus, errorMain, errorDecorateTr                      ui.Color

	// Translation targets Ho/pn/Wo: accent.default, text.disable,
	// fill.action.disable, error.decorate1.op and shadow.{secondary,
	// tertiary,quaternary} for the dropdown paper yt.
	accent, textDisable, fillAction, fillActionDisable, errorDecorateOp ui.Color
	shadowSecondary, shadowTertiary, shadowQuaternary                   ui.Color
}

func paletteFor(dark bool) palette {
	if dark {
		return palette{
			textPrimary:           ui.RGBA(242, 241, 240, 1),
			textSecondary:         ui.RGBA(242, 241, 240, 0.75),
			textTertiary:          ui.RGBA(242, 241, 240, 0.55),
			backgroundMain:        ui.Hex("#242121"),
			backgroundTopLayer:    ui.Hex("#3C3B3B"),
			backgroundBottomLayer: ui.Hex("#111111"),
			// Dark fill ZM and border JM (js/DGFxDefo.js:29081-29106).
			fillContainerThin: ui.RGBA(119, 119, 119, 0.15),
			fillHover:         ui.RGBA(119, 119, 119, 0.3),
			fillSelected:      ui.RGBA(119, 119, 119, 0.2),
			borderThin:        ui.RGBA(119, 119, 119, 0.15),
			scrim:             ui.RGBA(17, 17, 17, 0.45),
			borderAlert:       ui.RGBA(119, 119, 119, 0.25),
			borderThick:       ui.RGBA(242, 241, 240, 0.1),
			borderThickHover:  ui.RGBA(242, 241, 240, 0.2),
			borderFocusTough:  ui.RGBA(242, 241, 240, 1),
			shadowFocus:       ui.RGBA(242, 241, 240, 0.15),
			errorMain:         ui.RGBA(255, 82, 92, 1),
			errorDecorateTr:   ui.RGBA(255, 37, 67, 0.2),
			accent:            ui.RGBA(79, 123, 255, 1),
			textDisable:       ui.RGBA(242, 241, 240, 0.35),
			fillAction:        ui.RGBA(119, 119, 119, 0.4),
			fillActionDisable: ui.RGBA(119, 119, 119, 0.1),
			errorDecorateOp:   ui.RGBA(65, 0, 7, 1),
			shadowSecondary:   ui.RGBA(17, 17, 17, 0.25),
			shadowTertiary:    ui.RGBA(17, 17, 17, 0.2),
			shadowQuaternary:  ui.RGBA(17, 17, 17, 0.15),
		}
	}
	// Light text aL, background lL, fill cL, border uL
	// (js/DGFxDefo.js:29170-29227).
	return palette{
		textPrimary:           ui.RGBA(17, 17, 17, 1),
		textSecondary:         ui.RGBA(17, 17, 17, 0.75),
		textTertiary:          ui.RGBA(17, 17, 17, 0.55),
		backgroundMain:        ui.Hex("#FFFFFF"),
		backgroundTopLayer:    ui.Hex("#FFFFFF"),
		backgroundBottomLayer: ui.Hex("#F2F1F0"),
		fillContainerThin:     ui.RGBA(119, 119, 119, 0.05),
		fillHover:             ui.RGBA(119, 119, 119, 0.07),
		fillSelected:          ui.RGBA(119, 119, 119, 0.15),
		borderThin:            ui.RGBA(119, 119, 119, 0.07),
		scrim:                 ui.RGBA(17, 17, 17, 0.45),
		borderAlert:           ui.RGBA(119, 119, 119, 0.3),
		borderThick:           ui.RGBA(119, 119, 119, 0.15),
		borderThickHover:      ui.RGBA(119, 119, 119, 0.3),
		borderFocusTough:      ui.RGBA(17, 17, 17, 1),
		shadowFocus:           ui.RGBA(17, 17, 17, 0.15),
		errorMain:             ui.RGBA(236, 15, 56, 1),
		errorDecorateTr:       ui.RGBA(255, 37, 67, 0.1),
		accent:                ui.RGBA(31, 93, 242, 1),
		textDisable:           ui.RGBA(17, 17, 17, 0.35),
		fillAction:            ui.RGBA(119, 119, 119, 0.1),
		fillActionDisable:     ui.RGBA(119, 119, 119, 0.05),
		errorDecorateOp:       ui.RGBA(255, 237, 235, 1),
		shadowSecondary:       ui.RGBA(17, 17, 17, 0.15),
		shadowTertiary:        ui.RGBA(17, 17, 17, 0.1),
		shadowQuaternary:      ui.RGBA(17, 17, 17, 0.05),
	}
}
