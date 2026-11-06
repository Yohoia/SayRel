package app

import (
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

// Bindings use the same service order as SayRel/hotkeys.ts. Releases use
// the original pressed combination even if its binding was edited meanwhile.
func resolveShortcut(s settings.Settings, combination string) (recording.Mode, settings.ShortcutBinding, bool) {
	for _, entry := range []struct {
		key  string
		mode recording.Mode
	}{
		{"shortcut", recording.ModeVoiceTranscript}, {"translationShortcut", recording.ModeTranslation}, {"askAnythingShortcut", recording.ModeAskAnything},
	} {
		for _, binding := range settings.BindingsFor(s, entry.key) {
			if binding.Accelerator == combination {
				return entry.mode, binding, true
			}
		}
	}
	return "", settings.ShortcutBinding{}, false
}

// hubShortcutKeys maps the hub's feature keys to the settings fields.
var hubShortcutKeys = map[string]string{"dictate": "shortcut", "translate": "translationShortcut", "ask": "askAnythingShortcut"}

func hubShortcutBindings(s settings.Settings) map[string][]string {
	out := make(map[string][]string, len(hubShortcutKeys))
	for hubKey, key := range hubShortcutKeys {
		out[hubKey] = settings.Accelerators(s, key)
	}
	return out
}

func shortcutTargets(s settings.Settings) []string {
	values := []string{"Escape"}
	for _, key := range settings.ShortcutKeys {
		values = append(values, settings.Accelerators(s, key)...)
	}
	return values
}

// Typeless De() uses the first enabled binding, omitting disabled features.
func floatingShortcuts(s settings.Settings) [3]string {
	var shortcuts [3]string
	for i, key := range []string{"shortcut", "translationShortcut", "askAnythingShortcut"} {
		if values := settings.Accelerators(s, key); len(values) > 0 {
			shortcuts[i] = values[0]
		}
	}
	return shortcuts
}
