package floating

import "github.com/egoist/mygo/ui"

// Typeless floating-bar palette, extracted verbatim from the Typeless 2.10.0
// floating-bar renderer bundle (Status page). The original SayRel floating
// bar inherits the app's "Hermes blue" CSS variables, while Typeless paints
// the voice capsule with an opaque near-black fill and white text/icons.
// These values replace the app theme only inside ui/floating so the rest of
// the app keeps SayRel's palette.
var (
	// Capsule (voice recording control).
	capsuleBackground           = ui.RGBA(0, 0, 0, 1)
	capsuleBackgroundStarting   = ui.RGBA(0, 0, 0, 0.5)
	capsuleBackgroundTransition = ui.RGBA(0, 0, 0, 0.6)
	capsuleBorder               = ui.RGBA(255, 255, 255, 0.32)

	// Waveform bars are white while the device is recording.
	waveformBarActive = ui.RGBA(255, 255, 255, 1)

	// Status dots shown on hover and error.
	statusDot = ui.Hex("#808080")

	// Countdown text.
	countdownText = ui.Hex("#ffffff")

	// Hands-free cancel / finish actions.
	cancelActionBackground = ui.RGBA(66, 66, 66, 1)
	cancelActionForeground = ui.Hex("#ffffff")
	finishActionBackground = ui.Hex("#ffffff")
	finishActionForeground = ui.RGBA(0, 0, 0, 0.87)

	// Refining progress fill.
	progressFill = ui.RGBA(242, 241, 240, 0.25)

	// Starting-microphone sweep disc.
	startingGlowColor = ui.RGBA(242, 241, 240, 0.25)

	// "Thinking" shimmer: dim base, and the composite band color.
	thinkingBase = ui.RGBA(242, 241, 240, 0.5)
	thinkingBand = ui.RGBA(242, 241, 240, 0.65)

	// Hover tooltip.
	tooltipBackground = ui.RGBA(29, 26, 26, 1)
	tooltipForeground = ui.RGBA(242, 241, 240, 1)

	// Floating alert.
	alertBackground          = ui.RGBA(29, 26, 26, 1)
	alertBorder              = ui.RGBA(119, 119, 119, 0.30)
	alertTitle               = ui.Hex("#ffffff")
	alertDescription         = ui.Hex("#c9c9c9")
	alertClose               = ui.Hex("#8f8f8f")
	alertPrimaryBackground   = ui.Hex("#ffffff")
	alertPrimaryForeground   = ui.RGBA(0, 0, 0, 0.87)
	alertSecondaryForeground = ui.Hex("#ffffff")

	// Long-press bubble (SayRel keeps this surface; restyled for Typeless).
	longPressBackground = ui.RGBA(29, 26, 26, 1)
	longPressForeground = ui.RGBA(242, 241, 240, 1)

	// Live transcript text (restyled for the dark floating bar).
	transcriptForeground = ui.RGBA(242, 241, 240, 1)

	// Alert type icons.
	infoIcon    = ui.Hex("#658aff")
	errorIcon   = ui.Hex("#ea4d00")
	successIcon = ui.Hex("#008635")
	warningIcon = ui.Hex("#ff9e6c")
)
