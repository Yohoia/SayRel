package recording

import (
	"errors"
	"unicode/utf16"
)

// PracticeTarget and its ownership/scope mirror SayRel shared/featureTour.ts
// and recordingMachine.ts. A blocked scope prevents normal dictation while
// the user is reading a guide or testing a shortcut.
type PracticeTarget struct {
	ID, Kind, Destination, SelectedText string
	Mode                                Mode
}

type OwnedPracticeTarget struct {
	OwnerID int
	Target  PracticeTarget
}

func (t PracticeTarget) Validate() error {
	valid := t.ID != ""
	switch t.Kind {
	case "dictation":
		valid = valid && t.Mode == ModeVoiceTranscript && (t.Destination == "" || t.Destination == "chat" || t.Destination == "email" || t.Destination == "notes" || t.Destination == "tasks")
	case "translation":
		valid = valid && t.Mode == ModeTranslation
	case "rewrite", "question":
		valid = valid && t.Mode == ModeAskAnything && len(utf16.Encode([]rune(t.SelectedText))) <= 20000
	default:
		valid = false
	}
	if !valid {
		return errors.New("Invalid practice target")
	}
	return nil
}

func (m *Machine) BlockPractice(ownerID int) error { return m.setPractice(ownerID, nil, true) }

func (m *Machine) SetPracticeTarget(ownerID int, target *PracticeTarget) error {
	if target != nil {
		if err := target.Validate(); err != nil {
			return err
		}
	}
	return m.setPractice(ownerID, target, false)
}

func (m *Machine) setPractice(ownerID int, target *PracticeTarget, blocked bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ownerID <= 0 {
		return errors.New("Invalid practice owner")
	}
	if target == nil && !blocked && m.practiceOwner != ownerID {
		return nil
	}
	if m.practiceOwner != 0 && m.practiceOwner != ownerID {
		return errors.New("A practice is already open in another window")
	}
	if (target != nil || blocked) && m.session != nil && (m.session.Practice == nil || m.session.Practice.OwnerID != ownerID) {
		return errors.New("Finish the current recording first")
	}
	if target != nil || blocked {
		m.stopLearningTracking()
	}
	if m.session == nil && (m.refinementRetry != nil || m.retryInput != nil) {
		m.refinementRetry, m.retryInput = nil, nil
		m.state = idleState(m.state.Context.Mode)
	}
	if m.practiceTarget != nil && (target == nil || m.practiceTarget.ID != target.ID) {
		m.releaseSessionLocked()
		m.retryInput = nil
		m.state = idleState(m.state.Context.Mode)
	}
	m.practiceOwner, m.practiceTarget = ownerID, nil
	if target != nil {
		copy := *target
		m.practiceTarget = &copy
	}
	if target == nil && !blocked {
		m.practiceOwner = 0
	}
	return nil
}

func (m *Machine) PracticeTarget() *PracticeTarget {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.practiceTarget == nil {
		return nil
	}
	copy := *m.practiceTarget
	return &copy
}
