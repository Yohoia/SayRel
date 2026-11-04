package context

import (
	"errors"
	"testing"
	"time"
)

const (
	appJSON = `{"appName":"Safari","bundleId":"com.apple.Safari","pid":123,"capturedAt":1700000000000.5,"windowTitle":"Example","webTitle":"Example","webDomain":"example.com","webUrl":"https://example.com/page"}`
	elJSON  = `{"hasFocus":true,"role":"AXTextArea","subrole":"AXStandardWindow","valuePreview":"hello","selectedText":"world","isSecure":false,"secureInput":false}`
	vtJSON  = `{"visibleText":"visible content"}`
)

func stubFetchers(app, element, visible string, appErr, elementErr, visibleErr error) fetchers {
	return fetchers{
		app:     func(time.Duration) (string, error) { return app, appErr },
		element: func(time.Duration) (string, error) { return element, elementErr },
		visible: func(time.Duration) (string, error) { return visible, visibleErr },
	}
}

func TestCaptureDisabledAppContext(t *testing.T) {
	calls := 0
	f := stubFetchers(appJSON, elJSON, vtJSON, nil, nil, nil)
	f.app = func(time.Duration) (string, error) { calls++; return appJSON, nil }

	snap := capture(Config{SendFocusedAppContext: false, SendScreenContext: true}, f)
	if calls != 0 {
		t.Fatalf("expected no native calls when disabled, got %d", calls)
	}
	if snap.FocusedApp != nil || snap.FocusedInput != nil || snap.VisibleText != "" {
		t.Fatalf("expected empty snapshot, got %+v", snap)
	}
}

func TestCaptureParsesAppAndInput(t *testing.T) {
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true}, stubFetchers(appJSON, elJSON, vtJSON, nil, nil, nil))
	if snap.FocusedApp == nil {
		t.Fatal("expected focused app")
	}
	if snap.FocusedApp.AppName != "Safari" || snap.FocusedApp.BundleID != "com.apple.Safari" ||
		snap.FocusedApp.WindowTitle != "Example" || snap.FocusedApp.WebTitle != "Example" ||
		snap.FocusedApp.WebDomain != "example.com" {
		t.Fatalf("unexpected focused app: %+v", snap.FocusedApp)
	}
	if snap.FocusedInput == nil {
		t.Fatal("expected focused input")
	}
	if snap.FocusedInput.Role != "AXTextArea" || snap.FocusedInput.ValuePreview != "hello" ||
		snap.FocusedInput.SelectedText != "world" || snap.FocusedInput.IsSecure {
		t.Fatalf("unexpected focused input: %+v", snap.FocusedInput)
	}
	if snap.VisibleText != "visible content" {
		t.Fatalf("unexpected visible text: %q", snap.VisibleText)
	}
}

func TestCaptureScrubsSecureInput(t *testing.T) {
	el := `{"hasFocus":true,"role":"AXTextField","subrole":"AXSecureTextField","valuePreview":"secret","selectedText":"secret","isSecure":true,"secureInput":false}`
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true}, stubFetchers(appJSON, el, vtJSON, nil, nil, nil))
	if snap.FocusedInput == nil || !snap.FocusedInput.IsSecure {
		t.Fatalf("expected secure input, got %+v", snap.FocusedInput)
	}
	if snap.FocusedInput.ValuePreview != "" || snap.FocusedInput.SelectedText != "" {
		t.Fatalf("secure fields must be scrubbed: %+v", snap.FocusedInput)
	}
	if snap.VisibleText != "" {
		t.Fatalf("visible text must be skipped for secure input, got %q", snap.VisibleText)
	}
}

func TestCaptureSecureViaSecureInputFlag(t *testing.T) {
	el := `{"hasFocus":true,"role":"AXTextField","valuePreview":"secret","secureInput":true}`
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true}, stubFetchers(appJSON, el, vtJSON, nil, nil, nil))
	if snap.FocusedInput == nil || !snap.FocusedInput.IsSecure {
		t.Fatalf("expected secure input via secureInput, got %+v", snap.FocusedInput)
	}
}

func TestCaptureSkipsVisibleTextWhenScreenContextDisabled(t *testing.T) {
	calls := 0
	f := stubFetchers(appJSON, elJSON, vtJSON, nil, nil, nil)
	f.visible = func(time.Duration) (string, error) { calls++; return vtJSON, nil }
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: false}, f)
	if calls != 0 {
		t.Fatalf("visible text must not be fetched when disabled, got %d calls", calls)
	}
	if snap.VisibleText != "" {
		t.Fatalf("expected no visible text, got %q", snap.VisibleText)
	}
}

func TestCaptureSwallowsNativeErrors(t *testing.T) {
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true},
		stubFetchers(appJSON, elJSON, vtJSON, errors.New("unavailable"), errors.New("unavailable"), errors.New("unavailable")))
	if snap.FocusedApp != nil || snap.FocusedInput != nil || snap.VisibleText != "" {
		t.Fatalf("expected empty snapshot on native errors, got %+v", snap)
	}
}

func TestCaptureEmptyElementStillSetsInput(t *testing.T) {
	snap := capture(Config{SendFocusedAppContext: true, SendScreenContext: true}, stubFetchers("{}", `{"hasFocus":false}`, "{}", nil, nil, nil))
	if snap.FocusedInput == nil {
		t.Fatal("original always materializes focusedInput when the payload parses")
	}
	if snap.FocusedInput.IsSecure || snap.FocusedInput.Role != "" {
		t.Fatalf("unexpected empty input: %+v", snap.FocusedInput)
	}
	if snap.VisibleText != "" {
		t.Fatalf("expected no visible text from empty payload, got %q", snap.VisibleText)
	}
}
