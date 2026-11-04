package hub

import "testing"

func TestAppearanceMapping(t *testing.T) {
	for mode, index := range map[string]int{
		AppearanceLight:  0,
		AppearanceDark:   1,
		AppearanceSystem: 2,
		"":               2,
	} {
		if got := appearanceIndex(mode); got != index {
			t.Errorf("appearanceIndex(%q) = %d, want %d", mode, got, index)
		}
	}
	for index, mode := range map[int]string{
		0:  AppearanceLight,
		1:  AppearanceDark,
		2:  AppearanceSystem,
		99: AppearanceSystem,
	} {
		if got := appearanceFromIndex(index); got != mode {
			t.Errorf("appearanceFromIndex(%d) = %q, want %q", index, got, mode)
		}
	}
}

func TestMicLabels(t *testing.T) {
	if got := transportLabel("builtin"); got == "" {
		t.Error("builtin transport label is empty")
	}
	if got := transportLabel(""); got != "" {
		t.Errorf("empty transport label = %q, want empty", got)
	}
	if got := autoMicLabel(SettingsView{MicDefaultLabel: "MacBook Pro Microphone"}); got == "自动检测" {
		t.Error("auto label lost the default device name")
	}
	if got := autoMicLabel(SettingsView{}); got != "自动检测" {
		t.Errorf("auto label without default = %q, want 自动检测", got)
	}
}
