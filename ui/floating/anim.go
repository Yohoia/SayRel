package floating

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// The floating bar's CSS easing curves, ported exactly from the original.
var (
	// capsuleEase mirrors BASE_STYLE.transition:
	// cubic-bezier(0.05, 0.6, 0.4, 0.95).
	capsuleEase = ui.CubicBezier(0.05, 0.6, 0.4, 0.95)
	// alertEase mirrors base.css --ease:
	// cubic-bezier(.22,.61,.36,1), used by the alert and transcript.
	alertEase = ui.CubicBezier(0.22, 0.61, 0.36, 1)
)

// The two floating-bar animations both use CSS cubic-bezier timing
// functions. easeBezier evaluates one for a normalized progress x, matching
// the browser's `cubic-bezier(x1, y1, x2, y2)` interpolation.
func easeBezier(x1, y1, x2, y2, x float64) float64 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	t := solveBezierX(x1, x2, x)
	u := 1 - t
	return 3*u*u*t*y1 + 3*u*t*t*y2 + t*t*t
}

func solveBezierX(x1, x2, x float64) float64 {
	t := x
	for i := 0; i < 8; i++ {
		err := bezierX(x1, x2, t) - x
		if math.Abs(err) < 1e-6 {
			break
		}
		d := bezierXDeriv(x1, x2, t)
		if math.Abs(d) < 1e-12 {
			break
		}
		t -= err / d
	}
	return clampF(t, 0, 1)
}

func bezierX(x1, x2, t float64) float64 {
	u := 1 - t
	return 3*u*u*t*x1 + 3*u*t*t*x2 + t*t*t
}

func bezierXDeriv(x1, x2, t float64) float64 {
	u := 1 - t
	return 3*u*u*x1 + 6*u*t*(x2-x1) + 3*t*t*(1-x2)
}

// loadingMoveTiming mirrors @keyframes loadingMove: the blurred disc's left
// edge translates from -27px to 54px over 500ms with
// cubic-bezier(0.42, 0, 0.58, 1), looping forever.
func loadingMoveTiming(now time.Time) float64 {
	const durationMs = int64(500)
	t := float64(now.UnixMilli()%durationMs) / float64(durationMs)
	return easeBezier(0.42, 0, 0.58, 1, t)
}

// loadingSweepCenter returns the blurred disc's center x within the capsule
// rect r. The disc is 27px wide and its left edge sweeps -27px to 54px, so
// the center sweeps -13.5px to 67.5px relative to the capsule's left edge.
func loadingSweepCenter(now time.Time, r ui.Rect) float32 {
	return r.X - 13.5 + float32(loadingMoveTiming(now))*81
}

// Thinking shimmer: the original ShimmerText measures the label, then makes
// the highlight travel (width + shimmerWidth) pixels at `speed` px/s before
// pausing for waitMs. The band's center sweeps -50% to +150% of the text
// width, as the CSS background-position animation does.
const (
	thinkingText         = "Thinking"
	thinkingSize         = float32(14)
	thinkingShimmerWidth = float32(24) // len("Thinking") * 3
	thinkingSpeed        = float64(64) // len("Thinking") * 8
	thinkingWaitMs       = float64(300)
	thinkingShimmerHalf  = float32(12) // shimmerWidth / 2
	thinkingShimmerFlat  = float32(4)  // shimmerWidth / 6
)

// thinkingTravel returns the sweep duration and the full cycle duration in
// milliseconds for a label measured textW DIPs wide.
func thinkingTravel(textW float32) (travelMs, totalMs float64) {
	travelMs = float64(textW+thinkingShimmerWidth) / thinkingSpeed * 1000
	return travelMs, travelMs + thinkingWaitMs
}

// thinkingCenter returns the highlight band's center x within the text box,
// sweeping from -0.5*textW to 1.5*textW with CSS ease-out
// cubic-bezier(0, 0, 0.58, 1), then holding off-screen for the pause.
func thinkingCenter(now time.Time, textW float32) float32 {
	travelMs, totalMs := thinkingTravel(textW)
	elapsed := math.Mod(float64(now.UnixMilli()), totalMs)
	if elapsed >= travelMs {
		return 1.5 * textW
	}
	t := easeBezier(0, 0, 0.58, 1, elapsed/travelMs)
	return -0.5*textW + float32(t)*2*textW
}
