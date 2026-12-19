package app

import (
	"errors"
	"github.com/yohoia/mygo-sayrel/internal/grounding"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/webaction"
	"github.com/yohoia/mygo-sayrel/ui/hub"
	"testing"
)

func TestClipboardAndUnverifiedResultsAreVisible(t *testing.T) {
	for _, delivery := range []string{string(insertion.DeliveryClipboard), string(insertion.DeliveryUnverified)} {
		t.Run(delivery, func(t *testing.T) {
			shown := 0
			outcome := &insertion.Outcome{Verification: insertion.VerificationUnknown, Method: insertion.MethodNative, Error: "text-mismatch"}
			if delivery == string(insertion.DeliveryClipboard) {
				outcome = &insertion.Outcome{Verification: insertion.VerificationNotAttempted, Method: insertion.MethodClipboard, Error: "native-insert-unavailable"}
			}
			deliverResult(&recording.Result{Delivery: delivery, Refined: "保留的结果", Insertion: outcome}, 1, func() uint64 { return 1 }, resultActions{answer: func(p hub.AnswerPayload) {
				shown++
				if p.Insertion != outcome {
					t.Fatal("insertion feedback lost its cause")
				}
				if p.Answer != "保留的结果" {
					t.Fatal("result text changed")
				}
			}})
			if shown != 1 {
				t.Fatal("user received no insertion fallback feedback")
			}
		})
	}
}

func TestVoiceDictationUnverifiedDoesNotOpenAnswerCard(t *testing.T) {
	shown := 0
	deliverResult(&recording.Result{
		Mode:     recording.ModeVoiceTranscript,
		Delivery: string(insertion.DeliveryUnverified),
		Refined:  "已经插入的文字",
		Insertion: &insertion.Outcome{
			Method:       insertion.MethodNative,
			Verification: insertion.VerificationUnknown,
			Error:        "unreadable-input",
		},
	}, 1, func() uint64 { return 1 }, resultActions{
		answer: func(hub.AnswerPayload) { shown++ },
	})
	if shown != 0 {
		t.Fatal("unverified voice dictation opened an answer card")
	}
}

func TestAskUnverifiedStillOpensAnswerCard(t *testing.T) {
	shown := 0
	deliverResult(&recording.Result{
		Mode:     recording.ModeAskAnything,
		Delivery: string(insertion.DeliveryUnverified),
		Refined:  "回答",
	}, 1, func() uint64 { return 1 }, resultActions{
		answer: func(hub.AnswerPayload) { shown++ },
	})
	if shown != 1 {
		t.Fatal("ask result lost its answer card")
	}
}

func TestAnswerDeliveryPreservesWebMetadata(t *testing.T) {
	metadata := &grounding.Metadata{Chunks: []grounding.Chunk{{Web: &grounding.Web{URI: "https://example.org/source"}}}}
	result := &recording.Result{Delivery: "card", Refined: "Answer", WebMetadata: metadata}
	deliverResult(result, 1, func() uint64 { return 1 }, resultActions{answer: func(payload hub.AnswerPayload) {
		if payload.WebMetadata != metadata {
			t.Fatal("metadata lost between flow and answer card")
		}
	}})
}

func TestExternalResultDeliveryAndFailureRecovery(t *testing.T) {
	for _, scenario := range []string{"open", "failed", "stale", "cancel-during-refresh", "cancel-during-open", "practice", "history-card", "invalid"} {
		t.Run(scenario, func(t *testing.T) {
			result := &recording.Result{Transcript: "在YouTube搜索Go教程", Refined: "在YouTube搜索Go教程", Delivery: "external", ExternalAction: &webaction.Action{Target: "https://www.youtube.com/results?search_query=Go%E6%95%99%E7%A8%8B"}}
			current := uint64(1)
			if scenario == "stale" {
				current = 2
			}
			if scenario == "practice" {
				result.Practice = &recording.OwnedPracticeTarget{OwnerID: 1}
			}
			if scenario == "history-card" {
				result.Delivery = "card"
			}
			if scenario == "invalid" {
				result.ExternalAction.Target = "file:///tmp/file"
			}
			opened, answers, practice, refresh := 0, 0, 0, 0
			deliverResult(result, 1, func() uint64 { return current }, resultActions{
				openURL: func(target string) error {
					opened++
					if scenario == "cancel-during-open" {
						current = 2
						return errors.New("cancelled")
					}
					if scenario == "failed" {
						return errors.New("browser unavailable")
					}
					return nil
				},
				answer: func(hub.AnswerPayload) { answers++ }, practice: func(*recording.Result) { practice++ }, refresh: func() {
					refresh++
					if scenario == "cancel-during-refresh" {
						current = 2
					}
				},
			})
			wantOpen, wantAnswer := 0, 0
			if scenario == "open" || scenario == "failed" || scenario == "cancel-during-open" {
				wantOpen = 1
			}
			if scenario == "failed" || scenario == "history-card" || scenario == "invalid" {
				wantAnswer = 1
			}
			if opened != wantOpen || answers != wantAnswer {
				t.Fatalf("open=%d answer=%d", opened, answers)
			}
			if scenario == "stale" && (refresh != 0 || practice != 0) {
				t.Fatal("stale result escaped")
			}
			if scenario == "practice" && (practice != 1 || refresh != 0) {
				t.Fatal("practice result escaped")
			}
		})
	}
}
