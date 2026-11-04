package hub

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// These literal-string catalogs are not mygo/i18n catalogs. Declare their
// languages explicitly so App.SetLocale does not resolve Chinese to English.
func init() { mygo.App.SetLanguages("en", "zh-CN") }

// Source strings from Typeless's zh-CN/en catalogs, with the SayRel name.
//
//go:embed locale-en.json
var englishCatalogJSON []byte
var englishCatalog = func() map[string]string {
	var out map[string]string
	if err := json.Unmarshal(englishCatalogJSON, &out); err != nil {
		panic(err)
	}
	return out
}()

// Provider-specific text comes from SayRel's supplemental Chinese catalog.
//
//go:embed locale-zh.json
var chineseCatalogJSON []byte
var chineseCatalog = func() map[string]string {
	var out map[string]string
	if err := json.Unmarshal(chineseCatalogJSON, &out); err != nil {
		panic(err)
	}
	return out
}()

func localized(c *ui.Context, value string) string {
	if strings.HasPrefix(c.Locale(), "zh") {
		if translated, ok := chineseCatalog[value]; ok {
			return translated
		}
	}
	if strings.HasPrefix(c.Locale(), "en") {
		if translated, ok := englishCatalog[value]; ok {
			return translated
		}
		// Device names are runtime data, separate from the translated prefix.
		if suffix, ok := strings.CutPrefix(value, "自动检测 ("); ok {
			return englishCatalog["自动检测"] + " (" + suffix
		}
	}
	return value
}

func hubText(c *ui.Context, value string) ui.Element { return ui.Text(c, localized(c, value)) }
