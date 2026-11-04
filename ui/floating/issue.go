package floating

// IssueKind mirrors the RecordingIssue discriminated union from
// src/shared/recordingFeedback.ts.
type IssueKind string

const (
	IssueProviderSetup IssueKind = "provider-setup"
	IssueMicrophone    IssueKind = "microphone"
	IssueRefinement    IssueKind = "refinement"
	IssueProcessing    IssueKind = "processing"
)

// IssueService mirrors the provider-setup `service` discriminator.
type IssueService string

const (
	IssueServiceTranscription IssueService = "transcription"
	IssueServiceRefinement    IssueService = "refinement"
)

// Issue mirrors RecordingIssue for the floating alert.
type Issue struct {
	Kind     IssueKind
	Service  IssueService
	Message  string
	CanRetry bool
}

// IssueContent is the alert copy and action label the original
// FloatingAlert.tsx derives from the issue kind.
type IssueContent struct {
	Title       string
	Description string
	Action      string
}

// AlertContent mirrors FloatingAlert.tsx's content selection exactly.
func AlertContent(issue Issue) IssueContent {
	switch issue.Kind {
	case IssueProviderSetup:
		if issue.Service == IssueServiceTranscription {
			return IssueContent{
				Title:       "Set up voice input",
				Description: "Add a transcription provider and choose its default model to turn your voice into text.",
				Action:      "Open Providers",
			}
		}
		return IssueContent{
			Title:       "Set up this voice mode",
			Description: "Choose a default writing model to translate your speech or answer questions.",
			Action:      "Open Providers",
		}
	case IssueMicrophone:
		return IssueContent{
			Title:       "Microphone unavailable",
			Description: issue.Message,
			Action:      "Check microphone",
		}
	case IssueRefinement:
		return IssueContent{
			Title:       "Original transcript used",
			Description: issue.Message,
			Action:      "Retry refinement",
		}
	default:
		action := "Record again"
		if issue.CanRetry {
			action = "Retry"
		}
		return IssueContent{
			Title:       "Could not finish your dictation",
			Description: issue.Message,
			Action:      action,
		}
	}
}

// RetainedText mirrors the processing + canRetry extra line.
const RetainedText = "Your recording is kept for retry."

// BusyActionText mirrors the busy primary button label.
const BusyActionText = "Opening…"

// CloseText mirrors the secondary action label.
const CloseText = "Close"
