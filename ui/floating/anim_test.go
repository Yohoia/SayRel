package floating

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestEaseBezierEndpointsAndMidpoint(t *testing.T) {
	if got := easeBezier(0.42, 0, 0.58, 1, 0); got != 0 {
		t.Fatalf("ease(0) = %v, want 0", got)
	}
	if got := easeBezier(0.42, 0, 0.58, 1, 1); got != 1 {
		t.Fatalf("ease(1) = %v, want 1", got)
	}
	if got := easeBezier(0.42, 0, 0.58, 1, 0.5); math.Abs(got-0.5) > 1e-6 {
		t.Fatalf("ease(0.5) = %v, want 0.5 (symmetric ease-in-out)", got)
	}
}

func TestEaseBezierMonotonic(t *testing.T) {
	prev := -1.0
	for i := 0; i <= 1000; i++ {
		x := float64(i) / 1000
		y := easeBezier(0, 0, 0.58, 1, x)
		if y < prev-1e-9 {
			t.Fatalf("ease-out not monotonic at x=%v: %v < %v", x, y, prev)
		}
		prev = y
	}
}

func TestLoadingSweepCenter(t *testing.T) {
	r := ui.Rect{X: 100, Y: 0, W: 54, H: 12}
	start := loadingSweepCenter(time.UnixMilli(0), r)
	if math.Abs(float64(start-(r.X-13.5))) > 1e-4 {
		t.Fatalf("start center = %v, want %v", start, r.X-13.5)
	}
	mid := loadingSweepCenter(time.UnixMilli(250), r)
	if math.Abs(float64(mid-(r.X+27))) > 1e-3 {
		t.Fatalf("midpoint center = %v, want %v", mid, r.X+27)
	}
}

func TestThinkingTravel(t *testing.T) {
	travel, total := thinkingTravel(60)
	if math.Abs(travel-1312.5) > 1e-6 {
		t.Fatalf("travel = %v, want 1312.5", travel)
	}
	if math.Abs(total-1612.5) > 1e-6 {
		t.Fatalf("total = %v, want 1612.5", total)
	}
}

func TestThinkingCenterBounds(t *testing.T) {
	const w = float32(60)
	if got := thinkingCenter(time.UnixMilli(0), w); math.Abs(float64(got+30)) > 1e-3 {
		t.Fatalf("center at t=0 = %v, want -30", got)
	}
	travel, total := thinkingTravel(w)
	// During the pause the band sits fully off the right edge.
	if got := thinkingCenter(time.UnixMilli(int64(travel)+50), w); math.Abs(float64(got-90)) > 1e-3 {
		t.Fatalf("center at travel end = %v, want 90", got)
	}
	// Halfway through the sweep the band is between its two ends.
	mid := thinkingCenter(time.UnixMilli(int64(travel/2)), w)
	if mid <= -30 || mid >= 90 {
		t.Fatalf("center mid-sweep = %v, want strictly between -30 and 90", mid)
	}
	_ = total
}
