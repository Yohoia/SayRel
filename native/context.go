package native

import (
	"sync"
	"time"
)

var contextOnce sync.Once
var contextErr error

var (
	ctxGetFocusedAppInfo        func(id int32, cb uintptr)
	ctxGetFocusedElementInfo    func(id int32, cb uintptr)
	ctxGetRelatedContent        func(id int32, cb uintptr)
	ctxGetVisibleText           func(id int32, cb uintptr)
	ctxSetEnhancedUserInterface func(enabled int32) int32
)

var contextHub = newStringRequestHub()

func loadContext() error {
	contextOnce.Do(func() {
		l, err := load("ContextHelper")
		if err != nil {
			contextErr = err
			return
		}
		for _, bind := range []struct {
			name string
			fn   any
		}{
			{"getFocusedAppInfoAsync", &ctxGetFocusedAppInfo},
			{"getFocusedElementInfoAsync", &ctxGetFocusedElementInfo},
			{"getFocusedElementRelatedContentAsync", &ctxGetRelatedContent},
			{"getFocusedVisibleTextAsync", &ctxGetVisibleText},
			{"setFocusedWindowEnhancedUserInterface", &ctxSetEnhancedUserInterface},
		} {
			if err := l.sym(bind.fn, bind.name); err != nil {
				contextErr = err
				return
			}
		}
	})
	return contextErr
}

// FocusedAppInfo returns frontmost application metadata as JSON.
func FocusedAppInfo(timeout time.Duration) (string, error) {
	if err := loadContext(); err != nil {
		return "", err
	}
	return contextHub.call(ctxGetFocusedAppInfo, timeout)
}

// FocusedElementInfo returns focused accessibility element metadata as JSON.
func FocusedElementInfo(timeout time.Duration) (string, error) {
	if err := loadContext(); err != nil {
		return "", err
	}
	return contextHub.call(ctxGetFocusedElementInfo, timeout)
}

// FocusedElementRelatedContent returns text around the caret as JSON.
func FocusedElementRelatedContent(timeout time.Duration) (string, error) {
	if err := loadContext(); err != nil {
		return "", err
	}
	return contextHub.call(ctxGetRelatedContent, timeout)
}

// FocusedVisibleText returns visible text of the focused window as JSON.
func FocusedVisibleText(timeout time.Duration) (string, error) {
	if err := loadContext(); err != nil {
		return "", err
	}
	return contextHub.call(ctxGetVisibleText, timeout)
}

// SetFocusedWindowEnhancedUserInterface toggles the AX enhanced UI flag.
func SetFocusedWindowEnhancedUserInterface(enabled bool) int32 {
	if err := loadContext(); err != nil {
		return -1
	}
	return ctxSetEnhancedUserInterface(boolInt32(enabled))
}
