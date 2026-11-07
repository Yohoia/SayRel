package hub

import (
	"embed"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// Original Hy1 assets, not substitute icons.
//
//go:embed assets/use-case-*
var useCaseAssets embed.FS
var useCaseSVG = map[string]*ui.SVG{}
var useCaseImages = map[string]ui.ImageSource{}

func init() {
	entries, _ := useCaseAssets.ReadDir("assets")
	for _, entry := range entries {
		name := entry.Name()
		key := strings.TrimSuffix(strings.TrimPrefix(name, "use-case-"), ".svg")
		raw, err := useCaseAssets.ReadFile("assets/" + name)
		if err != nil {
			panic(err)
		}
		if strings.HasSuffix(name, ".svg") {
			useCaseSVG[key] = ui.MustParseSVG(raw)
		} else {
			image, err := ui.DecodeImage(raw)
			if err != nil {
				panic(err)
			}
			useCaseImages[strings.TrimSuffix(strings.TrimPrefix(name, "use-case-"), ".webp")] = image
		}
	}
}

type homeUseCase struct{ key, name, description, url, application string }

var homeUseCaseData = []homeUseCase{
	{"gmail", "Gmail", "将口述的想法转化为精致、格式良好的邮件，听起来像你。", "https://mail.google.com/", ""},
	{"slack", "Slack", "分享清晰的团队更新，不打断你的思路。", "https://app.slack.com/", "Slack"},
	{"chatgpt", "ChatGPT", "说出你的提示，快速获得更好的答案。", "https://chat.openai.com/", "ChatGPT"},
	{"google_docs", "Google Docs", "将口述的想法转化为清晰、结构化的写作。", "https://docs.google.com/", ""},
	{"whatsapp", "WhatsApp", "将快速的想法转化为自然的消息，听起来像你。", "https://web.whatsapp.com/", "WhatsApp"},
	{"claude", "Claude", "头脑风暴并完善复杂的想法，无需打字。", "https://claude.ai/", "Claude"},
	{"notion", "Notion", "捕捉想法并将其组织成清晰的笔记。", "https://www.notion.so/", "Notion"},
	{"line", "Line", "将快速的想法转化为更丰富、随时可发送的消息。", "https://line.me/", "LINE"},
	{"gemini", "Gemini", "通过说话进行头脑风暴、提问并获得答案。", "https://gemini.google.com/", "Gemini"}}

func (a *App) homeUseCases(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		hubText(c, "热门使用案例").FontSize(16).FixedLineHeight(20).FontWeight(590).TextColor(p.textPrimary)
		ui.Grid(c).Columns(3).Gap(12).Children(func() {
			for _, item := range homeUseCaseData {
				b := ui.ButtonBase(c.Key("use-case-" + item.key)).Column().MinWidth(0).MinHeight(160).Padding(16).Gap(8).Radius(20).Background(p.backgroundTopLayer).Label(item.name)
				if b.Hovered() {
					b.Background(p.fillHover)
				}
				b.Children(func() {
					if icon := useCaseSVG[item.key]; icon != nil {
						ui.Icon(c, icon).Size(32, 32).TextColor(p.textPrimary)
					} else {
						ui.Box(c).Size(32, 32).Draw(func(painter *ui.Painter, r ui.Rect) { painter.Image(useCaseImages[item.key], r, ui.Contain) })
					}
					hubText(c, item.name).FontSize(14).FixedLineHeight(16).FontWeight(590).TextColor(p.textPrimary).MaxLines(1)
					hubText(c, item.description).FontSize(12).FixedLineHeight(18).TextColor(p.textSecondary).Wrap()
				})
				if b.Clicked() {
					if a.onLaunchHomeApp != nil {
						a.onLaunchHomeApp(item.application, item.url)
					} else {
						c.OpenURL(item.url)
					}
				}
			}
		})
		ui.Row(c).Justify(ui.Center).Children(func() {
			if pillButton(c, p, "use-cases-all", "查看全部", false).Clicked() {
				c.OpenURL("https://typeless.com/use-cases")
			}
		})
	})
}

// Uj1/Ga: the four 2-column insight tiles, in source order.
func (a *App) homeInsightTiles(c *ui.Context, p palette) {
	u := history.UsageStatistics{}
	missing := a.statistics.value == nil
	if !missing {
		u = a.statistics.value.Usage
	}
	tiles := []struct {
		key, label string
		parts      []statisticPart
		missing    bool
	}{
		{"words", "口述字数", []statisticPart{{compactStatistic(float64(u.Words)), "字"}}, missing},
		{"saved", "节省时间", durationStatistic(u.SavedTimeMs), missing},
		{"speed", "平均口述速度", []statisticPart{{compactStatistic(float64(valueOrZero(u.WordsPerMinute))), "每分钟字数"}}, missing || u.WordsPerMinute == nil},
		{"duration", "总口述时间", durationStatistic(u.DurationMs), missing},
	}
	ui.Grid(c).FillWidth().Columns(2).Gap(16).Children(func() {
		for _, tile := range tiles {
			ui.Column(c.Key("insight-" + tile.key)).MinWidth(0).Padding(16).Radius(20).Gap(8).Background(p.backgroundTopLayer).Children(func() {
				statisticParts(c, p, tile.parts, tile.missing, 24, 28)
				hubText(c, tile.label).FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary).Wrap()
			})
		}
	})
}

// Lj1: unknown server data uses the original -- / placeholder state.
func (a *App) homePersonalCard(c *ui.Context, p palette) {
	ui.Row(c).FillWidth().Height(242).Padding(16).Radius(20).Gap(16).Justify(ui.SpaceBetween).Background(p.backgroundTopLayer).Children(func() {
		ui.Column(c).Width(221).Shrink(0).Gap(16).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, referenceIcons["personal"]).Size(24, 24).Padding(4).Radius(8).Background(p.fillContainerThin).TextColor(p.textTertiary)
					hubText(c, "--").FontSize(24).FixedLineHeight(28).FontWeight(590).TextColor(p.textTertiary)
				})
				hubText(c, "个性化").FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary)
			})
			if pillButton(c, p, "home-personal-report", "查看报告", false).Clicked() {
				a.OpenMenu(MenuPersonal)
			}
		})
		ui.Box(c).Size(210, 210).Draw(func(painter *ui.Painter, r ui.Rect) { drawPersonalPlaceholder(painter, r, p) })
	})
}

func (a *App) homeShortcutRail(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Padding(8).Radius(16).Background(p.fillContainerThin).Children(func() {
		for _, item := range []struct{ label, shortcut string }{{"口述", a.settings.DictationShortcut}, {"翻译", a.settings.TranslationShortcut}, {"问任何问题", a.settings.AskAnythingShortcut}} {
			if item.shortcut == "" {
				continue
			}
			ui.Column(c).Padding(8, 12).Gap(8).Children(func() {
				hubText(c, item.label).FontSize(12).FixedLineHeight(14).TextColor(p.textSecondary)
				ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
					for _, key := range strings.Split(item.shortcut, "+") {
						hubText(c, homeKeyLabel(key)).MinWidth(24).Height(24).Padding(0, 6).Radius(6).Border(1, p.borderThick).Background(p.backgroundTopLayer).FontSize(14).FixedLineHeight(22).FontWeight(600).TextAlign(ui.Center).TextColor(p.textPrimary)
					}
				})
			})
		}
	})
}
