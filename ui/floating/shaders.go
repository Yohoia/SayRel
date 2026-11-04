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

// Typeless's clipped 116×32 mode glow (blur 7px). The larger
// indicator uses Zr's volume-reactive mountain instead of a static tint.
var modeGlow = shader.MustCompile(`
package main
var Origin vec2
var Size vec2
var Color vec4
var Volume float
var Indicator float
func Fragment(dst vec4, pos vec2) vec4 {
 q := (pos-Origin)/Size
 a := 0.0
 if Indicator > 0.5 {
  // Zr path: x 2..50, y 100..(95-volume*75), mirrored.
  v := clamp(Volume,0.0,1.0)
  x := 50.0-abs(q.x*100.0-50.0)
  dx := 48.0*(0.2+v*0.6)
  bend := 48.0*(0.6-v*0.55)
  lo := 0.0
  hi := 1.0
  for i:=0;i<12;i++ {
   t := (lo+hi)/2.0
   u := 1.0-t
   bx := u*u*u*2.0+3.0*u*u*t*(2.0+dx)+3.0*u*t*t*(50.0-bend)+t*t*t*50.0
   if bx<x {lo=t} else {hi=t}
  }
  t := (lo+hi)/2.0
  u := 1.0-t
  peak := 95.0-v*75.0
  ridge := (u*u*u*100.0+3.0*u*u*t*100.0+3.0*u*t*t*peak+t*t*t*peak)/100.0
  // Gaussian edge falloff adapts the source's blur(7px).
  edge := (q.y-ridge)*Size.y
  // Approximate the Gaussian-blurred SVG mask, including the source's
  // 60%-to-100% mirrored gradient rather than a solid color below it.
  a = (1.0/(1.0+exp(-edge/4.95)))*(0.6+0.4*clamp(2.0*min(q.x,1.0-q.x)+q.y-1.0,0.0,1.0))

 } else {
  d := vec2((pos.x-Origin.x-Size.x/2.0)/58.0,(pos.y-Origin.y+9.0)/16.0)
  a = exp(-dot(d,d)*1.8)*0.9
 }
 return vec4(Color.rgb*Color.a*a,Color.a*a)
}
`)

func drawModeGlow(p *ui.Painter, r ui.Rect, mode string, volume float32, indicator bool) {
	color := ui.RGBA(0, 163, 137, 1)
	if mode == "translation" {
		color = ui.RGBA(52, 107, 255, 1)
	}
	flag := float32(0)
	radius := r.H / 2
	if indicator {
		flag = 1
		radius = 8
	}
	p.Clip(r, radius, func() {
		// Fragment's pos is rectangle-local, not window-local. Passing r.X/Y
		// shifted the entire glow off the visible indicator.
		modeGlow.Draw(p, r, shader.Options{Uniforms: map[string]any{"Origin": []float32{0, 0}, "Size": []float32{r.W, r.H}, "Color": color, "Volume": volume, "Indicator": flag}})
	})
}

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
