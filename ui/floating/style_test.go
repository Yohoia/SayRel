package floating

import "testing"

func TestMetricsForStates(t *testing.T) {
	cases := []struct {
		status        Status
		countdown     bool
		width, height float32
		padX, padY    float32
		opacity       float32
		starting      bool
		refining      bool
		handsFree     bool
	}{
		{StatusIdleHidden, false, 40, 6, 0, 0, 0, false, false, false},
		{StatusLongPressing, false, 40, 6, 0, 0, 0, false, false, false},
		{StatusHover, false, 70, 34, 6, 4, 1, false, false, false},
		{StatusError, false, 70, 34, 6, 4, 1, false, false, false},
		{StatusRecording, false, 70, 34, 6, 4, 1, false, false, false},
		{StatusRecording, true, 110, 34, 6, 4, 1, false, false, false},
		{StatusStartingMicrophone, false, 54, 12, 6, 4, 1, true, false, false},
		{StatusHandsFree, false, 116, 34, 4, 4, 1, false, false, true},
		{StatusHandsFree, true, 156, 34, 4, 4, 1, false, false, true},
		{StatusRecordingDictating, false, 82, 34, 4, 4, 1, false, true, false},
		{StatusHandsFreeDictating, false, 116, 34, 6, 4, 1, false, true, true},
	}
	for _, tc := range cases {
		m := MetricsFor(tc.status, tc.countdown)
		if m.Width != tc.width || m.Height != tc.height || m.PadX != tc.padX || m.PadY != tc.padY ||
			m.Opacity != tc.opacity || m.Starting != tc.starting || m.Refining != tc.refining || m.HandsFree != tc.handsFree {
			t.Errorf("MetricsFor(%q, countdown=%v) = %+v", tc.status, tc.countdown, m)
		}
	}
}

func TestProcessingProgress(t *testing.T) {
	cases := []struct {
		seconds float64
		want    float64
	}{
		{0, 0}, {0.5, 40}, {1, 80}, {1.5, 85}, {2, 90}, {3, 95}, {4, 97}, {5, 98}, {10, 99}, {30, 99},
	}
	for _, tc := range cases {
		if got := ProcessingProgress(tc.seconds); got != tc.want {
			t.Errorf("ProcessingProgress(%v) = %v, want %v", tc.seconds, got, tc.want)
		}
	}
}
