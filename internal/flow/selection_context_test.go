package flow

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
)

// F07: Typeless BHIm7wKJ.mjs _0x2c49b5 reads the selection again for
// VOICE_COMMAND (Ask anything) when the captured context has none, through
// getSelectedText({ disableSimulateCopy: Do(appName, bundleId) }).

type selectionReader struct {
	mu    sync.Mutex
	calls []bool
	text  string
}

func (r *selectionReader) read(disable bool) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, disable)
	return r.text
}

func (r *selectionReader) snapshot() []bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]bool(nil), r.calls...)
}

func selectionController(snapshot func() *providers.ContextSnapshot, reader *selectionReader) (*Controller, Config) {
	config := Config{SendFocusedAppContext: true, SendScreenContext: true}
	c := New(config, nil)
	c.captureContext = func(Config) *providers.ContextSnapshot { return snapshot() }
	c.readSelection = reader.read
	return c, config
}

func resolved(t *testing.T, pending any) *providers.ContextSnapshot {
	t.Helper()
	snap, _, err := resolveSessionContext(context.Background(), pending)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func TestAskAnythingReadsSelectionWhenCaptureHasNone(t *testing.T) {
	reader := &selectionReader{text: "  copied selection  "}
	c, config := selectionController(func() *providers.ContextSnapshot {
		return &providers.ContextSnapshot{
			FocusedApp:   &providers.FocusedApp{AppName: "Safari", BundleID: "com.apple.Safari"},
			FocusedInput: &providers.FocusedInput{Role: "AXWebArea"},
		}
	}, reader)
	snap := resolved(t, c.BeginSessionContextForMode(context.Background(), config, recording.ModeAskAnything))
	if got := snap.FocusedInput.SelectedText; got != "copied selection" {
		t.Fatalf("selected text = %q", got)
	}
	if calls := reader.snapshot(); len(calls) != 1 || calls[0] {
		t.Fatalf("reads = %v, want one read with simulated copy allowed", calls)
	}
}

func TestFinderSelectionNeverSimulatesCopy(t *testing.T) {
	reader := &selectionReader{text: "file.txt"}
	c, config := selectionController(func() *providers.ContextSnapshot {
		return &providers.ContextSnapshot{
			FocusedApp:   &providers.FocusedApp{AppName: "Finder", BundleID: "com.apple.finder"},
			FocusedInput: &providers.FocusedInput{Role: "AXList"},
		}
	}, reader)
	resolved(t, c.BeginSessionContextForMode(context.Background(), config, recording.ModeAskAnything))
	if calls := reader.snapshot(); len(calls) != 1 || !calls[0] {
		t.Fatalf("reads = %v, want disableSimulateCopy for Finder", calls)
	}
}

func TestSelectionFallbackOnlyForAskAnything(t *testing.T) {
	for _, mode := range []recording.Mode{recording.ModeVoiceTranscript, recording.ModeTranslation, ""} {
		reader := &selectionReader{text: "x"}
		c, config := selectionController(func() *providers.ContextSnapshot {
			return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{Role: "AXTextArea"}}
		}, reader)
		snap := resolved(t, c.BeginSessionContextForMode(context.Background(), config, mode))
		if len(reader.snapshot()) != 0 || snap.FocusedInput.SelectedText != "" {
			t.Fatalf("mode %q read the selection", mode)
		}
	}
}

func TestCapturedSelectionIsPreparedWithoutRereading(t *testing.T) {
	reader := &selectionReader{text: "unused"}
	c, config := selectionController(func() *providers.ContextSnapshot {
		return &providers.ContextSnapshot{
			FocusedApp:   &providers.FocusedApp{AppName: "Lark", BundleID: "com.larksuite.larkApp"},
			FocusedInput: &providers.FocusedInput{Role: "AXTextArea", SelectedText: "  one​two  "},
		}
	}, reader)
	snap := resolved(t, c.BeginSessionContextForMode(context.Background(), config, recording.ModeAskAnything))
	if got := snap.FocusedInput.SelectedText; got != "one\ntwo" {
		t.Fatalf("lark selection = %q", got)
	}
	if len(reader.snapshot()) != 0 {
		t.Fatal("captured selection must not trigger getSelectedText")
	}
}

func TestSecureInputNeverReadsSelection(t *testing.T) {
	reader := &selectionReader{text: "secret"}
	c, config := selectionController(func() *providers.ContextSnapshot {
		return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{Role: "AXSecureTextField", IsSecure: true}}
	}, reader)
	snap := resolved(t, c.BeginSessionContextForMode(context.Background(), config, recording.ModeAskAnything))
	if len(reader.snapshot()) != 0 || snap.FocusedInput.SelectedText != "" {
		t.Fatal("secure input read the selection")
	}
}

func TestDisabledFocusedContextNeverReadsSelection(t *testing.T) {
	reader := &selectionReader{text: "x"}
	c := New(Config{}, nil)
	c.readSelection = reader.read
	c.captureContext = func(Config) *providers.ContextSnapshot {
		return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{}}
	}
	resolved(t, c.BeginSessionContextForMode(context.Background(), Config{}, recording.ModeAskAnything))
	if len(reader.snapshot()) != 0 {
		t.Fatal("sendFocusedAppContext=false must not read the selection")
	}
}

func TestFallbackSelectionIsTruncatedLikeVo(t *testing.T) {
	reader := &selectionReader{text: strings.Repeat("word ", 8000)}
	c, config := selectionController(func() *providers.ContextSnapshot {
		return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{Role: "AXWebArea"}}
	}, reader)
	snap := resolved(t, c.BeginSessionContextForMode(context.Background(), config, recording.ModeAskAnything))
	if !strings.Contains(snap.FocusedInput.SelectedText, "...") {
		t.Fatal("long fallback selection not truncated")
	}
}

func TestModeSwitchToAskAnythingRunsFallbackBeforeProcessing(t *testing.T) {
	reader := &selectionReader{text: "upgraded"}
	c, config := selectionController(func() *providers.ContextSnapshot {
		return &providers.ContextSnapshot{FocusedInput: &providers.FocusedInput{Role: "AXWebArea"}}
	}, reader)
	pending := c.BeginSessionContextForMode(context.Background(), config, recording.ModeVoiceTranscript)
	c.PrepareSessionMode(context.Background(), pending, recording.ModeAskAnything)
	c.PrepareSessionMode(context.Background(), pending, recording.ModeAskAnything) // idempotent
	snap := resolved(t, pending)
	if snap.FocusedInput.SelectedText != "upgraded" || len(reader.snapshot()) != 1 {
		t.Fatalf("selection = %q, reads = %d", snap.FocusedInput.SelectedText, len(reader.snapshot()))
	}
}

func TestPageURLSurvivesHistoryJSON(t *testing.T) {
	// The model sees web_url like Typeless browser_context.page_url.
	snap := &providers.ContextSnapshot{FocusedApp: &providers.FocusedApp{
		AppName: "Safari", WebTitle: "Docs", WebDomain: "docs.example.com", WebURL: "https://docs.example.com/p",
	}}
	raw, _ := json.Marshal(snap)
	var back providers.ContextSnapshot
	if err := json.Unmarshal(raw, &back); err != nil || back.FocusedApp.WebURL != "https://docs.example.com/p" {
		t.Fatalf("WebURL lost through history JSON: %v %+v", err, back.FocusedApp)
	}
}
