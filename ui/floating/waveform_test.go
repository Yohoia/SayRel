package floating

import (
	"math/rand"
	"testing"
	"time"
)

func TestWaveformBarCount(t *testing.T) {
	w := NewWaveform(38, 2, 2)
	if w.count != 10 {
		t.Fatalf("count = %d, want 10", w.count)
	}
	bars := w.Bars()
	if len(bars) != 10 {
		t.Fatalf("bars length = %d, want 10", len(bars))
	}
	for i, v := range bars {
		if v != 2 {
			t.Fatalf("bar %d = %v, want idle height 2", i, v)
		}
	}
}

func TestWaveformIdleStaysFlat(t *testing.T) {
	w := NewWaveform(38, 2, 2)
	w.rng = rand.New(rand.NewSource(1))
	now := time.Unix(0, 0)
	for i := 0; i < 300; i++ {
		now = now.Add(16 * time.Millisecond)
		bars := w.Tick(now, 0)
		for j, v := range bars {
			if v != 2 {
				t.Fatalf("frame %d bar %d = %v, want 2", i, j, v)
			}
		}
	}
}

func TestWaveformRespondsToBand(t *testing.T) {
	w := NewWaveform(38, 2, 2)
	w.rng = rand.New(rand.NewSource(2))
	now := time.Unix(0, 0)
	var got []float32
	for i := 0; i < 600; i++ {
		now = now.Add(16 * time.Millisecond)
		got = w.Tick(now, 120)
	}

	peak := float32(0)
	for _, v := range got {
		if v < 2 || v > 20 {
			t.Fatalf("bar height %v out of range [2,20]", v)
		}
		if v > peak {
			peak = v
		}
	}
	if peak <= 2 {
		t.Fatalf("expected the waveform to animate for band 120, peak = %v", peak)
	}
}
