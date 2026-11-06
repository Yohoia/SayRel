package app

import (
	"context"
	"log"
	"time"
)

type permissionState struct {
	microphone, accessibility bool
}

// Typeless JIU9bOLS.mjs m1 polls permission:request/check every 1000 ms.
// Its main process also restarts/stops the keyboard listener when AX trust
// changes (main.index.deobf.js:20479). All callbacks below run on the UI thread.
type permissionMonitor struct {
	read          func() permissionState
	publish       func(permissionState)
	startKeyboard func() error
	stopKeyboard  func()
	resetKeyboard func()
	previous      permissionState
	initialized   bool
}

func (p *permissionMonitor) refresh() {
	next := p.read()
	if p.initialized && next == p.previous {
		return
	}
	previous := p.previous
	p.previous, p.initialized = next, true
	p.publish(next)
	if next.accessibility != previous.accessibility {
		p.resetKeyboard()
		if next.accessibility {
			if err := p.startKeyboard(); err != nil {
				log.Println("keyboard after accessibility grant:", err)
			}
		} else {
			p.stopKeyboard()
		}
	}
}

func (p *permissionMonitor) watch(ctx context.Context, ticks <-chan time.Time, post func(func())) {
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case _, ok := <-ticks:
				if !ok {
					return
				}
				post(func() {
					if ctx.Err() == nil {
						p.refresh()
					}
				})
			}
		}
	}()
}
