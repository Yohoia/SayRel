package main

import (
	_ "embed"
	"log"

	"github.com/yohoia/mygo-sayrel/internal/app"
)

// The Figma 36px wrapper keeps its 32px logo at 16pt in mygo's 18pt tray slot.
//
//go:embed resources/tray-mygo@2x.png
var trayIcon []byte

//go:embed resources/icon.png
var dockIcon []byte

func main() {
	if err := app.Run(app.Icons{Tray: trayIcon, Dock: dockIcon}); err != nil {
		log.Fatal(err)
	}
}
