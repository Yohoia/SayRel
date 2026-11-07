// Package locale uses Typeless 2.10.0's 58 original client/common catalogs.
// Provider-specific messages are supplied by the caller's English fallback.
package locale

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
)

//go:embed catalogs/*.json literal-keys.json
var resources embed.FS

var catalogs = map[string]map[string]string{}
var literalKeys map[string]string

func init() {
	files, err := resources.ReadDir("catalogs")
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		raw, err := resources.ReadFile("catalogs/" + file.Name())
		if err != nil {
			panic(err)
		}
		var doc map[string]map[string]string
		if err := json.Unmarshal(raw, &doc); err != nil {
			panic(err)
		}
		flat := map[string]string{}
		for namespace, entries := range doc {
			for key, value := range entries {
				value = strings.ReplaceAll(value, "Typeless", "SayRel")
				flat[namespace+":"+key] = value
				if namespace == "client" {
					flat[key] = value
				}
			}
		}
		catalogs[strings.TrimSuffix(file.Name(), ".json")] = flat
	}
	raw, err := resources.ReadFile("literal-keys.json")
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(raw, &literalKeys); err != nil {
		panic(err)
	}
}

// Supported keeps English first, matching the original fallback language.
func Supported() []string {
	result := []string{"en"}
	for code := range catalogs {
		if code != "en" {
			result = append(result, code)
		}
	}
	sort.Strings(result[1:])
	return result
}

func Canonical(code string) string {
	if _, ok := catalogs[code]; ok {
		return code
	}
	switch code {
	case "zh", "zh-Hans", "zh-Hans-CN":
		return "zh-CN"
	case "zh-Hant", "zh-Hant-TW":
		return "zh-TW"
	case "zh-Hant-HK":
		return "zh-HK"
	case "pt":
		return "pt-PT"
	case "ar":
		return "ar-SA"
	}
	if base, _, _ := strings.Cut(code, "-"); catalogs[base] != nil {
		return base
	}
	return "en"
}

func Text(code, key string) string {
	if value := catalogs[Canonical(code)][key]; value != "" {
		return value
	}
	return catalogs["en"][key]
}

// Literal maps existing UI literals to verified source keys. A missing key
// uses an explicit local adaptation fallback, never machine translation.
func Literal(code, value, fallback string) string {
	if key := literalKeys[value]; key != "" {
		if translated := Text(code, key); translated != "" {
			return translated
		}
	}
	return fallback
}
