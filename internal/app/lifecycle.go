package app

import (
	"log"
	"sync/atomic"

	"github.com/egoist/mygo"
	updaternative "github.com/egoist/mygo/plugins/updater/native"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

// Icons are embedded by the executable beside mygo's packaging resources.
type Icons struct {
	Tray []byte
	Dock []byte
}

// appQuitting lets windows that hide on close (hub, answer card) close for
// real during a quit: mygo's quit closes every window first and any refusal
// cancels it, which left Quit in the tray menu doing nothing.
var appQuitting atomic.Bool

// Run starts SayRel on the main OS thread and returns when it exits.
func Run(icons Icons) error {
	mygo.App.SetName("SayRel")
	// SayRel src/main/index.ts: a second launch quits and the running
	// instance opens the hub (OnSecondInstance below).
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { appQuitting.Store(true) })
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.Use(updaternative.Plugin)
	if err := hub.RegisterFonts(); err != nil {
		log.Println("fonts:", err)
	}

	mygo.App.WhenReady(func() { initializeApplication(icons) })

	return mygo.App.Run()
}
