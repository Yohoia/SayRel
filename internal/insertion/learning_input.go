package insertion

import (
	"encoding/json"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

// Learning uses a separate retained-element contract. It permits missing caret
// data and 20,000 UTF-16 units without relaxing paste/replacement verification.
type learningInputBackend interface {
	CaptureLearningInput(int32) (string, error)
	ReadCapturedLearningInput(uint64, int32, string) (string, error)
	ReleaseLearningInput(uint64)
}

func parseLearningInput(data string, capture bool) *InputSnapshot {
	var r rawInputState
	if json.Unmarshal([]byte(data), &r) != nil || r.TrackingHandle == 0 || r.TargetID == nil || r.SecureInput == nil || r.HasFocus == nil || r.HasMarkedText == nil {
		return nil
	}
	if *r.SecureInput {
		if capture {
			return nil
		}
		return &InputSnapshot{TrackingHandle: r.TrackingHandle, TargetID: *r.TargetID, SecureInput: true}
	}
	if capture && (!*r.HasFocus || *r.HasMarkedText) {
		return nil
	}
	if r.Value == nil && !capture {
		return nil
	}
	s := &InputSnapshot{TrackingHandle: r.TrackingHandle, TargetID: *r.TargetID, HasFocus: *r.HasFocus, HasMarkedText: *r.HasMarkedText, CaretUnavailable: true}
	if r.Value != nil {
		s.Value = *r.Value
	}
	n := textutil.UTF16Len(s.Value)
	if n > 20000 {
		return nil
	}
	if r.CaretLocation != nil && r.SelectionLength != nil && *r.CaretLocation >= 0 && *r.SelectionLength >= 0 && *r.CaretLocation <= n && *r.SelectionLength <= n-*r.CaretLocation {
		s.CaretLocation, s.SelectionLength, s.CaretUnavailable = *r.CaretLocation, *r.SelectionLength, false
	}
	return s
}
func (s *Service) CaptureLearningInput(timeout int32) *InputSnapshot {
	b, ok := s.Backend.(learningInputBackend)
	if !ok {
		return nil
	}
	raw, err := b.CaptureLearningInput(timeout)
	if err != nil {
		return nil
	}
	snapshot := parseLearningInput(raw, true)
	if snapshot == nil {
		var r rawInputState
		if json.Unmarshal([]byte(raw), &r) == nil && r.TrackingHandle != 0 {
			b.ReleaseLearningInput(r.TrackingHandle)
		}
	}
	return snapshot
}
func (s *Service) ReadCapturedLearningInput(handle uint64, timeout int32, holding string) *InputSnapshot {
	b, ok := s.Backend.(learningInputBackend)
	if !ok {
		return nil
	}
	raw, err := b.ReadCapturedLearningInput(handle, timeout, holding)
	if err != nil {
		return nil
	}
	return parseLearningInput(raw, false)
}
func (s *Service) ReleaseLearningInput(handle uint64) {
	if b, ok := s.Backend.(learningInputBackend); ok {
		b.ReleaseLearningInput(handle)
	}
}
