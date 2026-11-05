// Package context mirrors src/main/services/contextCapture.ts: gather the
// focused-app / focused-input snapshot sent alongside audio. Every field is
// optional and capture must never block dictation, so native failures are
// swallowed per field exactly like the original try/catch blocks.
package context

import (
	"encoding/json"
	"time"

	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/native"
)

// Config mirrors the subset of Settings consumed by captureAudioContext.
type Config struct {
	SendFocusedAppContext bool
	SendScreenContext     bool
}

const (
	appInfoTimeout     = 2 * time.Second
	elementInfoTimeout = 2 * time.Second
	visibleTextTimeout = 4 * time.Second
)

// focusedAppJSON mirrors the Swift getFocusedAppInfoAsync payload.
type focusedAppJSON struct {
	AppName     string  `json:"appName"`
	BundleID    string  `json:"bundleId"`
	WindowTitle string  `json:"windowTitle"`
	WebTitle    string  `json:"webTitle"`
	WebDomain   string  `json:"webDomain"`
	WebURL      string  `json:"webUrl"`
	CapturedAt  float64 `json:"capturedAt"`
}

// focusedInputJSON mirrors the Swift getFocusedElementInfoAsync payload.
type focusedInputJSON struct {
	Role         string `json:"role"`
	Subrole      string `json:"subrole"`
	ValuePreview string `json:"valuePreview"`
	SelectedText string `json:"selectedText"`
	IsSecure     bool   `json:"isSecure"`
	SecureInput  bool   `json:"secureInput"`
	IsEditable   *bool  `json:"isEditable"`
}

type visibleTextJSON struct {
	VisibleText string `json:"visibleText"`
}

type fetchers struct {
	app     func(time.Duration) (string, error)
	element func(time.Duration) (string, error)
	visible func(time.Duration) (string, error)
}

// Capture returns the focused-app/input snapshot, or an empty snapshot when
// the feature is disabled or the native layer is unavailable.
func Capture(cfg Config) *providers.ContextSnapshot {
	return capture(cfg, fetchers{
		app:     native.FocusedAppInfo,
		element: native.FocusedElementInfo,
		visible: native.FocusedVisibleText,
	})
}

func capture(cfg Config, f fetchers) *providers.ContextSnapshot {
	snapshot := &providers.ContextSnapshot{}
	if !cfg.SendFocusedAppContext {
		return snapshot
	}

	if raw, err := f.app(appInfoTimeout); err == nil {
		var app focusedAppJSON
		if json.Unmarshal([]byte(raw), &app) == nil {
			snapshot.FocusedApp = &providers.FocusedApp{
				AppName:     app.AppName,
				BundleID:    app.BundleID,
				WindowTitle: app.WindowTitle,
				WebTitle:    app.WebTitle,
				WebDomain:   app.WebDomain,
			}
		}
	}

	if raw, err := f.element(elementInfoTimeout); err == nil {
		var el focusedInputJSON
		if json.Unmarshal([]byte(raw), &el) == nil {
			secure := el.IsSecure || el.SecureInput || el.Subrole == "AXSecureTextField"
			input := &providers.FocusedInput{Role: el.Role, IsSecure: secure}
			if !secure {
				input.IsEditable = el.IsEditable
				input.ValuePreview = el.ValuePreview
				input.SelectedText = el.SelectedText
			}
			snapshot.FocusedInput = input
		}
	}

	if cfg.SendScreenContext && (snapshot.FocusedInput == nil || !snapshot.FocusedInput.IsSecure) {
		if raw, err := f.visible(visibleTextTimeout); err == nil {
			var vt visibleTextJSON
			if json.Unmarshal([]byte(raw), &vt) == nil {
				snapshot.VisibleText = vt.VisibleText
			}
		}
	}

	return snapshot
}
