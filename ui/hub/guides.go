package hub

import (
	"fmt"
	"strings"

	"github.com/yohoia/mygo-sayrel/internal/recording"
)

// GuideActions adapts SayRel's feature-tour IPC and complete-onboarding to
// native Go callbacks. nil target + blocked reserves a non-recording step.
type GuideActions struct {
	Scope             func(target *recording.PracticeTarget, blocked bool) error
	Start             func(recording.Mode)
	Finish            func()
	RequestMicrophone func()
	SaveOnboarding    func(step int, completed bool) error
}

type setupState struct {
	active bool
	step   int
	err    string
}
type guideState struct {
	feature                                                 string
	index, sequence                                         int
	target                                                  *recording.PracticeTarget
	phase                                                   recording.Phase
	err, issueService, text, answer, transcript, refinement string
	pressed, tested, capturing, focusInput, shortcutDialog  bool
	selectionStart, selectionEnd                            int
	ready, completed                                        bool
}

// Steps are copied from SayRel shared/featureTour.ts. Account, subscription
// and acquisition screens are outside this project's agreed scope.
var guideSteps = map[string][]string{
	"dictate":   {"intro", "shortcut", "example", "example", "example", "example", "done"},
	"translate": {"intro", "shortcut", "languages", "example", "done"},
	"ask":       {"intro", "shortcut", "example", "example", "example", "done"},
}

func (a *App) SetGuideActions(actions GuideActions) { a.guideActions = actions }

func (a *App) StartOnboarding(step int) {
	a.SuspendGuide()
	a.guide = guideState{sequence: a.guide.sequence}
	a.tourOpen = false
	a.setup = setupState{active: true, step: max(0, min(3, step))}
	a.ResumeGuide()
}

func (a *App) RefreshPermissions(microphone, accessibility bool) {
	a.settings.MicPermission, a.settings.Accessibility = microphone, accessibility
	a.savedSettings.MicPermission, a.savedSettings.Accessibility = microphone, accessibility
	a.invalidate()
}

func (a *App) setSetupStep(step int) {
	if a.guideActions.SaveOnboarding != nil {
		if err := a.guideActions.SaveOnboarding(step, false); err != nil {
			a.setup.err = err.Error()
			return
		}
	}
	a.SuspendGuide()
	a.setup.step, a.setup.err = step, ""
	a.guide.tested = false
	a.ResumeGuide()
}

func (a *App) completeSetup() {
	if a.guideActions.SaveOnboarding != nil {
		if err := a.guideActions.SaveOnboarding(a.setup.step, true); err != nil {
			a.setup.err = err.Error()
			return
		}
	}
	a.SuspendGuide()
	a.setup.active = false
	a.SetRoute(RouteHome)
	a.invalidate()
}

func (a *App) guideStep() string {
	steps := guideSteps[a.guide.feature]
	if a.guide.index < 0 || a.guide.index >= len(steps) {
		return ""
	}
	return steps[a.guide.index]
}

func (a *App) guideShortcutKey() string {
	if a.setup.active || a.guide.feature == "dictate" {
		return "dictate"
	}
	return a.guide.feature
}

func (a *App) guideShortcut() string {
	values := a.savedShortcutSlots(a.guideShortcutKey())
	if len(values) > 0 {
		return values[0]
	}
	return ""
}

func (a *App) beginTour(feature string) {
	if len(guideSteps[feature]) == 0 {
		return
	}
	if a.guideActions.Scope != nil {
		if err := a.guideActions.Scope(nil, true); err != nil {
			a.guide.err = err.Error()
			return
		}
	}
	a.SuspendGuide()
	a.guide = guideState{feature: feature, sequence: a.guide.sequence}
	a.tourOpen = true
	a.ResumeGuide()
}

func (a *App) setTourStep(index int) {
	a.SuspendGuide()
	a.guide.index = max(0, min(len(guideSteps[a.guide.feature])-1, index))
	a.guide.target = nil
	a.guide.err, a.guide.text, a.guide.answer, a.guide.transcript, a.guide.refinement = "", "", "", "", ""
	a.guide.tested, a.guide.completed = false, false
	a.guide.issueService = ""
	if a.guideStep() == "example" {
		a.guide.sequence++
		example := practiceExample(a.guide.feature, a.guideExampleIndex(), strings.HasPrefix(a.settings.Language, "zh"))
		target := recording.PracticeTarget{ID: fmt.Sprintf("%s-%d-%d", a.guide.feature, a.guide.index, a.guide.sequence), SelectedText: example.selected}
		switch a.guide.feature {
		case "dictate":
			target.Kind, target.Mode = "dictation", recording.ModeVoiceTranscript
			target.Destination = []string{"chat", "email", "notes", "tasks"}[a.guideExampleIndex()]
		case "translate":
			target.Kind, target.Mode = "translation", recording.ModeTranslation
		case "ask":
			target.Kind, target.Mode = "question", recording.ModeAskAnything
			if a.guideExampleIndex() == 0 {
				target.Kind = "rewrite"
			}
		}
		a.guide.target = &target
		a.guide.text = example.selected
		a.guide.selectionStart, a.guide.selectionEnd = 0, len([]rune(example.selected))
		a.guide.focusInput = true
	}
	a.ResumeGuide()
}

func (a *App) guideExampleIndex() int {
	index := 0
	for i := 0; i < a.guide.index; i++ {
		if guideSteps[a.guide.feature][i] == "example" {
			index++
		}
	}
	return index
}

func (a *App) exitTour() {
	a.SuspendGuide()
	a.guide.feature = ""
	a.guide.target = nil
	a.guide.err = ""
	a.invalidate()
}

// BlurGuide stops shortcut capture on blur while preserving the mounted
// practice's owner/target, as FeatureTour's shortcut effect does. Practice
// must keep routing into its own page even while another app has focus.
func (a *App) BlurGuide() {
	if a.guide.capturing && a.onCancelShortcutCapture != nil {
		a.onCancelShortcutCapture()
	}
	a.guide.capturing, a.guide.pressed = false, false
	if a.micTesting {
		a.toggleMicTest()
	}
}

// SuspendGuide releases the owner on close, hide or a step change. The
// scope adapter cancels an in-flight practice before changing the target.
func (a *App) SuspendGuide() {
	a.BlurGuide()
	a.guide.ready = false
	if a.guideActions.Scope != nil {
		_ = a.guideActions.Scope(nil, false)
	}
}

func (a *App) ResumeGuide() {
	defer a.invalidate()
	if !a.setup.active && (!a.tourOpen || a.guide.feature == "") {
		return
	}
	if a.guideActions.Scope != nil {
		target := a.guide.target
		if a.setup.active {
			target = nil
		}
		a.guide.ready = false
		if err := a.guideActions.Scope(target, target == nil); err != nil {
			a.guide.err = err.Error()
			return
		}
		a.guide.ready = target != nil
	}
	trial := a.setup.active && a.setup.step == 2 || !a.setup.active && a.guideStep() == "shortcut"
	if trial && !a.guide.shortcutDialog && !a.guide.capturing {
		a.guide.capturing = true
		if a.onStartShortcutCapture != nil {
			a.onStartShortcutCapture()
		}
	}
	if a.setup.active && a.setup.step == 1 && a.settings.MicPermission && !a.micTesting {
		a.toggleMicTest()
	}
	a.invalidate()
}

func (a *App) GuideShortcutPressing(combination string) bool {
	if !a.guide.capturing || a.editingShortcut() {
		return false
	}
	a.guide.pressed = combination != "" && shortcutIdentity(combination) == shortcutIdentity(a.guideShortcut())
	if a.guide.pressed {
		a.guide.tested = true
	}
	a.invalidate()
	return true
}

func (a *App) SetGuideRecordingState(state recording.State) {
	a.guide.phase = state.Phase
	if a.guide.target != nil && state.Context.Mode == a.guide.target.Mode {
		if state.Phase == recording.PhaseStarting || state.Phase == recording.PhaseRecording {
			a.guide.completed = false
		}
		if state.Phase == recording.PhaseError {
			a.guide.err = state.Context.Error
			if state.Context.Issue != nil {
				a.guide.issueService = string(state.Context.Issue.Service)
			}
		} else {
			a.guide.err = ""
			a.guide.issueService = ""
		}
	}
	a.invalidate()
}

func (a *App) AcceptPracticeResult(result *recording.Result) {
	if result == nil || result.Practice == nil || result.Practice.OwnerID != 1 || a.guide.target == nil || result.Practice.Target.ID != a.guide.target.ID {
		return
	}
	a.guide.transcript, a.guide.refinement = result.Transcript, result.RefinementKind
	a.guide.completed = a.guide.feature != "dictate" || result.RefinementKind == "completed"
	switch a.guide.target.Kind {
	case "question":
		a.guide.answer = result.Refined
	case "rewrite":
		runes := []rune(a.guide.text)
		start, end := min(a.guide.selectionStart, len(runes)), min(a.guide.selectionEnd, len(runes))
		a.guide.text = string(runes[:start]) + result.Refined + string(runes[end:])
	default:
		a.guide.text = result.Refined
	}
	a.invalidate()
}

func (a *App) StopMicrophonePreview() {
	if a.micTesting {
		a.toggleMicTest()
	}
}
