package floating

import "testing"

func TestAlertContent(t *testing.T) {
	cases := []struct {
		name  string
		issue Issue
		want  IssueContent
	}{
		{
			name:  "transcription provider setup",
			issue: Issue{Kind: IssueProviderSetup, Service: IssueServiceTranscription},
			want: IssueContent{
				Title:       "Set up voice input",
				Description: "Add a transcription provider and choose its default model to turn your voice into text.",
				Action:      "Open Providers",
			},
		},
		{
			name:  "refinement provider setup",
			issue: Issue{Kind: IssueProviderSetup, Service: IssueServiceRefinement},
			want: IssueContent{
				Title:       "Set up this voice mode",
				Description: "Choose a default writing model to translate your speech or answer questions.",
				Action:      "Open Providers",
			},
		},
		{
			name:  "microphone",
			issue: Issue{Kind: IssueMicrophone, Message: "no mic"},
			want:  IssueContent{Title: "Microphone unavailable", Description: "no mic", Action: "Check microphone"},
		},
		{
			name:  "refinement",
			issue: Issue{Kind: IssueRefinement, Message: "used original", CanRetry: true},
			want:  IssueContent{Title: "Original transcript used", Description: "used original", Action: "Retry refinement"},
		},
		{
			name:  "processing retryable",
			issue: Issue{Kind: IssueProcessing, Message: "failed", CanRetry: true},
			want:  IssueContent{Title: "Could not finish your dictation", Description: "failed", Action: "Retry"},
		},
		{
			name:  "processing non-retryable",
			issue: Issue{Kind: IssueProcessing, Message: "failed"},
			want:  IssueContent{Title: "Could not finish your dictation", Description: "failed", Action: "Record again"},
		},
	}
	for _, tc := range cases {
		if got := AlertContent(tc.issue); got != tc.want {
			t.Errorf("%s: AlertContent(%+v) = %+v, want %+v", tc.name, tc.issue, got, tc.want)
		}
	}
}
