// Package insertion adapts Typeless's native insertText/insertRichText and
// reply/replace contract. Target snapshots and post-insertion verification
// are local safeguards; they are not a reconstruction of its native binary.
package insertion

import (
	"encoding/json"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

// Verification mirrors the verification discriminator of InsertionOutcome.
type Verification string

const (
	VerificationVerified     Verification = "verified"
	VerificationNotNeeded    Verification = "not-needed"
	VerificationUnknown      Verification = "unknown"
	VerificationBlocked      Verification = "blocked"
	VerificationNotAttempted Verification = "not-attempted"
)

// Method mirrors the method discriminator of InsertionOutcome.
type Method string

const (
	MethodNative    Method = "native"
	MethodClipboard Method = "clipboard"
)

// Outcome mirrors InsertionOutcome.
type Outcome struct {
	Verification Verification
	Method       Method
	OK           bool
	Error        string
	// Diagnostics contains only lengths, positions and fixed reason labels;
	// never captured input, pasted text, or target identifiers.
	Diagnostics map[string]any
}

// Delivery mirrors the Delivery union used by VoiceFlowResult.
type Delivery string

const (
	DeliveryInsert     Delivery = "insert"
	DeliveryClipboard  Delivery = "clipboard"
	DeliveryUnverified Delivery = "unverified"
	DeliveryCard       Delivery = "card"
	DeliveryExternal   Delivery = "external"
)

// Backend injects the native input and clipboard operations insertion uses.
type Backend interface {
	InputAvailable() bool
	InsertText(text string) int32
	InsertRichText(html, text string) int32
	DeleteBackward(count int32) int32
	SelectedText(timeoutMs int32) (string, error)
	SelectedTextAccessibility() (string, error)
	CurrentInputState(timeoutMs int32) (string, error)
	ClipboardWriteText(text string) error
}

// Service holds the injected native backend.
type Service struct{ Backend Backend }

// New returns an insertion service for the given backend.
func New(backend Backend) *Service { return &Service{Backend: backend} }

// InputSnapshot mirrors inputSnapshotSchema from src/shared/editLearning.ts.
type InputSnapshot struct {
	// Learning-only retained AX handle and optional-caret marker. Insertion
	// validation keeps its original strict focus/selection contract.
	TrackingHandle   uint64
	CaretUnavailable bool
	TargetID         string
	HasFocus         bool
	SecureInput      bool
	Value            string
	CaretLocation    int
	SelectionLength  int
	HasMarkedText    bool
	IsEditable       *bool
}

type rawInputState struct {
	TrackingHandle  uint64  `json:"trackingHandle"`
	TargetID        *string `json:"targetId"`
	HasFocus        *bool   `json:"hasFocus"`
	SecureInput     *bool   `json:"secureInput"`
	Value           *string `json:"value"`
	CaretLocation   *int    `json:"caretLocation"`
	SelectionLength *int    `json:"selectionLength"`
	HasMarkedText   *bool   `json:"hasMarkedText"`
	IsEditable      *bool   `json:"isEditable"`
}

// readRaw mirrors readInputState: the parsed JSON snapshot, or a zero value
// with ok=false when the input is unavailable or the snapshot is unreadable.
func (s *Service) readRaw(timeoutMs int32) (rawInputState, bool) {
	if !s.Backend.InputAvailable() {
		return rawInputState{}, false
	}
	raw, err := s.Backend.CurrentInputState(timeoutMs)
	if err != nil || raw == "" {
		return rawInputState{}, false
	}
	var state rawInputState
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return rawInputState{}, false
	}
	return state, true
}

// parseSnapshot mirrors inputSnapshotSchema.safeParse: the literal field
// requirements plus the caret/selection bounds check.
func parseSnapshot(raw rawInputState) (*InputSnapshot, bool) {
	return parseInputSnapshot(raw, false)
}

func parseInputSnapshot(raw rawInputState, allowMarkedText bool) (*InputSnapshot, bool) {
	if raw.TargetID == nil || raw.HasFocus == nil || raw.SecureInput == nil || raw.Value == nil ||
		raw.CaretLocation == nil || raw.SelectionLength == nil || raw.HasMarkedText == nil {
		return nil, false
	}
	if !*raw.HasFocus || *raw.SecureInput || (*raw.HasMarkedText && !allowMarkedText) {
		return nil, false
	}
	if textutil.UTF16Len(*raw.Value) > 12000 {
		return nil, false
	}
	if *raw.CaretLocation < 0 || *raw.SelectionLength < 0 {
		return nil, false
	}
	if *raw.CaretLocation+*raw.SelectionLength > textutil.UTF16Len(*raw.Value) {
		return nil, false
	}
	return &InputSnapshot{
		TargetID:        *raw.TargetID,
		HasFocus:        *raw.HasFocus,
		SecureInput:     *raw.SecureInput,
		Value:           *raw.Value,
		CaretLocation:   *raw.CaretLocation,
		SelectionLength: *raw.SelectionLength,
		HasMarkedText:   *raw.HasMarkedText,
		IsEditable:      raw.IsEditable,
	}, true
}

func boolTrue(p *bool) bool { return p != nil && *p }

// InsertOptions mirrors the options argument of insertText.
type InsertOptions struct {
	// AddTrailingSpace defaults to true when nil, mirroring opts.addTrailingSpace ?? true.
	AddTrailingSpace *bool
	IsCancelled      func() bool
}

// InsertText mirrors insertText: append a trailing space when requested and
// deliver the payload through the native path with clipboard fallback.
func (s *Service) InsertText(text string, opts InsertOptions) Outcome {
	addTrailingSpace := true
	if opts.AddTrailingSpace != nil {
		addTrailingSpace = *opts.AddTrailingSpace
	}
	payload := providers.EnsureTrailingSpace(text, addTrailingSpace)
	isCancelled := opts.IsCancelled
	if isCancelled == nil {
		isCancelled = func() bool { return false }
	}
	dispatch := func() int32 { return s.Backend.InsertText(payload) }
	return s.deliverText(payload, dispatch, isCancelled, nil)
}

// ReplaceText delivers Typeless's replace result only to the captured input.
// A changed/unreadable/read-only target returns a card outcome, never a paste
// into the newly focused application. Replacement never adds a trailing space.
func (s *Service) ReplaceText(text string, expected *InputSnapshot, isCancelled func() bool) Outcome {
	if expected == nil {
		return Outcome{Verification: VerificationBlocked, Method: MethodNative, Error: "target-unavailable"}
	}
	if isCancelled == nil {
		isCancelled = func() bool { return false }
	}
	return s.deliverText(text, func() int32 { return s.Backend.InsertText(text) }, isCancelled, expected)
}

// InsertRichText mirrors insertRichText.
func (s *Service) InsertRichText(html, text string) Outcome {
	dispatch := func() int32 { return s.Backend.InsertRichText(html, text) }
	return s.deliverText(text, dispatch, func() bool { return false }, nil)
}

// DeleteBackward mirrors deleteBackward.
func (s *Service) DeleteBackward(count int32) {
	if s.Backend.InputAvailable() {
		s.Backend.DeleteBackward(count)
	}
}

// ReadSelectedText mirrors readSelectedText: the selection or nil when
// unavailable or empty.
func (s *Service) ReadSelectedText(timeoutMs int32) *string {
	if !s.Backend.InputAvailable() {
		return nil
	}
	text, err := s.Backend.SelectedText(timeoutMs)
	if err != nil || text == "" {
		return nil
	}
	return &text
}

// ReadAccessibilitySelection is ReadSelectedText without the simulated copy
// (Typeless disableSimulateCopy).
func (s *Service) ReadAccessibilitySelection() *string {
	if !s.Backend.InputAvailable() {
		return nil
	}
	text, err := s.Backend.SelectedTextAccessibility()
	if err != nil || text == "" {
		return nil
	}
	return &text
}

// ReadInputState mirrors readInputState plus the inputSnapshotSchema parse,
// returning the validated snapshot or nil.
func (s *Service) ReadInputState(timeoutMs int32) *InputSnapshot {
	raw, ok := s.readRaw(timeoutMs)
	if !ok {
		return nil
	}
	snap, ok := parseSnapshot(raw)
	if !ok {
		return nil
	}
	return snap
}

// ReadLearningInputState preserves the composition flag so the learner can
// wait for committed text. Insertion still uses ReadInputState and rejects
// composition. All focus, password, required-field and bounds checks remain.
func (s *Service) ReadLearningInputState(timeoutMs int32) *InputSnapshot {
	raw, ok := s.readRaw(timeoutMs)
	if !ok {
		return nil
	}
	snap, _ := parseInputSnapshot(raw, true)
	return snap
}

func (s *Service) deliverText(payload string, dispatch func() int32, isCancelled func() bool, expected *InputSnapshot) Outcome {
	if isCancelled() {
		return Outcome{Verification: VerificationNotAttempted, Method: MethodNative, Error: "cancelled"}
	}
	if payload == "" {
		return Outcome{Verification: VerificationNotNeeded, Method: MethodNative, OK: true}
	}
	raw, rawOK := s.readRaw(80)
	if rawOK && (boolTrue(raw.SecureInput) || boolTrue(raw.HasMarkedText)) {
		if boolTrue(raw.SecureInput) {
			return Outcome{Verification: VerificationBlocked, Method: MethodNative, Error: "secure-input"}
		}
		return Outcome{Verification: VerificationBlocked, Method: MethodNative, Error: "ime-composition"}
	}
	var before *InputSnapshot
	if rawOK {
		before, _ = parseSnapshot(raw)
	}
	if expected != nil {
		if before == nil || !boolTrue(before.IsEditable) || !boolTrue(expected.IsEditable) {
			return Outcome{Verification: VerificationBlocked, Method: MethodNative, Error: "target-not-editable"}
		}
		if before.TargetID != expected.TargetID || before.Value != expected.Value || before.CaretLocation != expected.CaretLocation || before.SelectionLength != expected.SelectionLength {
			return Outcome{Verification: VerificationBlocked, Method: MethodNative, Error: "target-changed"}
		}
	}
	if isCancelled() {
		return Outcome{Verification: VerificationNotAttempted, Method: MethodNative, Error: "cancelled"}
	}
	if s.Backend.InputAvailable() && dispatch != nil {
		var code int32
		dispatchFailed := false
		func() {
			defer func() {
				if recover() != nil {
					dispatchFailed = true
				}
			}()
			code = dispatch()
		}()
		if dispatchFailed {
			return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "native-dispatch-error"}
		}
		if code == -3 || code == -4 {
			err := "ime-composition"
			if code == -3 {
				err = "secure-input"
			}
			return Outcome{Verification: VerificationBlocked, Method: MethodNative, Error: err}
		}
		if code != -2 {
			if isCancelled() {
				return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "cancelled"}
			}
			if before == nil {
				return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "unreadable-input"}
			}
			expected := textutil.UTF16Substring(before.Value, 0, before.CaretLocation) + payload +
				textutil.UTF16Substring(before.Value, before.CaretLocation+before.SelectionLength, textutil.UTF16Len(before.Value))
			deadline := time.Now().Add(400 * time.Millisecond)
			lastValue := before.Value
			reads := 0
			for {
				if isCancelled() {
					return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "cancelled"}
				}
				afterRaw, afterOK := s.readRaw(80)
				var after *InputSnapshot
				if afterOK {
					after, _ = parseSnapshot(afterRaw)
				}
				if after == nil {
					return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "unreadable-input"}
				}
				if after.TargetID != before.TargetID {
					return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "target-changed"}
				}
				if after.Value == expected {
					return Outcome{Verification: VerificationVerified, Method: MethodNative, OK: true}
				}
				lastValue = after.Value
				reads++
				time.Sleep(40 * time.Millisecond)
				if time.Now().After(deadline) {
					break
				}
			}
			if isCancelled() {
				return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "cancelled"}
			}
			return Outcome{Verification: VerificationUnknown, Method: MethodNative, Error: "text-mismatch",
				Diagnostics: mismatchDiagnostics(before, payload, expected, lastValue, reads)}
		}
	}
	if isCancelled() {
		return Outcome{Verification: VerificationNotAttempted, Method: MethodNative, Error: "cancelled"}
	}
	if err := s.Backend.ClipboardWriteText(payload); err != nil {
		return Outcome{Verification: VerificationNotAttempted, Method: MethodNative, Error: "clipboard-unavailable"}
	}
	return Outcome{Verification: VerificationNotAttempted, Method: MethodClipboard, Error: "native-insert-unavailable"}
}

// Describe a failed comparison without retaining any target text. Labels are
// diagnostic only: they never relax verification or trigger another paste.
func mismatchDiagnostics(before *InputSnapshot, payload, expected, actual string, reads int) map[string]any {
	difference := "other"
	withoutLastSpace := ""
	if strings.HasSuffix(payload, " ") {
		withoutLastSpace = textutil.UTF16Substring(before.Value, 0, before.CaretLocation) + strings.TrimSuffix(payload, " ") +
			textutil.UTF16Substring(before.Value, before.CaretLocation+before.SelectionLength, textutil.UTF16Len(before.Value))
	}
	switch {
	case actual == before.Value:
		difference = "unchanged"
	case strings.HasSuffix(payload, " ") && actual == withoutLastSpace:
		difference = "added-trailing-space-removed"
	case strings.ReplaceAll(actual, "\u00a0", " ") == strings.ReplaceAll(expected, "\u00a0", " "):
		difference = "space-encoding"
	case strings.ReplaceAll(actual, "\r\n", "\n") == strings.ReplaceAll(expected, "\r\n", "\n"):
		difference = "line-endings"
	case strings.TrimSpace(actual) == strings.TrimSpace(expected):
		difference = "outer-whitespace"
	}
	a, e := utf16.Encode([]rune(actual)), utf16.Encode([]rune(expected))
	first := 0
	for first < len(a) && first < len(e) && a[first] == e[first] {
		first++
	}
	return map[string]any{
		"difference": difference, "beforeUTF16": textutil.UTF16Len(before.Value),
		"expectedUTF16": len(e), "actualUTF16": len(a), "firstDifferenceUTF16": first, "reads": reads,
	}
}

// DeliveryFor mirrors insertionDelivery.
func DeliveryFor(outcome Outcome) Delivery {
	if outcome.OK {
		return DeliveryInsert
	}
	if outcome.Method == MethodClipboard {
		return DeliveryClipboard
	}
	if outcome.Verification == VerificationUnknown && outcome.Error != "native-dispatch-error" && outcome.Error != "cancelled" {
		return DeliveryUnverified
	}
	return DeliveryCard
}

// StatusText mirrors insertionStatusText.
func StatusText(outcome *Outcome) *string {
	if outcome == nil {
		return nil
	}
	if outcome.Verification == VerificationUnknown {
		s := "Insertion could not be verified. Check the target before copying to avoid duplicate text."
		return &s
	}
	if outcome.Verification == VerificationBlocked {
		if outcome.Error == "target-changed" {
			s := "The original input or selection changed. Copy the result when ready."
			return &s
		}
		if outcome.Error == "target-unavailable" || outcome.Error == "target-not-editable" {
			s := "The original input is unavailable or read-only. Copy the result when ready."
			return &s
		}
		s := "Automatic insertion was blocked by secure input or active text composition. Copy the result when ready."
		return &s
	}
	if outcome.Verification == VerificationNotAttempted && outcome.Error != "cancelled" {
		var s string
		if outcome.Method == MethodClipboard {
			s = "Text is on the clipboard. Paste it manually."
		} else {
			s = "Automatic insertion is unavailable. Copy the result when ready."
		}
		return &s
	}
	return nil
}
