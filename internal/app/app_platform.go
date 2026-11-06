package app

import (
	"encoding/json"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/yohoia/mygo-sayrel/internal/settings"
	"github.com/yohoia/mygo-sayrel/native"
	"github.com/yohoia/mygo-sayrel/ui/hub"
)

// accessibilitySettingsURL opens System Settings > Privacy & Security >
// Accessibility.
const accessibilitySettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

// applyAppearance maps the persisted color mode onto mygo's appearance
// source, which re-themes the hub window on the next frame.
func applyAppearance(mode settings.ColorMode) {
	switch mode {
	case settings.ColorModeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case settings.ColorModeDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// loadMicDevices reads the CoreAudio input devices from the native layer and
// returns them for the hub's microphone picker, along with the default
// device's label for the "Auto-detect (…)" option.
func loadMicDevices() ([]hub.MicDevice, string) {
	raw, err := native.AudioDevicesJSON()
	if err != nil {
		log.Println("audio devices:", err)
		return nil, ""
	}
	var items []struct {
		DeviceID  string `json:"deviceId"`
		Label     string `json:"label"`
		IsDefault bool   `json:"isDefault"`
		Transport string `json:"transport"`
	}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		log.Println("audio devices parse:", err)
		return nil, ""
	}
	out := make([]hub.MicDevice, 0, len(items))
	defaultLabel := ""
	for _, it := range items {
		out = append(out, hub.MicDevice{
			ID:        it.DeviceID,
			Label:     it.Label,
			Transport: it.Transport,
			Default:   it.IsDefault,
		})
		if it.IsDefault {
			defaultLabel = it.Label
		}
	}
	return out, defaultLabel
}

// buildTrayMenu keeps the four entries requested for the menu bar.
func buildTrayMenu(app *hub.App) *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{ID: "home", Label: "打开 SayRel", Click: func(*mygo.MenuItem, *mygo.Window) {
			app.SetRoute(hub.RouteHome)
			app.Show()
		}},
		{ID: "update", Label: "检查更新", Click: func(*mygo.MenuItem, *mygo.Window) {
			updater.CheckForUpdates()
		}},
		{ID: "settings", Label: "设置", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) {
			app.OpenMenu(hub.MenuSettings)
			app.Show()
		}},
		{ID: "quit", Label: "退出 SayRel", Role: mygo.RoleQuit},
	})
}
