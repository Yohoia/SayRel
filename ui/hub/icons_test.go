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

func TestNavIcon(t *testing.T) {
	for _, route := range []Route{
		RouteHome, RouteProviders, RouteHistory, RouteDictionary, RouteSettings, RouteAbout,
	} {
		if navIcon(route) == nil {
			t.Errorf("navIcon(%q) is nil", route)
		}
	}
}
