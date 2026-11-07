package recording

import "testing"

type learningLifecycleHandler struct {
	fakeHandler
	stops int
}

func (h *learningLifecycleHandler) StopLearningTracking() { h.stops++ }

func TestRecordingStopsEditTrackingAtSessionBoundaries(t *testing.T) {
	h := &learningLifecycleHandler{}
	m := New(h, Options{})
	if m.Start(ModeVoiceTranscript, true) == "" || h.stops != 1 {
		t.Fatal("new recording did not stop the old edit tracker")
	}
	m.Cancel()
	if h.stops != 2 {
		t.Fatal("cancel did not stop edit tracking")
	}
	m.SetDisabled(true)
	if h.stops != 3 {
		t.Fatal("disable did not stop edit tracking")
	}
	m.SetDisabled(false)
	if err := m.BlockPractice(1); err != nil || h.stops != 4 {
		t.Fatal("entering a guide did not stop external edit tracking", err)
	}
}
