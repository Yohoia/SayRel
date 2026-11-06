package app

import (
	"context"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

func TestPermissionGrantUpdatesOnboardingWithoutFocus(t *testing.T) {
	a := hub.NewApp()
	a.StartOnboarding(0)
	a.RefreshPermissions(true, false)
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	granted := false
	updates, starts, stops := 0, 0, 0
	p := permissionMonitor{
		read: func() permissionState { return permissionState{microphone: true, accessibility: granted} },
		publish: func(state permissionState) {
			updates++
			a.RefreshPermissions(state.microphone, state.accessibility)
		},
		startKeyboard: func() error { starts++; return nil },
		stopKeyboard:  func() { stops++ },
		resetKeyboard: func() {},
	}
	p.refresh()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ticks := make(chan time.Time, 1)
	queue := make(chan func(), 1)
	p.watch(ctx, ticks, func(fn func()) { queue <- fn })
	// System Settings changes asynchronously, without a new Allow click or
	// a focus event. The actual polling callback must update the real view.
	granted = true
	ticks <- time.Now()
	select {
	case fn := <-queue:
		fn()
	case <-time.After(time.Second):
		t.Fatal("permission change was not scheduled")
	}
	tt.Frame()
	if err := tt.Click("允许: 允许 SayRel 将文本粘贴到任何文本框中"); err == nil {
		t.Fatal("granted accessibility still shows Allow")
	}
	if err := tt.Click("继续"); err != nil {
		t.Fatalf("both permissions granted but Continue is unavailable: %v", err)
	}
	if starts != 1 || stops != 0 || updates != 2 {
		t.Fatalf("starts=%d stops=%d updates=%d", starts, stops, updates)
	}
	p.refresh()
	if starts != 1 || updates != 2 {
		t.Fatal("unchanged permissions restarted keyboard or redrew the page")
	}
	granted = false
	p.refresh()
	if stops != 1 || starts != 1 {
		t.Fatal("revoked accessibility did not stop keyboard monitoring")
	}
	// Already queued work must not read permissions or restart the native
	// listener after the application has begun quitting.
	ticks <- time.Now()
	fn := <-queue
	cancel()
	granted = true
	fn()
	if starts != 1 || updates != 3 {
		t.Fatal("queued permission refresh ran after cancellation")
	}
}
