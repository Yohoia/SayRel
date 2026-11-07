package app

import (
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

const hubMinWidth, hubMinHeight = 988, 685 // Typeless Zp.getWindowOptions.
const hubSizeKey = "SayRel"

// restoreHubGeometry ports pa.get: accept a visible window or its titlebar
// center, require the saved display still to exist, and enforce the minimum.
func restoreHubGeometry(saved settings.WindowGeometry, displays []mygo.Display) (mygo.Rectangle, bool) {
	r := saved.WindowRect
	if r.Width < hubMinWidth || r.Height < hubMinHeight {
		return mygo.Rectangle{}, false
	}
	visible, displayPresent := false, saved.DisplayBounds == nil
	for _, display := range displays {
		d := display.Bounds
		if saved.DisplayBounds != nil && *saved.DisplayBounds == (settings.WindowRect{X: d.X, Y: d.Y, Width: d.Width, Height: d.Height}) {
			displayPresent = true
		}
		inside := r.X >= d.X && r.Y >= d.Y && r.X+r.Width <= d.X+d.Width && r.Y+r.Height <= d.Y+d.Height
		titleX, titleY := r.X+r.Width/2, r.Y+24
		titleVisible := titleX >= d.X && titleX < d.X+d.Width && titleY >= d.Y && titleY < d.Y+d.Height
		visible = visible || inside || titleVisible
	}
	return mygo.Rectangle{X: r.X, Y: r.Y, Width: r.Width, Height: r.Height}, visible && displayPresent
}

func observeHubGeometry(window *mygo.Window, store *settings.Store) {
	var pending *time.Timer
	closing := false
	save := func() {
		if window.IsMinimized() || window.IsFullScreen() {
			return
		}
		next := store.Get()
		if next.WindowSizeMap == nil {
			next.WindowSizeMap = map[string]settings.WindowGeometry{}
		}
		bounds := window.Bounds()
		display := mygo.Screen.DisplayMatching(bounds).Bounds
		value := next.WindowSizeMap[hubSizeKey]
		if !window.IsMaximized() {
			value.WindowRect = settings.WindowRect{X: bounds.X, Y: bounds.Y, Width: bounds.Width, Height: bounds.Height}
		}
		value.IsMaximized = window.IsMaximized()
		value.DisplayBounds = &settings.WindowRect{X: display.X, Y: display.Y, Width: display.Width, Height: display.Height}
		next.WindowSizeMap[hubSizeKey] = value
		if err := store.Save(next); err != nil {
			log.Println("window geometry:", err)
		}
	}
	changed := func() {
		if closing {
			return
		}
		if pending != nil {
			pending.Stop()
		}
		pending = time.AfterFunc(time.Second, func() {
			mygo.RunOnMain(func() {
				if !closing {
					save()
				}
			})
		})
	}
	window.OnResize(changed)
	window.OnMove(changed)
	window.OnClose(func(*mygo.CloseEvent) {
		if pending != nil {
			pending.Stop()
		}
		save()
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		closing = true
		if pending != nil {
			pending.Stop()
		}
		save()
	})
}
