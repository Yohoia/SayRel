// Package hub renders the main window: a sidebar-navigated set of pages for
// dashboard, providers, history, dictionary, settings and about. Its palette
// follows Typeless: a warm neutral action color (#1D1A1A light / #F2F1F0
// dark), an accent blue (#1F5DF2) for focus and selection, and #777-based
// fills/borders.
package hub

import "github.com/egoist/mygo/ui"

// Typeless palette values, from Typeless 2.10.0's MUI theme factory
// (js/DGFxDefo.js). primaryAction is the warm brand neutral; the blue accent
// is used only for focus/selection so the main controls stay in the
// black/white system that gives Typeless its look.
var (
	actionLight       = ui.Hex("#1D1A1A")
	actionLightHover  = ui.Hex("#3C3B3B")
	actionLightPress  = ui.Hex("#111111")
	actionDark        = ui.Hex("#F2F1F0")
	actionDarkHover   = ui.Hex("#E3E2E2")
	actionDarkPress   = ui.Hex("#C7C6C6")
	accentLight       = ui.Hex("#1F5DF2")
	accentDark        = ui.Hex("#4F7BFF")
	windowDark        = ui.Hex("#242121")
	windowSurfaceDark = ui.Hex("#2E2B2B")
	sidebarLight      = ui.Hex("#F2F1F0")
	sidebarDark       = ui.Hex("#111111")
)

// sidebarBackground returns Typeless's background.bottomLayer color for the
// navigation rail: warm off-white in light mode and near-black in dark mode.
func sidebarBackground(dark bool) ui.Color {
	if dark {
		return sidebarDark
	}
	return sidebarLight
}

// Theme returns the Typeless-styled theme for a light or dark appearance.
// It starts from mygo's light/dark defaults and overrides the colors, so
// spacing, radii and font metrics stay consistent with the toolkit.
func Theme(dark bool) *ui.Theme {
	t := ui.LightTheme()
	if dark {
		t = ui.DarkTheme()
	}
	if dark {
		t.Background = windowDark
		t.Surface = windowSurfaceDark
		t.SurfaceHover = ui.Hex("#3C3B3B")
		t.SurfacePressed = ui.Hex("#454141")
		t.Border = ui.Hex("#3F3A3A")
		t.Text = actionDark
		t.TextMuted = ui.Hex("#8F8C8B")
		t.Accent = actionDark
		t.AccentHover = actionDarkHover
		t.AccentPressed = actionDarkPress
		t.AccentText = ui.Hex("#111111")
		t.Danger = ui.Hex("#FF5262")
		t.Warning = ui.Hex("#FF5B00")
		t.Success = ui.Hex("#00957C")
		t.Selection = ui.RGBA(79, 123, 255, 0.35)
		t.Focus = accentDark
		t.Scrollbar = ui.RGBA(242, 241, 240, 0.35)
		t.Radius = 8
		t.FontSize = 14
	} else {
		t.Background = ui.Hex("#FFFFFF")
		t.Surface = ui.Hex("#F2F1F0")
		t.SurfaceHover = ui.Hex("#E7E6E5")
		t.SurfacePressed = ui.Hex("#DBDAD9")
		t.Border = ui.Hex("#E3E2E1")
		t.Text = ui.Hex("#111111")
		t.TextMuted = ui.Hex("#777777")
		t.Accent = actionLight
		t.AccentHover = actionLightHover
		t.AccentPressed = actionLightPress
		t.AccentText = ui.Hex("#FFFFFF")
		t.Danger = ui.Hex("#EC0F38")
		t.Warning = ui.Hex("#EA4D00")
		t.Success = ui.Hex("#008770")
		t.Selection = ui.RGBA(31, 93, 242, 0.20)
		t.Focus = accentLight
		t.Scrollbar = ui.RGBA(17, 17, 17, 0.32)
		t.Radius = 8
		t.FontSize = 14
	}
	return t
}
