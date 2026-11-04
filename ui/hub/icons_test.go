package hub

import "testing"

func TestReferenceIconsLoad(t *testing.T) {
	for _, name := range []string{
		"home", "history", "dictionary", "settings", "sparkle", "help",
		"search", "close", "more", "trash", "copy", "mic",
	} {
		if referenceIcons[name] == nil {
			t.Errorf("icon %q not loaded", name)
		}
	}
}

// TestModalMenuIcons checks every settings-modal entry and the shell's
// fixed icons resolve, since a missing name renders nothing.
func TestModalMenuIcons(t *testing.T) {
	for _, e := range modalMenu {
		if referenceIcons[e.icon] == nil {
			t.Errorf("menu %q icon %q not loaded", e.menu, e.icon)
		}
	}
	for _, name := range []string{"user", "bolt", "shield", "check", "personal"} {
		if referenceIcons[name] == nil {
			t.Errorf("icon %q not loaded", name)
		}
	}
}
