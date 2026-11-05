package hub

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/egoist/mygo/ui"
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
	if strings.HasPrefix(c.Locale(), "zh") {
		return chinese
	}
	return english
}

func guideT(c *ui.Context, key string) string {
	locale := "en"
	if strings.HasPrefix(c.Locale(), "zh") {
		locale = "zh-CN"
	}
	value := guideLocales[locale][key]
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

// The samples and editable/read-only targets are ported from SayRel's
// featureTourContent.ts. They are instructions to read, never fake results.
func practiceExample(feature string, index int, chinese bool) practiceContent {
	language := 0
	if chinese {
		language = 1
	}
	dictate := [][2]string{
		{"Um, hey, can we, like, move the standup to 9? Uh, actually no, 9 doesn’t really work for me, so, yeah, let’s just do 9:30.", "嗯，我们能把站会改到九点吗？呃，不对，九点我不太方便，还是改到九点半吧。"},
		{"Hi Sarah, just wanted to let you know that my new phone number is 4081234567. Thanks, Jack. Oh, and Sara is spelled S-A-R-A, without an H.", "你好，Sarah，我的新电话号码是 4081234567。谢谢，Jack。哦，对了，Sara 的拼写是 S-A-R-A，没有 H。"},
		{"My reading list includes The Great Gatsby, um, I can’t remember the name, the first Harry Potter book, and Sapiens.", "我的阅读清单包括《了不起的盖茨比》，嗯，想不起名字了，哈利·波特的第一本，还有《人类简史》。"},
		{"Okay, a few things before Friday. First check in online, then pack the big suitcase, and book the airport parking. Actually, book the parking first, the cheap spots always go fast. Oh, and the suitcase, it’s only two nights, so the carry-on’s plenty.", "周五之前有几件事。先网上值机，再收拾大行李箱，然后预订机场停车位。等等，先订停车位，便宜的位置很快就没了。行李箱的话，只住两晚，带登机箱就够了。"},
	}
	if feature == "dictate" {
		return practiceContent{prompt: dictate[min(index, 3)][language]}
	}
	if feature == "translate" {
		return practiceContent{prompt: [2]string{"Here’s the product info, the price is 9 dollars, the size is 30, and we offer free returns.", "这是产品信息，价格是九美元，尺寸是三十，我们提供免费退货。"}[language]}
	}
	questions := [][2]string{
		{"Rewrite it into a viral Twitter post with a confident tone, emojis, and hashtags.", "把这段文字改写成一条自信、有吸引力的社交媒体帖子，加上表情和话题标签。"},
		{"Translate the selected text to English.", "把选中的文字翻译成中文。"},
		{"What’s the latest AI news today?", "今天有哪些值得关注的人工智能新闻？"},
	}
	result := practiceContent{prompt: questions[min(index, 2)][language]}
	if index == 0 {
		result.selected = [2]string{"Sayrel lets you speak naturally and turns your words into polished messages, emails, and documents that read like you carefully typed them in real time.", "Sayrel 让你自然地说话，实时将语音转成得体的消息、邮件和文档，让表达像认真打字一样清晰。"}[language]
	}
	if index == 1 {
		result.selected = "日本一高くそびえる富士山は日本人にとって神聖な存在です。古くから「信仰の対象」として、日本人の自然観に大きな影響を与えてきました。"
	}
	return result
}
