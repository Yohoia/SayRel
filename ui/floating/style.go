// Package floating renders the SayRel floating bar. Sizes, padding, opacity
// and the processing progress curve mirror
// src/renderer/floating-bar/App.tsx (computeStyle) and
// useProcessingAnimation.ts exactly.
package floating

// Status is one of the nine floating-bar states.
type Status string

const (
	StatusIdleHidden         Status = "idle-hidden"
	StatusHover              Status = "hover"
	StatusStartingMicrophone Status = "starting-microphone"
	StatusRecording          Status = "recording"
	StatusHandsFree          Status = "hands-free"
	StatusRecordingDictating Status = "recording-dictating"
	StatusHandsFreeDictating Status = "hands-free-dictating"
	StatusError              Status = "error"
	StatusLongPressing       Status = "long-pressing"
)

const (
	recordingWidth = 70
	handsFreeWidth = 116
	dictatingWidth = 82
	startingWidth  = 54
	idleWidth      = 40

	height         = 34
	startingHeight = 12
	idleHeight     = 6
	countdownExtra = 40

	radius = 99
)

// Metrics mirrors recordingBarAppearance plus computeStyle's per-state
// override of width, height, padding and opacity.
type Metrics struct {
	Width   float32
	Height  float32
	PadX    float32
	PadY    float32
	Opacity float32

	Starting  bool
	Refining  bool
	HandsFree bool
}

// MetricsFor returns the capsule geometry for a status. hasCountdown adds the
// original 40px countdown extension during recording and hands-free states.
func MetricsFor(status Status, hasCountdown bool) Metrics {
	m := Metrics{Height: height, PadX: 6, PadY: 4, Opacity: 1}

	switch status {
	case StatusIdleHidden, StatusLongPressing:
		m.Opacity = 0
		m.Width = idleWidth
		m.Height = idleHeight
		m.PadX = 0
		m.PadY = 0
		return m
	case StatusStartingMicrophone:
		m.Width = startingWidth
		m.Height = startingHeight
		m.Starting = true
		return m
	case StatusRecordingDictating:
		m.Width = dictatingWidth
		m.PadX = 4
		m.Refining = true
		return m
	case StatusHandsFreeDictating:
		m.Width = handsFreeWidth
		m.PadX = 6
		m.HandsFree = true
		m.Refining = true
		return m
	case StatusHandsFree:
		m.Width = handsFreeWidth
		m.PadX = 4
		m.HandsFree = true
		if hasCountdown {
			m.Width += countdownExtra
		}
		return m
	default:
		m.Width = recordingWidth
		if status == StatusRecording && hasCountdown {
			m.Width += countdownExtra
		}
		return m
	}
}

// processingKeyframes mirrors the original Thinking progress table: the
// meter reaches 80/90/95/97/98/99% at 1/2/3/4/5/10 seconds.
var processingKeyframes = [][2]float64{
	{0, 0}, {1, 80}, {2, 90}, {3, 95}, {4, 97}, {5, 98}, {10, 99},
}

// ProcessingProgress mirrors processingProgress: linear interpolation between
// the keyframes, clamped to 99.
func ProcessingProgress(seconds float64) float64 {
	for i := 0; i < len(processingKeyframes)-1; i++ {
		start, from := processingKeyframes[i][0], processingKeyframes[i][1]
		end, to := processingKeyframes[i+1][0], processingKeyframes[i+1][1]
		if seconds >= start && seconds < end {
			return from + (seconds-start)/(end-start)*(to-from)
		}
	}
	return 99
}
