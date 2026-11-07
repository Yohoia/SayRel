package floating

import "time"

// IssueKind mirrors the RecordingIssue discriminated union from
// src/shared/recordingFeedback.ts.
type IssueKind string

const (
	IssueProviderSetup IssueKind = "provider-setup"
	IssueMicrophone    IssueKind = "microphone"
	IssueRefinement    IssueKind = "refinement"
	IssueProcessing    IssueKind = "processing"
	// IssueNoSpeech is Typeless RECOVERABLE_NO_SPEECH_DETECTED.
	IssueNoSpeech          IssueKind = "no-speech"
	IssueTranslationTarget IssueKind = "translation-target"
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
	// MicrophoneUnavailable is ho()'s permission:diagnose-microphone result:
	// true for systemPermissionGrantedButDeviceUnavailable or
	// systemPermissionRestricted.
	MicrophoneUnavailable bool
}

// AlertType is the Typeless alert `type`; it picks the Qt type icon.
type AlertType string

const (
	AlertError   AlertType = "error"
	AlertInfo    AlertType = "info"
	AlertWarning AlertType = "warning"
)

// IssueContent is the Typeless alert data (_0x231bd0 in DOsqn1Op.js) the bar
// renders for an issue. Action is the footer xe/na button label.
type IssueContent struct {
	Type        AlertType
	Title       string
	Description string
	Action      string
	// Closable shows the title-row close icon (alert.closable).
	Closable bool
	// BrandFooter is na(): the button capped at 180px with the lockup at its
	// right.
	BrandFooter bool
	// Duration is alert.duration; the alert closes and the bar idles after it.
	Duration time.Duration
}

// Durations from DOsqn1Op.js: kt.MEDIUM, `it` (24h) and 0x270f * 1000.
const (
	alertMedium     = 5 * time.Second
	alertPersistent = 24 * time.Hour
	alertPermission = 9999 * time.Second
)

// AlertContent maps each issue to the Typeless alert that handles it:
//
//   - no-speech → so() (handleRecoverableError, RECOVERABLE_NO_SPEECH_DETECTED)
//   - microphone → ho() (FATAL_MICROPHONE_PERMISSION_REQUIRED). Like ho() it
//     reads the permission state: granted/restricted shows the closable
//     "Microphone unavailable" variant with Get help, otherwise the
//     non-closable permission variant with Open System Settings.
//   - processing → Qs() (handleFatalError default), with the error text as
//     its description.
//   - provider-setup → Qs() as well. Typeless has no local provider setup; the
//     Qs() card carries SayRel's provider guidance and opens Providers.
//   - refinement → Qs() with the refinement-fallback text; Retry re-runs
//     refinement.
func AlertContent(issue Issue) IssueContent {
	switch issue.Kind {
	case IssueTranslationTarget:
		// DOsqn1Op.js wo(): info, 3 seconds, open translation settings.
		return IssueContent{
			Type: AlertInfo, Title: "No target language selected",
			Description: "Select a target language in Settings to enable translation.",
			Action:      "Open System Settings", Duration: 3 * time.Second,
		}
	case IssueNoSpeech:
		return IssueContent{
			Type:        AlertError,
			Title:       "Couldn't access your microphone",
			Description: "Please check if your microphone is muted or try a different microphone.",
			Action:      "Open System Settings",
			Closable:    true,
			Duration:    alertMedium,
		}
	case IssueMicrophone:
		if issue.MicrophoneUnavailable {
			return IssueContent{
				Type:        AlertError,
				Title:       "Microphone unavailable",
				Description: "SayRel can't access your microphone. Another app may be using it, or access may be blocked by a system or security setting.",
				Action:      "Get help",
				Closable:    true,
				BrandFooter: true,
				Duration:    alertPermission,
			}
		}
		return IssueContent{
			Type:        AlertError,
			Title:       "Microphone permission required",
			Description: "SayRel needs microphone access to work. Click here to re-enable it in System Settings.",
			Action:      "Open System Settings",
			BrandFooter: true,
			Duration:    alertPermission,
		}
	case IssueProviderSetup:
		description := "Add a transcription provider and choose its default model to turn your voice into text."
		if issue.Service != IssueServiceTranscription {
			description = "Choose a default writing model to translate your speech or answer questions."
		}
		return IssueContent{
			Type: AlertError, Title: "Something went wrong", Description: description,
			Action: "Open Providers", Closable: true, Duration: alertPersistent,
		}
	default: // processing, refinement
		description := issue.Message
		if description == "" {
			description = "Couldn't finish writing. Click Retry to continue."
		}
		return IssueContent{
			Type: AlertError, Title: "Something went wrong", Description: description,
			Action: "Retry", Closable: true, Duration: alertPersistent,
		}
	}
}

// NoSpeechAlertDuration is so()'s duration 0x1388 (kt.MEDIUM).
const NoSpeechAlertDuration = alertMedium
