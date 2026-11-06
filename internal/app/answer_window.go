package app

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

// Typeless interactive-card: an 800px transparent panel, 20px above the
// work-area bottom, following the pointer's display every 100ms. The card
// reports its actual height (400–700px plus the original outer padding).
type answerWindow struct {
	win       *mygo.Window
	view      *hub.AnswerView
	mu        sync.Mutex
	height    int
	displayID int64
	done      chan struct{}
}

func newAnswerWindow() *answerWindow {
	a := &answerWindow{height: 800, done: make(chan struct{})}
	a.view = hub.NewAnswerView(hub.AnswerPayload{}, func() { a.win.Hide() })
	a.view.SetOnHeight(func(h float32) {
		mygo.RunOnMain(func() {
			a.mu.Lock()
			defer a.mu.Unlock()
			height := min(800, int(math.Ceil(float64(h))))
			if absInt(height-a.height) > 2 {
				a.height = height
				a.positionLocked()
			}
		})
	})
	a.win = mygo.NewWindow(mygo.WindowOptions{Title: "AI result", Width: 800, Height: 800, Panel: true, Frameless: true, DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true, Transparent: true, BackgroundColor: "#00000000", DisableShadow: true, AlwaysOnTop: true, SkipTaskbar: true, Hidden: true, Content: ui.View(a.view.View)})
	a.win.SetVisibleOnAllWorkspaces(true)
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if appQuitting.Load() {
			return
		}
		e.PreventDefault()
		a.win.Hide()
	})
	mygo.App.OnQuit(func() { close(a.done) })
	go func() {
		timer := time.NewTicker(100 * time.Millisecond)
		defer timer.Stop()
		for {
			select {
			case <-a.done:
				return
			case <-timer.C:
				if !a.win.IsVisible() {
					continue
				}
				a.mu.Lock()
				display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
				if display.ID != a.displayID {
					a.positionLocked()
				}
				a.mu.Unlock()
			}
		}
	}()
	return a
}
func (a *answerWindow) Show(payload hub.AnswerPayload) {
	mygo.RunOnMain(func() {
		a.win.Update(func() { a.view.SetPayload(payload) })
		a.mu.Lock()
		a.height = 800
		a.positionLocked()
		a.mu.Unlock()
		setAnswerPanelLevel(a.win)
		// On macOS ShowInactive orders across applications, even while SayRel
		// is hidden; then give this panel the keyboard. Show alone only uses
		// makeKeyAndOrderFront and can leave a background panel occluded.
		a.win.ShowInactive()
		a.win.Focus()
	})
}
func (a *answerWindow) positionLocked() {
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	area := display.WorkArea
	a.displayID = display.ID
	width := min(800, area.Width)
	height := min(a.height, max(1, area.Height-20))
	a.win.SetBounds(mygo.Rectangle{X: area.X + (area.Width-width)/2, Y: area.Y + area.Height - 20 - height, Width: width, Height: height})
}
func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
