package main

import (
	"slices"
	"testing"

	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/internal/settings"
)

func TestShortcutBindingsFollowSavedSettings(t *testing.T) {
	s := settings.Defaults()
	for _, tc := range []struct {
		key  string
		mode recording.Mode
	}{{"Fn", recording.ModeVoiceTranscript}, {"Fn+LeftShift", recording.ModeTranslation}, {"Fn+Space", recording.ModeAskAnything}} {
		mode, _, ok := resolveShortcut(s, tc.key)
		if !ok || mode != tc.mode {
			t.Fatal(tc.key, mode, ok)
		}
	}
	s.TranslationShortcut.Accelerator = "Cmd+Shift+T"
	if _, _, ok := resolveShortcut(s, "Fn+LeftShift"); ok {
		t.Fatal("stale binding")
	}
	if !slices.Contains(shortcutTargets(s), "Cmd+Shift+T") {
		t.Fatal("native shortcut targets not updated")
	}
	s.SetAccelerators("shortcut", []string{"Fn", "RightAlt"})
	if mode, _, ok := resolveShortcut(s, "RightAlt"); !ok || mode != recording.ModeVoiceTranscript {
		t.Fatal("additional binding not resolved", mode, ok)
	}
	if !slices.Contains(shortcutTargets(s), "RightAlt") {
		t.Fatal("additional binding not registered natively")
	}
	s.AskAnythingShortcut.Enabled = false
	if _, _, ok := resolveShortcut(s, "Fn+Space"); ok {
		t.Fatal("disabled binding active")
	}
}
