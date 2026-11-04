package floating

import (
	"math"
	"math/rand"
	"time"
)

// Waveform ports src/renderer/floating-bar/Waveform.tsx. The native layer
// feeds it the AnalyserNode-equivalent smoothed byte average over FFT bins
// 14..140 (fftSize 2048, smoothingTimeConstant 0.7); Tick advances one
// animation frame and returns the current bar heights in DIP.
type Waveform struct {
	count int
	rng   *rand.Rand

	values         []waveBar
	buffer         []float64
	impulses       []waveImpulse
	timers         []waveTimer
	noiseFloor     float64
	smoothedHeight float64
	lastSample     time.Time
}

type waveBar struct {
	volume    float64
	age       int
	recording bool
}

type waveImpulse struct {
	volume    float64
	timestamp time.Time
}

type waveTimer struct {
	index  int
	due    time.Time
	volume float64
}

// NewWaveform mirrors the Waveform component's bar count: the original derives
// it from floor((width + gap) / (barWidth + gap)).
func NewWaveform(width, barWidth, gap float32) *Waveform {
	count := int(math.Max(1, math.Floor(float64((width+gap)/(barWidth+gap)))))
	w := &Waveform{
		count:  count,
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
		values: make([]waveBar, count),
	}
	for i := range w.values {
		w.values[i] = idleWaveBar()
	}
	return w
}

func idleWaveBar() waveBar { return waveBar{volume: 2, age: 0, recording: false} }

// Bars returns the current heights without advancing time.
func (w *Waveform) Bars() []float32 {
	out := make([]float32, w.count)
	for i := range w.values {
		out[i] = float32(w.values[i].volume)
	}
	return out
}

// Tick advances one animation frame. rawBand is the smoothed byte average
// (0..255) over the AnalyserNode bins 14..140.
func (w *Waveform) Tick(now time.Time, rawBand float64) []float32 {
	w.buffer = append(w.buffer, rawBand)
	if len(w.buffer) > 3 {
		w.buffer = w.buffer[len(w.buffer)-3:]
	}
	sum := 0.0
	for _, v := range w.buffer {
		sum += v
	}
	mean := sum / float64(maxInt(1, len(w.buffer))) / 255.0

	if w.lastSample.IsZero() || now.Sub(w.lastSample) >= 50*time.Millisecond {
		w.lastSample = now
		w.sample(now, mean)
	}

	for len(w.impulses) > 0 && now.Sub(w.impulses[0].timestamp) >= 80*time.Millisecond {
		w.spread(w.impulses[0], now)
		w.impulses = w.impulses[1:]
	}

	for i := 0; i < len(w.timers); {
		tm := w.timers[i]
		if !now.Before(tm.due) {
			blend := w.random(0.65, 0.75)
			cur := w.values[tm.index].volume
			next := math.Max(tm.volume, math.Round(cur*(1-blend)+tm.volume*blend))
			w.values[tm.index] = waveBar{
				volume:    next,
				age:       int(math.Floor(w.rng.Float64() * 2)),
				recording: true,
			}
			w.timers = append(w.timers[:i], w.timers[i+1:]...)
		} else {
			i++
		}
	}

	w.decay()

	out := make([]float32, w.count)
	for i := range w.values {
		out[i] = float32(w.values[i].volume)
	}
	return out
}

// sample mirrors the 50 ms block: noise floor tracking, the piecewise enhanced
// response and impulse generation.
func (w *Waveform) sample(now time.Time, mean float64) {
	follow := 0.06
	if mean <= w.noiseFloor+0.01 {
		follow = 0.06
	} else {
		follow = 0.002
	}
	w.noiseFloor = clampF(w.noiseFloor*(1-follow)+mean*follow, 0, 0.35)
	volume := math.Max(0, mean-w.noiseFloor-0.006)

	var enhanced float64
	switch {
	case volume < 0.03:
		enhanced = 0.12 + volume/0.03*0.18 + w.random(0, 0.03)
	case volume < 0.1:
		enhanced = clampF(0.36+(volume-0.03)/0.07*0.42+w.random(-0.1, 0.1), 0.31, 0.79)
	default:
		voice := (volume - 0.1) / 0.9
		response := clampF(math.Pow(voice, 0.25)+w.random(-1, 1)*math.Max(0.15, 0.25*voice), 0, 1)
		if voice > 0.4 {
			response = math.Min(1, response*(1.4+w.random(-0.2, 0.2)))
		}
		enhanced = clampF(0.55+0.4*response+w.random(-0.1, 0.1), 0.45, 1)
	}
	enhanced = clampF(enhanced, 0.12, 1)
	w.smoothedHeight = w.smoothedHeight*0.15 + math.Max(2, math.Min(18, 2+math.Round(16*enhanced)))*0.85

	if volume > math.Max(0.03*0.5, 0.1*0.7) && w.rng.Float64() < math.Min(0.8, volume*2) {
		v := math.Round(math.Round(w.smoothedHeight) * w.random(0.9, 1.1))
		w.impulses = append(w.impulses, waveImpulse{volume: clampF(v, 2, 20), timestamp: now})
	}
}

// spread mirrors the impulse spread: the centre bar updates immediately and
// each side bar is scheduled with the original distance-scaled delay.
func (w *Waveform) spread(impulse waveImpulse, now time.Time) {
	centerOffset := int(math.Floor((w.rng.Float64() - 0.5) * math.Min(float64(w.count)*0.15, 3)))
	center := clampI(int(math.Floor(float64(w.count)/2))+centerOffset, 0, w.count-1)
	w.values[center] = waveBar{
		volume:    math.Round(impulse.volume * w.random(0.95, 1.05)),
		age:       0,
		recording: true,
	}

	left := center
	right := w.count - 1 - center
	maxDistance := maxInt(left, right)
	for distance := 1; distance <= maxDistance; distance++ {
		for _, direction := range []int{-1, 1} {
			index := center + direction*distance
			if index < 0 || index >= w.count {
				continue
			}
			extent := left
			if direction == 1 {
				extent = right
			}
			decay := math.Max(0.12, 1-float64(distance)/math.Max(float64(extent), 1)*(0.65+w.rng.Float64()*0.08))
			volume := math.Max(2, math.Round(impulse.volume*decay*w.random(0.9, 1.1)))
			delayMs := float64(distance)*80*(0.15+w.rng.Float64()*0.05) + w.rng.Float64()*15
			w.timers = append(w.timers, waveTimer{
				index:  index,
				due:    now.Add(time.Duration(delayMs * float64(time.Millisecond))),
				volume: volume,
			})
		}
	}
}

func (w *Waveform) decay() {
	center := int(math.Floor(float64(w.count) / 2))
	for i := range w.values {
		bar := w.values[i]
		if !bar.recording {
			continue
		}
		if w.rng.Float64() > 0.7 {
			bar.age++
		} else if w.rng.Float64() > 0.95 {
			bar.age += 2
		}
		position := 1 + math.Abs(float64(i-center))/float64(w.count)*0.3
		decay := math.Max(0.95, w.random(0.98, 0.995)/position)
		height := math.Max(2, math.Round(bar.volume*math.Pow(decay, float64(bar.age)/12)*w.random(0.95, 1.05)))
		if bar.age > 50+int(math.Floor(w.rng.Float64()*15)) || height <= 2 {
			w.values[i] = idleWaveBar()
		} else {
			w.values[i] = waveBar{volume: height, age: bar.age, recording: true}
		}
	}
}

func (w *Waveform) random(min, max float64) float64 {
	return min + w.rng.Float64()*(max-min)
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampI(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
