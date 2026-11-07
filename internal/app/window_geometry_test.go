package app

import (
	"testing"

	"github.com/egoist/mygo"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

func TestHubGeometryRejectsDisconnectedDisplaysAndLostTitlebars(t *testing.T) {
	display := mygo.Display{Bounds: mygo.Rectangle{Width: 1920, Height: 1080}}
	for _, test := range []struct {
		name         string
		x, y, w, h   int
		savedDisplay *settings.WindowRect
		valid        bool
	}{
		{"normal", 100, 100, 1080, 750, nil, true},
		{"partly offscreen with accessible titlebar", -100, 100, 1080, 750, nil, true},
		{"titlebar offscreen", 100, -100, 1080, 750, nil, false},
		{"removed screen", 2100, 100, 1080, 750, nil, false},
		{"below original minimum", 100, 100, 987, 684, nil, false},
		{"display geometry changed", 100, 100, 1080, 750, &settings.WindowRect{Width: 2560, Height: 1440}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			saved := settings.WindowGeometry{WindowRect: settings.WindowRect{X: test.x, Y: test.y, Width: test.w, Height: test.h}, DisplayBounds: test.savedDisplay}
			_, ok := restoreHubGeometry(saved, []mygo.Display{display})
			if ok != test.valid {
				t.Fatalf("restore=%v, want %v", ok, test.valid)
			}
		})
	}
}
