package native

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo"
)

func TestMain(m *testing.M) {
	if res, err := filepath.Abs(filepath.Join("..", "resources")); err == nil {
		mygo.App.SetPath(mygo.PathResources, res)
	}
	os.Exit(m.Run())
}

// --- sync helpers ------------------------------------------------------

func TestAccessibilityPermission(t *testing.T) {
	got := AccessibilityPermission(false)
	t.Logf("accessibility permission = %v", got)
}

func TestDeviceID(t *testing.T) {
	id, err := DeviceID()
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("expected non-empty device id")
	}
	t.Logf("device id = %s", id)
}

func TestAudioDevicesJSON(t *testing.T) {
	json, err := AudioDevicesJSON()
	if err != nil {
		t.Fatal(err)
	}
	if json == "" || json == "null" {
		t.Fatalf("unexpected audio devices payload: %q", json)
	}
	t.Logf("audio devices = %s", json)
}

func TestKeychainGetMissing(t *testing.T) {
	got, err := KeychainGet("com.sayrel.app.test", "missing-account")
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("unexpected keychain value: %q", got)
	}
}

func TestDeviceIsLidOpen(t *testing.T) {
	got := DeviceIsLidOpen()
	t.Logf("lid open = %v", got)
}

func TestKeyboardDeviceList(t *testing.T) {
	json, err := KeyboardDeviceList()
	if err != nil {
		t.Fatal(err)
	}
	if json == "" || json == "null" {
		t.Fatalf("unexpected keyboard device payload: %q", json)
	}
	t.Logf("keyboard devices = %s", json)
}

func TestUpdateTargetShortcuts(t *testing.T) {
	if err := UpdateTargetShortcuts([]string{"Fn", "Fn+Shift"}); err != nil {
		t.Fatal(err)
	}
}

func TestSelectedText(t *testing.T) {
	s, err := SelectedText(200)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("selected text = %q", s)
}

func TestCurrentInputState(t *testing.T) {
	s, err := CurrentInputState(100)
	if err != nil {
		t.Fatal(err)
	}
	if s == "" {
		t.Fatal("expected JSON input state")
	}
	t.Logf("input state = %s", s)
}

// --- async helpers (request id + persistent callback) ------------------

func TestFocusedAppInfo(t *testing.T) {
	json, err := FocusedAppInfo(3 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if json == "" || json == "{}" {
		t.Fatalf("unexpected focused app payload: %q", json)
	}
	t.Logf("focused app = %s", json)
}

func TestFocusedElementInfo(t *testing.T) {
	json, err := FocusedElementInfo(3 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("focused element = %s", json)
}

func TestFocusedVisibleText(t *testing.T) {
	json, err := FocusedVisibleText(5 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("focused visible text = %s", json)
}

func TestDeviceIsLidOpenAsync(t *testing.T) {
	json, err := DeviceIsLidOpenAsync(3 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if json == "" {
		t.Fatal("expected lid payload")
	}
	t.Logf("lid async = %s", json)
}

func TestAudioDevicesAsync(t *testing.T) {
	json, err := AudioDevicesAsync(3 * time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("audio devices async = %s", json)
}
