package hub

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/locale"
)

// Copied from the extracted Typeless en/zh-CN onboarding catalogs. Hosted
// privacy promises, accounts, surveys and billing are not used by these views.
//
//go:embed guide-locales.json
var guideLocaleJSON []byte
var guideLocales = func() map[string]map[string]string {
	var result map[string]map[string]string
	if err := json.Unmarshal(guideLocaleJSON, &result); err != nil {
		panic(err)
	}
	return result
}()

func guideText(c *ui.Context, english, chinese string) string {
	if locale.Canonical(c.Locale()) == "zh-CN" {
		return chinese
	}
	return locale.Literal(c.Locale(), english, english)
}

func guideT(c *ui.Context, key string) string {
	value := locale.Text(c.Locale(), "onboarding__"+key)
	if value == "" {
		value = guideLocales["en"][key]
	}
	return strings.NewReplacer("<0>", "", "</0>", "", "<1>", "", "</1>", "").Replace(value)
}

func guideName(c *ui.Context, feature string) string {
	switch feature {
	case "translate":
		return guideText(c, "Translate", "翻译")
	case "ask":
		return guideText(c, "Ask anything", "问任何问题")
	default:
		return guideText(c, "Dictate", "口述")
	}
}

type practiceContent struct{ prompt, selected string }

// DyuUATRn.js Qo/Yo/Fo: original bundled fallback examples. The hosted
// /app/get_onboarding_copy_config overrides are unavailable to local providers.
//
//go:embed onboarding-examples.json
var exampleJSON []byte
var onboardingExamples = func() map[string]string {
	var result map[string]string
	if err := json.Unmarshal(exampleJSON, &result); err != nil {
		panic(err)
	}
	return result
}()

func practiceExample(feature string, index int, languageCode string) practiceContent {
	examples := onboardingExamples
	if feature == "dictate" {
		keys := []string{"DICTATION_EXAMPLE_1_MESSAGE", "DICTATION_EXAMPLE_2_MESSAGE", "DICTATION_EXAMPLE_3_MESSAGE", "DICTATION_EXAMPLE_4_MESSAGE"}
		return practiceContent{prompt: examples[keys[min(index, 3)]]}
	}
	if feature == "translate" {
		return practiceContent{prompt: examples["TRANSLATION_MODE_EXAMPLE_1_MESSAGE"]}
	}
	switch index {
	case 0:
		return practiceContent{prompt: examples["ASK_ANYTHING_HELP_ME_WRITE_COMMAND"]}
	case 1:
		return practiceContent{prompt: examples["ASK_ANYTHING_EXAMPLE_1_COMMAND"], selected: examples["ASK_ANYTHING_EXAMPLE_1_SELECTED_TEXT"]}
	case 2:
		if strings.HasPrefix(languageCode, "ja") {
			return practiceContent{prompt: "日本語に翻訳して", selected: examples["FUJI_EN"]}
		}
		return practiceContent{prompt: examples["ASK_ANYTHING_EXAMPLE_2_COMMAND"], selected: examples["FUJI_JA"]}
	default:
		return practiceContent{prompt: examples["ASK_ANYTHING_EXAMPLE_3_COMMAND"]}
	}
}
