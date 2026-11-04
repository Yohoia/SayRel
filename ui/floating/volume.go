package floating

import "math"

// ModeVolume ports Typeless Pf: -50dB floor, sensitivity 2, attack .5,
// decay .1, sampled every 30ms after the recorder has settled for 100ms.
func ModeVolume(previous, rms float32) float32 {
	db := math.Inf(-1)
	if rms > 0 {
		db = 20 * math.Log10(float64(rms))
	}
	target := float32(min(1, max(0, (max(-50, db)+50)/50)*2))
	alpha := float32(.1)
	if target > previous {
		alpha = .5
	}
	v := previous + (target-previous)*alpha
	if v < .001 {
		return 0
	}
	return v
}
