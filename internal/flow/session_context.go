package flow

import (
	"context"

	appcontext "github.com/yohoia/mygo-sayrel/internal/context"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
)

// sessionContext is the Go equivalent of SayRel session.context's promise.
// Start capture before the floating UI is shown, and retain the same origin
// through processing/retry instead of capturing whichever app is focused later.
type sessionContext struct {
	done     chan struct{}
	snapshot *providers.ContextSnapshot
	origin   *insertion.InputSnapshot
}

func (c *Controller) BeginSessionContext(ctx context.Context, snapshot any) any {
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
				SelectedText: textutil.UTF16Substring(origin.Value, origin.CaretLocation, origin.CaretLocation+origin.SelectionLength),
				ValuePreview: textutil.UTF16Substring(origin.Value, 0, min(2000, textutil.UTF16Len(origin.Value))),
			}
		}
	}()
	return pending
}

func resolveSessionContext(ctx context.Context, value any) (*providers.ContextSnapshot, *insertion.InputSnapshot, error) {
	if pending, ok := value.(*sessionContext); ok {
		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-pending.done:
			return pending.snapshot, pending.origin, nil
		}
	}
	snapshot, _ := value.(*providers.ContextSnapshot)
	return snapshot, nil, nil
}
