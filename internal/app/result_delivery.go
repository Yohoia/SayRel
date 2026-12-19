package app

import (
	"strings"

	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

type resultActions struct {
	practice func(*recording.Result)
	refresh  func()
	openURL  func(string) error
	answer   func(hub.AnswerPayload)
	language string
}

// deliverResult runs on the UI thread. Recheck generation after queuing to
// that thread, before applying the result or opening an external destination.
func deliverResult(result *recording.Result, generation uint64, current func() uint64, actions resultActions) {
	if result == nil || generation != current() {
		return
	}
	if result.Practice != nil {
		if actions.practice != nil {
			actions.practice(result)
		}
		return
	}
	if actions.refresh != nil {
		actions.refresh()
	}
	if generation != current() {
		return
	}
	answer := hub.AnswerPayload{UserPrompt: result.Transcript, SelectedText: result.SelectedText, Answer: result.Refined, WebMetadata: result.WebMetadata, Insertion: result.Insertion}
	if result.Delivery == string(insertion.DeliveryExternal) {
		if result.ExternalAction != nil && actions.openURL != nil {
			target, err := webaction.CanonicalTarget(result.ExternalAction.Target, result.Transcript)
			if generation != current() {
				return
			}
			if err == nil && actions.openURL(target) == nil {
				return
			}
		}
		if generation != current() {
			return
		}
		message := "Could not open the webpage. Please try again."
		if strings.HasPrefix(actions.language, "zh") {
			message = "无法打开网页，请重试。"
		}
		answer.Answer = message + "\n\n" + result.Refined
		if actions.answer != nil {
			actions.answer(answer)
		}
		return
	}
	// A native voice dictation may have been accepted by the target while its
	// accessibility value is temporarily unreadable. The insertion service
	// records this as unverified so it can be diagnosed in history. Showing the
	// answer card here is misleading because the dictated text is already in
	// the target field and the card invites a duplicate copy. Ask/answer flows
	// keep their card behavior below, and clipboard fallback remains visible.
	if result.Mode == recording.ModeVoiceTranscript &&
		result.Delivery == string(insertion.DeliveryUnverified) {
		return
	}
	if (result.Delivery == string(insertion.DeliveryCard) || result.Delivery == string(insertion.DeliveryClipboard) || result.Delivery == string(insertion.DeliveryUnverified)) && actions.answer != nil {
		actions.answer(answer)
	}
}
