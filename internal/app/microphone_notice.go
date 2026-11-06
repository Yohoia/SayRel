package app

import "github.com/yohoia/mygo-sayrel/ui/hub"

// Typeless Hf.startRecording compares the configured/resolved device ID
// with the previous successful recording and shows ra() only on a change.
// Its recorder actor lives across sessions; previews do not call this hook.
type microphoneNotice struct{ lastDevice string }

func (m *microphoneNotice) started(configured string, devices []hub.MicDevice) string {
	var selected *hub.MicDevice
	for i := range devices {
		if configured != "" && devices[i].ID == configured {
			selected = &devices[i]
			break
		}
		if devices[i].Default {
			selected = &devices[i]
		}
	}
	if selected == nil || selected.ID == "" || selected.Label == "" || selected.ID == m.lastDevice {
		return ""
	}
	m.lastDevice = selected.ID
	return selected.Label
}
