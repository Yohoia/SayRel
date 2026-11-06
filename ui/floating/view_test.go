package floating

import "testing"

func TestNormalizeTranscript(t *testing.T) {
	cases := map[string]string{
		"你好\n世界":     "你好 世界",
		"a \n b":     "a b",
		"a\n\nb":     "a b",
		"plain text": "plain text",
		"hello\n":    "hello ",
		"\nhello":    " hello",
	}
	for in, want := range cases {
		if got := normalizeTranscript(in); got != want {
			t.Errorf("normalizeTranscript(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestShowTranscriptGating(t *testing.T) {
	cases := []struct {
		partial string
		status  Status
		want    bool
	}{
		{" 你好 ", StatusRecording, true},
		{" 你好 ", StatusHandsFree, true},
		{" 你好 ", StatusRecordingDictating, true},
		{"   ", StatusRecording, false},
		{"", StatusRecording, false},
		{" 你好 ", StatusHover, false},
		{" 你好 ", StatusError, false},
		{" 你好 ", StatusIdleHidden, false},
	}
	for _, tc := range cases {
		bar := &Bar{Partial: tc.partial, Status: tc.status, ShowLiveTranscript: true}
		if got := bar.showTranscript(); got != tc.want {
			t.Errorf("showTranscript(partial=%q status=%q) = %v, want %v", tc.partial, tc.status, got, tc.want)
		}
	}
}
