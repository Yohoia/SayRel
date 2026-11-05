// Package brand renders the SayRel logo assets exported from the Figma kit.
package brand

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

// Figma CrZuwIjtYIWFOeeLEws4Us: sidebar 7:186/187, answer 7:190/191,
// and the white 16px symbol 7:51. Keep the exported geometry and colors.
//
//go:embed assets/*.svg
var assets embed.FS

var (
	sidebarLight = load("sidebar-light.svg")
	sidebarDark  = load("sidebar-dark.svg")
	answerLight  = load("answer-light.svg")
	answerDark   = load("answer-dark.svg")
	symbolWhite  = load("symbol-white-16.svg")
)

func load(name string) *ui.SVG {
	data, err := assets.ReadFile("assets/" + name)
	if err != nil {
		panic(err)
	}
	return ui.MustParseSVG(data)
}

func render(c *ui.Context, light, dark *ui.SVG) ui.Element {
	image := light
	if c.Theme().Dark {
		image = dark
	}
	width, height := image.Size()
	return ui.Image(c, image).Size(width, height).Label("SayRel")
}

// Sidebar is the 109px lockup in the main window's navigation rail.
func Sidebar(c *ui.Context) ui.Element { return render(c, sidebarLight, sidebarDark) }

// Answer is the 91px lockup centered in the answer card's 20px header.
func Answer(c *ui.Context) ui.Element { return render(c, answerLight, answerDark) }

// Symbol is the white 16px mark used by the floating shortcut hint.
func Symbol(c *ui.Context) ui.Element { return render(c, symbolWhite, symbolWhite) }
