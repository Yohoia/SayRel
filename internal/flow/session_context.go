package flow

import (
	"context"
	"strings"
	"sync"

	appcontext "github.com/yohoia/mygo-sayrel/internal/context"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

// sessionContext is the Go equivalent of SayRel session.context's promise.
// Start capture before the floating UI is shown, and retain the same origin
// through processing/retry instead of capturing whichever app is focused later.
type sessionContext struct {
	done     chan struct{}
	snapshot *providers.ContextSnapshot
	origin   *insertion.InputSnapshot
	// upgrade is the selection fallback started by a later mode switch;
	// resolve waits for it so processing never races its writes.
	mu      sync.Mutex
	upgrade chan struct{}
}

// PrepareSessionMode runs the Ask anything selection fallback for a session
// whose mode changed after capture started.
func (c *Controller) PrepareSessionMode(ctx context.Context, value any, mode recording.Mode) {
	pending, ok := value.(*sessionContext)
	if !ok || mode != recording.ModeAskAnything {
		return
	}
	pending.mu.Lock()
	if pending.upgrade != nil {
		pending.mu.Unlock()
		return
	}
	upgrade := make(chan struct{})
	pending.upgrade = upgrade
	pending.mu.Unlock()
	go func() {
		defer close(upgrade)
		select {
		case <-ctx.Done():
			return
		case <-pending.done:
		}
		c.prepareSelection(ctx, pending.snapshot, mode)
	}()
}

func (c *Controller) BeginSessionContext(ctx context.Context, snapshot any) any {
	return c.beginSessionContext(ctx, snapshot, "")
}

// BeginSessionContextForMode is BeginSessionContext with the session mode,
// so Ask anything can run Typeless's getSelectedText fallback.
func (c *Controller) BeginSessionContextForMode(ctx context.Context, snapshot any, mode recording.Mode) any {
	return c.beginSessionContext(ctx, snapshot, mode)
}

func (c *Controller) beginSessionContext(ctx context.Context, snapshot any, mode recording.Mode) any {
	config, ok := snapshot.(Config)
	if !ok {
		config = c.currentConfig()
	}
	pending := &sessionContext{done: make(chan struct{})}
	go func() {
		defer close(pending.done)
		if ctx.Err() != nil || !config.SendFocusedAppContext {
			return
		}
		if c.insert != nil {
			pending.origin = c.insert.ReadInputState(80)
		}
		capture := c.captureContext
		if capture == nil {
			capture = func(config Config) *providers.ContextSnapshot {
				return appcontext.Capture(appcontext.Config{SendFocusedAppContext: config.SendFocusedAppContext, SendScreenContext: config.SendScreenContext})
			}
		}
		pending.snapshot = capture(config)
		if pending.origin != nil && pending.snapshot != nil {
			origin := pending.origin
			role := ""
			if pending.snapshot.FocusedInput != nil {
				role = pending.snapshot.FocusedInput.Role
				if pending.snapshot.FocusedInput.IsSecure {
					pending.origin = nil
					return
				}
			}
			pending.snapshot.FocusedInput = &providers.FocusedInput{
				Role: role, IsEditable: origin.IsEditable,
				SelectedText: appcontext.TruncateMiddle(
					textutil.UTF16Substring(origin.Value, origin.CaretLocation, origin.CaretLocation+origin.SelectionLength),
					appcontext.SelectedTextMaxTokens),
				ValuePreview: textutil.UTF16Substring(origin.Value, 0, min(2000, textutil.UTF16Len(origin.Value))),
			}
		}
		c.prepareSelection(ctx, pending.snapshot, mode)
	}()
	return pending
}

// prepareSelection ports the renderer's _0x2c49b5 selection step: a
// captured selection goes through _0xf9d8bf (trim + Lark normalization); in
// Ask anything without one, getSelectedText({disableSimulateCopy: Do(...)})
// reads AX and then, unless disabled, a simulated copy with clipboard
// restore, followed by Vo truncation and _0xf9d8bf.
func (c *Controller) prepareSelection(ctx context.Context, snapshot *providers.ContextSnapshot, mode recording.Mode) {
	if snapshot == nil || snapshot.FocusedInput == nil || snapshot.FocusedInput.IsSecure {
		return
	}
	bundleID, appName := "", ""
	if snapshot.FocusedApp != nil {
		bundleID, appName = snapshot.FocusedApp.BundleID, snapshot.FocusedApp.AppName
	}
	input := snapshot.FocusedInput
	if strings.TrimSpace(input.SelectedText) != "" {
		input.SelectedText = appcontext.PrepareSelectedText(input.SelectedText, bundleID)
		return
	}
	if mode != recording.ModeAskAnything || ctx.Err() != nil {
		return
	}
	read := c.readSelection
	if read == nil {
		read = c.nativeSelection
	}
	text := read(appcontext.DisableSimulateCopy(appName, bundleID))
	if ctx.Err() != nil {
		return
	}
	input.SelectedText = appcontext.PrepareSelectedText(
		appcontext.TruncateMiddle(text, appcontext.SelectedTextMaxTokens), bundleID)
}

// selectionCopyTimeoutMs bounds the simulated copy, like SayRel's
// readSelectedText default.
const selectionCopyTimeoutMs = 400

// nativeSelection is Typeless getSelectedText: AX selection first, then a
// simulated copy unless disableSimulateCopy.
func (c *Controller) nativeSelection(disableSimulateCopy bool) string {
	if c.insert == nil {
		return ""
	}
	if disableSimulateCopy {
		if text := c.insert.ReadAccessibilitySelection(); text != nil {
			return *text
		}
		return ""
	}
	if text := c.insert.ReadSelectedText(selectionCopyTimeoutMs); text != nil {
		return *text
	}
	return ""
}

func resolveSessionContext(ctx context.Context, value any) (*providers.ContextSnapshot, *insertion.InputSnapshot, error) {
	if pending, ok := value.(*sessionContext); ok {
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-pending.done:
		}
		pending.mu.Lock()
		upgrade := pending.upgrade
		pending.mu.Unlock()
		if upgrade != nil {
			select {
			case <-ctx.Done():
				return nil, nil, ctx.Err()
			case <-upgrade:
			}
		}
		return pending.snapshot, pending.origin, nil
	}
	snapshot, _ := value.(*providers.ContextSnapshot)
	return snapshot, nil, nil
}
