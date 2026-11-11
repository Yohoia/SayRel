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
	{"codex", "Codex", "说出开发需求，让想法变成代码。", "https://chatgpt.com/codex", "Codex"},
	{"claude", "Claude", "头脑风暴并完善复杂的想法，无需打字。", "https://claude.ai/", "Claude"},
	{"notion", "Notion", "捕捉想法并将其组织成清晰的笔记。", "https://www.notion.so/", "Notion"}}

func (a *App) homeUseCases(c *ui.Context, p palette) {
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		hubText(c, "热门使用案例").FontSize(16).FixedLineHeight(20).FontWeight(590).TextColor(p.textPrimary)
		columns := 1
		if a.homeNewUser {
			columns = 3
		}
		ui.Grid(c).FillWidth().Columns(columns).Gap(12).Children(func() {
			for _, item := range homeUseCaseData {
				b := ui.ButtonBase(c.Key("use-case-"+item.key)).Column().FillWidth().MinWidth(0).MinHeight(96).Padding(12).Gap(8).Radius(20).Border(1, p.borderThin).Background(p.backgroundTopLayer).Label(item.name)
				active := b.Hovered() || b.Focused()
				if active {
					b.Background(p.fillHover.Over(p.backgroundTopLayer))
				}
				b.Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
						key := item.key
						if key == "codex" {
							key = "chatgpt" // Existing OpenAI mark, shared by the Codex entry.
						}
						if icon := useCaseSVG[key]; icon != nil {
							ui.Icon(c, icon).Size(24, 24).Shrink(0).TextColor(p.textPrimary)
						} else {
							ui.Box(c).Size(24, 24).Shrink(0).Draw(func(painter *ui.Painter, r ui.Rect) { painter.Image(useCaseImages[key], r, ui.Contain) })
						}
						hubText(c, item.name).Grow(1).FontSize(14).FixedLineHeight(16).FontWeight(590).TextColor(p.textPrimary).MaxLines(1)
						ui.Box(c).Size(24, 24).Shrink(0).Radius(999).Background(p.fillHover).
							Opacity(b.AnimateTo("arrow", boolOpacity(active), homeHoverAnimation)).Center().Children(func() {
							ui.Icon(c, referenceIcons["mic-chevron"]).Size(16, 16).TextColor(p.textPrimary)
						})
					})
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
