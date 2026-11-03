package main

import (
	_ "embed"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/native"
)

//go:embed resources/tray.png
var trayIcon []byte

// debugInsertText is the fixed string M1 inserts into the foreground app.
const debugInsertText = "SayRel M1 插入测试"

// debugState drives the temporary M1 debug panel. It is replaced by the real
// floating bar in M3.
type debugState struct {
	recording atomic.Bool
	lastEvent atomic.Value // string
	level     atomic.Value // float32

	refreshMu sync.Mutex
	refreshCh chan struct{}
}

func (s *debugState) view(c *ui.Context) {
	t := c.Theme()
	status := "空闲（按住 Fn 开始）"
	if s.recording.Load() {
		status = "录音中…（松开 Fn 插入文本）"
	}
	perm := "未授权"
	if native.AccessibilityPermission(false) {
		perm = "已授权"
	}
	last, _ := s.lastEvent.Load().(string)
	level := float32(0)
	if v, ok := s.level.Load().(float32); ok {
		level = v
	}

	ui.Column(c).Fill().Center().Gap(10).Children(func() {
		ui.Text(c, "SayRel M1 调试").FontSize(20).Bold()
		ui.Textf(c, "状态：%s", status).FontSize(14)
		if s.recording.Load() {
			ui.Textf(c, "电平：%.2f", level).FontSize(12)
		}
		ui.Textf(c, "辅助功能：%s", perm).FontSize(12).TextColor(t.TextMuted)
		if last != "" {
			ui.Textf(c, "最近事件：%s", last).FontSize(12).TextColor(t.TextMuted)
		}
		if ui.Button(c.Key("request-permission"), "申请辅助功能权限").Clicked() {
			native.AccessibilityPermission(true)
		}
		ui.Text(c, "请在备忘录 / 浏览器 / VS Code 中测试").FontSize(11).TextColor(t.TextMuted)
	})
}

// startRefresh repaints the panel on a fixed cadence so the live level keeps
// moving while the Fn key is held. UI updates stay off the AVAudioEngine
// callback thread; the PCM callback only stores the latest level.
func (s *debugState) startRefresh(panel *mygo.Window) {
	s.refreshMu.Lock()
	if s.refreshCh != nil {
		s.refreshMu.Unlock()
		return
	}
	ch := make(chan struct{})
	s.refreshCh = ch
	s.refreshMu.Unlock()

	go func() {
		t := time.NewTicker(80 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ch:
				return
			case <-t.C:
				panel.Update(func() {})
			}
		}
	}()
}

func (s *debugState) stopRefresh() {
	s.refreshMu.Lock()
	ch := s.refreshCh
	s.refreshCh = nil
	s.refreshMu.Unlock()
	if ch != nil {
		close(ch)
	}
}

func main() {
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)

	mygo.App.WhenReady(func() {
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    trayIcon,
			ToolTip: "SayRel",
			Menu:    trayMenu(),
		})
		if err != nil {
			log.Println("tray:", err)
		}
		log.Printf("tray ready bounds=%+v accessibility=%v", tray.Bounds(), native.AccessibilityPermission(false))

		s := &debugState{}
		panel := mygo.NewWindow(mygo.WindowOptions{
			Title:   "SayRel 调试",
			Width:   360,
			Height:  220,
			Panel:   true,
			Hidden:  true,
			Content: ui.View(s.view),
		})

		unsub := native.KeyboardOnKey(func(e native.KeyEvent) {
			if e.Combination != "Fn" {
				return
			}
			panel.Update(func() {
				if e.Pressed {
					s.recording.Store(true)
					s.lastEvent.Store("Fn 按下")
				} else {
					s.recording.Store(false)
					s.lastEvent.Store("Fn 松开")
				}
			})
			if e.Pressed {
				panel.Show()
				if err := native.AudioStart("", func(_ []int16, level float32) {
					s.level.Store(level)
				}); err != nil {
					log.Println("audio:", err)
				}
				s.startRefresh(panel)
			} else {
				native.AudioStop()
				s.stopRefresh()
				panel.Hide()
				// Let the foreground app regain focus before pasting.
				time.AfterFunc(150*time.Millisecond, func() {
					if ret := native.InsertText(debugInsertText); ret != 0 {
						log.Println("insertText failed:", ret)
					}
				})
			}
		})
		_ = unsub

		if err := native.KeyboardStart(); err != nil {
			log.Println("keyboard:", err)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// accessibilitySettingsURL opens System Settings > Privacy & Security >
// Accessibility.
const accessibilitySettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

func accessibilityLabel() string {
	if native.AccessibilityPermission(false) {
		return "辅助功能权限：已授权"
	}
	return "辅助功能权限：未授权（点击授权）"
}

func trayMenu() *mygo.Menu {
	var menu *mygo.Menu
	menu = mygo.NewMenu([]*mygo.MenuItem{
		{
			ID:    "accessibility",
			Label: accessibilityLabel(),
			Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				if native.AccessibilityPermission(false) {
					return
				}
				// macOS shows the system prompt only once per app; after that
				// the call is silent, so also open the settings pane.
				native.AccessibilityPermission(true)
				if err := mygo.Shell.OpenExternal(accessibilitySettingsURL); err != nil {
					log.Println("open accessibility settings:", err)
				}
				go watchAccessibility(menu)
			},
		},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	return menu
}

// watchAccessibility refreshes the tray label once the user grants access,
// giving up after two minutes.
func watchAccessibility(menu *mygo.Menu) {
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(time.Second)
		if native.AccessibilityPermission(false) {
			break
		}
	}
	if item := menu.ItemByID("accessibility"); item != nil {
		item.SetLabel(accessibilityLabel())
	}
}
