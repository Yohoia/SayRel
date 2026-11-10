package app

import (
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/native"
	"github.com/yohoia/mygo-sayrel/ui/floating"
)

// floatingUI owns the floating-bar window and drives its capsule through
// the recording lifecycle. Field updates go through win.Update so the view
// reads them on the UI thread; the FFT band is polled from the native layer
// in a goroutine and applied through the same Update path.
type floatingUI struct {
	bar *floating.Bar
	win *mygo.Window

	gen            atomic.Uint64
	expanded       atomic.Bool
	alertActive    atomic.Bool
	noticeActive   atomic.Bool
	noticeGen      atomic.Uint64
	learnedMu      sync.Mutex
	pendingLearned []learnedBatch
	idle           atomic.Bool
	handsFree      atomic.Bool

	hoverMu sync.Mutex
	hover   hoverTrack

	actions floatingActions

	waveMu sync.Mutex
	waveCh chan struct{}

	progressMu sync.Mutex
	progressCh chan struct{}

	positionMu   sync.Mutex
	lastDisplay  int64
	lastExpanded bool
}

// floatingActions routes capsule clicks and hands-free controls to the
// recording controller in main.
type floatingActions struct {
	start      func()
	cancel     func()
	finish     func()
	retry      func()
	providers  func(floating.IssueService)
	microphone func()
	// microphoneHelp is ho()'s Get help action.
	microphoneHelp      func()
	settings            func()
	translationSettings func()
}

// hoverTrack is the floating bar's pointer-hover bookkeeping, polled by
// positionLoop every 100ms in place of the original renderer pointer events.
type hoverTrack struct {
	over  bool
	since time.Time
	tipOn bool
}

func newFloatingUI(actions floatingActions) *floatingUI {
	f := &floatingUI{bar: &floating.Bar{}}
	f.actions = actions
	f.win = mygo.NewWindow(mygo.WindowOptions{
		Title:             "SayRel",
		Width:             750,
		Height:            500,
		Panel:             true,
		Frameless:         true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		Transparent:       true,
		BackgroundColor:   "#00000000",
		DisableShadow:     true,
		AlwaysOnTop:       true,
		SkipTaskbar:       true,
		Hidden:            true,
		Content:           ui.View(f.bar.View),
	})
	f.win.SetIgnoreMouseEvents(true)
	f.win.SetVisibleOnAllWorkspaces(true)
	f.bar.SetActions(f.onAlertAction, f.onAlertDismiss)
	f.bar.SetCallbacks(
		func() {
			if f.actions.start != nil {
				f.actions.start()
			}
		},
		func() {
			if f.actions.cancel != nil {
				f.actions.cancel()
			}
		},
		func() {
			if f.actions.finish != nil {
				f.actions.finish()
			}
		},
	)
	go f.positionLoop()
	f.hide()
	return f
}

func (f *floatingUI) set(fn func(*floating.Bar)) {
	f.win.Update(func() { fn(f.bar) })
}

// setExpanded mirrors the original setExpanded: the window is always a
// transparent, click-through overlay pinned to the cursor's display; it
// expands to the 750x500 bar when active. Idle keeps the overlay expanded so
// the opacity-0 capsule stays hoverable for click-to-start.
func (f *floatingUI) setExpanded(v bool) {
	if f.expanded.Swap(v) == v {
		return
	}
	f.reposition()
	if v {
		f.win.ShowInactive()
	} else {
		f.win.SetIgnoreMouseEvents(true)
	}
}

// positionLoop mirrors the original 100ms mouse tracker: it follows the
// cursor to whichever display the pointer is on.
func (f *floatingUI) positionLoop() {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		f.reposition()
		f.updateMouseRegion()
	}
}

// updateMouseRegion mirrors the original mouse detector: the transparent
// window stays click-through except while the cursor is over the alert card
// or the capsule.
func (f *floatingUI) updateMouseRegion() {
	if !f.expanded.Load() {
		cursor := mygo.Screen.CursorScreenPoint()
		d := mygo.Screen.DisplayNearestPoint(cursor)
		x, y, w, h := floatingBarBounds(d.WorkArea, true)
		if f.idle.Load() && contains(ui.Rect{X: float32(w-40) / 2, Y: float32(h - 14), W: 40, H: 6}, cursor, x, y) {
			f.setExpanded(true)
			f.updateHover(true)
		}
		return
	}
	wx, wy := f.win.Position()
	cursor := mygo.Screen.CursorScreenPoint()
	alertRect := f.bar.AlertRect()
	pillRect := f.bar.PillRect()

	overAlert := (f.alertActive.Load() || f.noticeActive.Load()) && contains(alertRect, cursor, wx, wy)
	overPill := contains(pillRect, cursor, wx, wy)

	f.win.SetIgnoreMouseEvents(!(overAlert || overPill))

	if f.idle.Load() {
		f.updateHover(overPill && !overAlert)
	}
}

// contains reports whether the screen-space cursor falls inside rect, which
// is window-local.
func contains(rect ui.Rect, cursor mygo.Point, wx, wy int) bool {
	if rect.W <= 0 || rect.H <= 0 {
		return false
	}
	return cursor.X >= wx+int(rect.X) && cursor.X <= wx+int(rect.X+rect.W) &&
		cursor.Y >= wy+int(rect.Y) && cursor.Y <= wy+int(rect.Y+rect.H)
}

// updateHover mirrors App.tsx's pointer enter/leave on the capsule: idle
// toggles between idle-hidden and hover, and 250ms of hover reveals the
// "Click to start dictating" tooltip.
func (f *floatingUI) updateHover(over bool) {
	var status floating.Status
	var tip bool
	var apply bool

	f.hoverMu.Lock()
	if over {
		if !f.hover.over {
			f.hover.over = true
			f.hover.since = time.Now()
			f.hover.tipOn = false
			status, apply = floating.StatusHover, true
		} else if !f.hover.tipOn && time.Since(f.hover.since) >= 250*time.Millisecond {
			f.hover.tipOn = true
			status, tip, apply = floating.StatusHover, true, true
		}
	} else if f.hover.over {
		f.hover.over = false
		f.hover.tipOn = false
		status, apply = floating.StatusIdleHidden, true
	}
	f.hoverMu.Unlock()

	if apply {
		f.set(func(b *floating.Bar) { b.Status = status; b.ShowHoverTip = tip })
		if !over {
			f.collapseWhenIdle()
		}
	}
}

// reposition moves the window to the cursor's display using the original
// expanded/collapsed geometry. It skips the native call when nothing
// changed.
func (f *floatingUI) reposition() {
	cursor := mygo.Screen.CursorScreenPoint()
	display := mygo.Screen.DisplayNearestPoint(cursor)
	expanded := f.expanded.Load()

	f.positionMu.Lock()
	defer f.positionMu.Unlock()
	if display.ID == f.lastDisplay && expanded == f.lastExpanded {
		return
	}
	f.lastDisplay = display.ID
	f.lastExpanded = expanded

	x, y, w, h := floatingBarBounds(display.WorkArea, expanded)
	f.win.SetBounds(mygo.Rectangle{X: x, Y: y, Width: w, Height: h})
}

// floatingBarBounds mirrors moveWindowToDisplay: expanded centers the
// 750x500 bar near the bottom of the work area, collapsed pins a 1x1 point
// to its top-left corner.
func floatingBarBounds(area mygo.Rectangle, expanded bool) (x, y, w, h int) {
	const barWidth, barHeight, collapsedSize = 750, 500, 1
	if !expanded {
		return area.X, area.Y, collapsedSize, collapsedSize
	}
	centerX := int(math.Floor(float64(area.X) + float64(area.Width-barWidth)/2))
	bottomY := area.Y + area.Height - barHeight
	return centerX, bottomY, barWidth, barHeight
}

// showIssue displays a recording issue as its Typeless alert and closes it
// after that alert's duration, like the Wi timer (hide on elapse for type
// "error").
func (f *floatingUI) showIssue(issue *floating.Issue) {
	f.showIssueOnly(issue)
	if issue == nil {
		return
	}
	gen := f.gen.Load()
	time.AfterFunc(floating.AlertContent(*issue).Duration, func() {
		if f.gen.Load() == gen {
			f.hide()
		}
	})
}

func (f *floatingUI) showIssueOnly(issue *floating.Issue) {
	f.stopWaveform()
	f.stopProgress()
	f.gen.Add(1)
	f.alertActive.Store(true)
	f.idle.Store(false)
	f.set(func(b *floating.Bar) {
		b.Status = floating.StatusError
		b.Partial = ""
		b.Issue = issue
		b.ActionBusy = false
		b.ActionError = ""
	})
	f.setExpanded(true)
}

// onAlertDismiss is the alert's close/cancel action: return to the idle bar.
func (f *floatingUI) onAlertDismiss() {
	f.hide()
}

// Provider and microphone issues open their actual configuration screens.
func (f *floatingUI) onAlertAction() {
	issue := f.bar.Issue
	if issue != nil {
		switch {
		case issue.Kind == floating.IssueProviderSetup && f.actions.providers != nil:
			f.actions.providers(issue.Service)
			f.hide()
			return
		case issue.Kind == floating.IssueTranslationTarget && f.actions.translationSettings != nil:
			f.actions.translationSettings()
			f.hide()
			return
		case issue.Kind == floating.IssueNoSpeech && f.actions.settings != nil:
			// Typeless so() footer: Kt() opens the settings modal; closeOnAction.
			f.actions.settings()
			f.hide()
			return
		case issue.Kind == floating.IssueMicrophone:
			// ho(): Get help opens the troubleshooting page, otherwise
			// permission:request microphone (ask, else open System Settings).
			if issue.MicrophoneUnavailable {
				if f.actions.microphoneHelp != nil {
					f.actions.microphoneHelp()
				}
			} else if f.actions.microphone != nil {
				f.actions.microphone()
			}
			f.hide()
			return
		case issue.CanRetry && f.actions.retry != nil:
			f.actions.retry()
			return
		case issue.Kind == floating.IssueProcessing && f.actions.start != nil:
			f.actions.start()
			return
		}
	}
}

func (f *floatingUI) showStarting() {
	f.stopWaveform()
	f.stopProgress()
	f.alertActive.Store(false)
	f.noticeActive.Store(false)
	f.noticeGen.Add(1)
	f.idle.Store(false)
	f.gen.Add(1)
	f.set(func(b *floating.Bar) {
		b.LearnedNotice = nil
		b.Status = floating.StatusStartingMicrophone
		b.MicrophoneDevice = ""
		b.Countdown = ""
		b.Progress = 0
		b.Bars = nil
		b.Partial = ""
		b.Issue = nil
		b.ActionBusy = false
		b.ActionError = ""
		b.ShowHoverTip = false
	})
	f.setExpanded(true)
}

func (f *floatingUI) showRecording(handsFree bool) {
	status := floating.StatusRecording
	if handsFree {
		status = floating.StatusHandsFree
	}
	f.handsFree.Store(handsFree)
	f.set(func(b *floating.Bar) { b.Status = status })
	f.startWaveform()
}

// showLongPressing mirrors the long-pressing phase: cancel any recording and
// show the "Tap to start. Tap again to finish recording." bubble while the
// key stays held.
func (f *floatingUI) showLongPressing() {
	f.stopWaveform()
	f.stopProgress()
	f.alertActive.Store(true)
	f.idle.Store(false)
	f.gen.Add(1)
	f.set(func(b *floating.Bar) {
		b.Status = floating.StatusLongPressing
		b.Partial = ""
		b.Issue = nil
		b.Countdown = ""
		b.ShowHoverTip = false
	})
	f.setExpanded(true)
}

func (f *floatingUI) showProcessing() {
	f.stopWaveform()
	f.idle.Store(false)
	f.gen.Add(1)
	status := floating.StatusRecordingDictating
	if f.handsFree.Load() {
		status = floating.StatusHandsFreeDictating
	}
	f.set(func(b *floating.Bar) {
		b.Status = status
		b.Progress = 0
		b.Countdown = ""
		b.Bars = nil
	})
}

// finishProcessing mirrors useProcessingAnimation's tail: hold the capsule at
// 100% for 350ms before returning to idle.
func (f *floatingUI) finishProcessing() {
	f.stopProgress()
	gen := f.gen.Add(1)
	status := floating.StatusRecordingDictating
	if f.handsFree.Load() {
		status = floating.StatusHandsFreeDictating
	}
	f.set(func(b *floating.Bar) {
		b.Status = status
		b.Progress = 100
		b.Bars = nil
		b.Partial = ""
	})
	time.AfterFunc(350*time.Millisecond, func() {
		if f.gen.Load() == gen {
			f.hide()
		}
	})
}

func (f *floatingUI) hide() {
	f.stopWaveform()
	f.stopProgress()
	f.alertActive.Store(false)
	f.gen.Add(1)
	f.idle.Store(true)
	f.hoverMu.Lock()
	f.hover = hoverTrack{}
	f.hoverMu.Unlock()
	f.set(func(b *floating.Bar) {
		b.Status = floating.StatusIdleHidden
		b.Partial = ""
		b.Issue = nil
		b.Countdown = ""
		b.ShowHoverTip = false
		b.Mode = ""
	})
	f.tryShowPendingLearned()
	f.collapseWhenIdle()
}

func (f *floatingUI) collapseWhenIdle() {
	gen := f.gen.Load()
	time.AfterFunc(250*time.Millisecond, func() {
		f.hoverMu.Lock()
		over := f.hover.over
		f.hoverMu.Unlock()
		if f.gen.Load() == gen && f.idle.Load() && !over && !f.noticeActive.Load() {
			f.setExpanded(false)
		}
	})
}

// setLiveTranscript changes presentation only. Partial results continue to
// arrive while hidden, so enabling the preview during recording is immediate.
func (f *floatingUI) setLiveTranscript(enabled bool) {
	f.set(func(b *floating.Bar) { b.ShowLiveTranscript = enabled })
}

// setPartial stores the display-ready live transcript, keeping the last 240
// Unicode code points exactly like the original renderer's slice(-240).
func (f *floatingUI) setPartial(text string) {
	text = lastRunes(text, 240)
	f.set(func(b *floating.Bar) { b.Partial = text })
}

// setCountdown stores the MM:SS countdown shown during the final minute.
func (f *floatingUI) setCountdown(text string) {
	f.set(func(b *floating.Bar) { b.Countdown = text })
}

func lastRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}

func (f *floatingUI) startWaveform() {
	f.waveMu.Lock()
	if f.waveCh != nil {
		f.waveMu.Unlock()
		return
	}
	ch := make(chan struct{})
	f.waveCh = ch
	gen := f.gen.Load()
	wave := floating.NewWaveform(38, 2, 2)
	f.waveMu.Unlock()

	go func() {
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		started, lastVolume := time.Now(), time.Now()
		volume := float32(0)
		for {
			select {
			case <-ch:
				return
			case <-t.C:
				bars := wave.Tick(time.Now(), float64(native.AudioBand()))
				if time.Since(started) >= 100*time.Millisecond && time.Since(lastVolume) >= 30*time.Millisecond {
					volume = floating.ModeVolume(volume, native.AudioLevel())
					lastVolume = time.Now()
				}
				f.set(func(b *floating.Bar) {
					if f.gen.Load() == gen {
						b.Bars = bars
						b.Volume = volume
					}
				})
			}
		}
	}()
}

func (f *floatingUI) stopWaveform() {
	f.waveMu.Lock()
	ch := f.waveCh
	f.waveCh = nil
	f.waveMu.Unlock()
	if ch != nil {
		close(ch)
	}
}

func (f *floatingUI) startProgress() {
	f.progressMu.Lock()
	if f.progressCh != nil {
		f.progressMu.Unlock()
		return
	}
	ch := make(chan struct{})
	f.progressCh = ch
	gen := f.gen.Load()
	f.progressMu.Unlock()

	started := time.Now()
	go func() {
		t := time.NewTicker(50 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ch:
				return
			case <-t.C:
				p := floating.ProcessingProgress(time.Since(started).Seconds())
				f.set(func(b *floating.Bar) {
					if f.gen.Load() == gen {
						b.Progress = p
					}
				})
			}
		}
	}()
}

func (f *floatingUI) stopProgress() {
	f.progressMu.Lock()
	ch := f.progressCh
	f.progressCh = nil
	f.progressMu.Unlock()
	if ch != nil {
		close(ch)
	}
}
