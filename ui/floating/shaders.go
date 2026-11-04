package floating

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// startingGlow paints the blurred disc used while the microphone spins up:
// a 27px circle at accent-ink 25% with a Gaussian-style 10px blur falloff.
// It mirrors shimmerOverlayStyle: color-mix(accent-ink 25%, transparent),
// border-radius 50% and filter: blur(10px).
var startingGlow = shader.MustCompile(`
package main

var Center vec2
var Radius float
var Sigma float
var Color vec4

func Fragment(dst vec4, pos vec2) vec4 {
	d := distance(pos, Center)
	e := d - Radius
	if e < 0.0 {
		e = 0.0
	}
	a := exp(-(e*e)/(2.0*Sigma*Sigma))
	return vec4(Color.rgb*Color.a*a, Color.a*a)
}
`)

// thinkingShine paints the "Thinking" label: a dim base color with a
// trapezoid highlight band sweeping across it, matching ShimmerText's
// linear-gradient stops (transparent at +-shimmerWidth/2, high at
// +-shimmerWidth/6).
var thinkingShine = shader.MustCompile(`
package main

var Base vec4
var Shine vec4
var Half float
var Flat float
var Center float

func Fragment(dst vec4, pos vec2) vec4 {
	dx := abs(pos.x - Center)
	k := 0.0
	if dx <= Flat {
		k = 1.0
	} else {
		if dx <= Half {
			k = (Half - dx) / (Half - Flat)
		}
	}
	c := mix(Base, Shine, k)
	return vec4(c.rgb*c.a, c.a)
}
`)

// drawStartingGlow draws the blurred sweep inside the capsule's rounded clip.
func drawStartingGlow(p *ui.Painter, r ui.Rect, now time.Time) {
	cx := loadingSweepCenter(now, r)
	cy := r.Y + r.H/2
	startingGlow.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Center": []float32{cx, cy},
		"Radius": float32(13.5),
		"Sigma":  float32(5),
		"Color":  startingGlowColor,
	}})
}

// drawThinkingText measures and centers the label, then fills it with the
// sweep shader. Base is the dim text color and Shine the combined band
// color (dim over high), matching the original's two-layer compositing.
func drawThinkingText(p *ui.Painter, r ui.Rect, now time.Time) {
	textW, textH := p.MeasureText(0, ui.Span{Text: thinkingText, Size: thinkingSize})
	x := r.X + (r.W-textW)/2
	y := r.Y + (r.H-textH)/2
	box := ui.Rect{X: x, Y: y, W: textW, H: textH}
	center := thinkingCenter(now, textW)
	thinkingShine.Fill(p, box, shader.Options{Uniforms: map[string]any{
		"Base":   thinkingBase,
		"Shine":  thinkingBand,
		"Half":   thinkingShimmerHalf,
		"Flat":   thinkingShimmerFlat,
		"Center": center,
	}}, func() {
		p.Text(x, y, thinkingText, thinkingSize, ui.Color{R: 255, G: 255, B: 255, A: 255})
	})
}
