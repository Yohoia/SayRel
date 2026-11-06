package app

import (
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

var answerPanelLevel = sync.OnceValue(func() int {
	// CoreGraphics CGWindowLevel.h: kCGScreenSaverWindowLevelKey = 13.
	var levelForKey func(int32) int32
	purego.RegisterLibFunc(&levelForKey, purego.RTLD_DEFAULT, "CGWindowLevelForKey")
	return int(levelForKey(13)) + 1
})

// Typeless interactive-card createWindow (main.index.deobf.js:13898) and
// SayRel windows/secondary.ts use setAlwaysOnTop(true, "screen-saver", 1).
// mygo's AlwaysOnTop only uses NSFloatingWindowLevel, which can stay below
// other applications' floating UI. Call on the UI thread before each show.
func setAnswerPanelLevel(window *mygo.Window) {
	objc.ID(window.NativeHandle()).Send(objc.RegisterName("setLevel:"), answerPanelLevel())
}
