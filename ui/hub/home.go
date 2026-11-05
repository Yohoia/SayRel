package hub

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Home page v2 (gy1 in Typeless DgIickWL.mjs). It shows the "Speak, don't
// type" title, the three shortcut rows and the usage-stats rail. The user
// requested an always-visible heatmap in place of the new-user use-case grid;
// local activity still selects Typeless's existing returning-user insights.

type shortcutCard struct {
	label       string
	description string
	accelerator string
	accent      string
}

var homeHoverAnimation = ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.CubicBezier(0.25, 0.1, 0.25, 1)}

func boolOpacity(value bool) float32 {
	if value {
		return 1
	}
	return 0
}

type useCase struct {
	name        string
	description string
	url         string
	application string
	iconKey     string
}

var homeUseCases = []useCase{
	{"Gmail", "将口述的想法转化为精致、格式良好的邮件，听起来像你。", "https://mail.google.com/", "", "gmail"},
	{"Slack", "分享清晰的团队更新，不打断你的思路。", "https://app.slack.com/", "Slack", "slack"},
	{"ChatGPT", "说出你的提示，快速获得更好的答案。", "https://chat.openai.com/", "ChatGPT", "chatgpt"},
	{"Google Docs", "将口述的想法转化为清晰、结构化的写作。", "https://docs.google.com/", "", "googleDocs"},
	{"WhatsApp", "将快速的想法转化为自然的消息，听起来像你。", "https://web.whatsapp.com/", "WhatsApp", "whatsapp"},
	{"Claude", "头脑风暴并完善复杂的想法，无需打字。", "https://claude.ai/", "Claude", "claude"},
	{"Notion", "捕捉想法并将其组织成清晰的笔记。", "https://www.notion.so/", "Notion", "notion"},
	{"Line", "将快速的想法转化为更丰富、随时可发送的消息。", "https://line.me/", "LINE", "line"},
	{"Gemini", "通过说话进行头脑风暴、提问并获得答案。", "https://gemini.google.com/", "Gemini", "gemini"},
}

type statItem struct {
	icon  string
	label string
	value string
}

type homeBanner struct {
	key              string
	title            string
	prefix           string
	highlight        string
	suffix           string
	url              string
	lightBackground  string
	darkBackground   string
	lightColor       ui.Color
	darkColor        ui.Color
	descriptionWidth float32
}

func homeColumnSizes(width float32) (left, gap float32) {
	contentWidth := max(contentMinWidth, width-sidebarWidth) - 2*contentPadX
	return min(814, max(520, contentWidth*0.84-93.2)), min(80, max(24, contentWidth*0.16-92.8))
}

func (a *App) homePageV2(c *ui.Context, p palette) {
	width, _ := c.Size()
	leftWidth, columnGap := homeColumnSizes(width)
	dark := c.Theme().Dark
	backgroundImage := homeImages[homeImageKey(c)]
	root := ui.Column(c).FillWidth().Gap(24)
	// Draw before the children: mygo paints Absolute elements above normal
	// flow, unlike the source's background at z-index 0 and content at 1.
	root.Draw(func(painter *ui.Painter, r ui.Rect) {
		right, bottom, scale := float32(210), float32(0), float32(1.04)
		if dark {
			right, bottom, scale = 184, 32, 1.02
		}
		bg := ui.Rect{X: r.X - 64, Y: r.Y - titleBarHeight - 40,
			W: r.W + 64 - right, H: r.H + titleBarHeight + 40 + bottom}
		painter.Clip(bg, 20, func() {
			img := bg
			img.W *= scale
			painter.Image(backgroundImage, img, ui.FillBox)
		})
	})
	root.Children(func() {
		// Keep the CSS 54px title box; compensate the glyph position only.
		ui.Box(c).Height(homeTitleLine).Children(func() {
			hubText(c, "说话，不要打字").Absolute().Top(homeTitleNudge).Left(0).
				Font("Prompt").FontWeight(500).FontSize(homeTitleSize).
				FixedLineHeight(homeTitleLine).TextColor(p.textPrimary)
		})
		if a.statistics.error != "" {
			ui.Row(c).Gap(8).Children(func() {
				hubText(c, a.statistics.error).FontSize(14).TextColor(c.Theme().Danger)
				if pillButton(c, p, "statistics-retry", "重试", false).Disabled(a.statistics.loading).Clicked() {
					a.refreshStatistics()
				}
			})
		}

		ui.Row(c).AlignItems(ui.Start).Children(func() {
			// xO: 12px inset, rounded dotted surface, 24px section gap.
			ui.Column(c).Width(leftWidth).Shrink(0).MinWidth(0).
				Padding(12).Margin(0, 0, 24, 0).Gap(24).Radius(20).
				Draw(func(painter *ui.Painter, r ui.Rect) { drawHomeDots(painter, r, dark) }).
				Children(func() {
					if a.statistics.hadActivity {
						a.homeInsights(c, p, leftWidth-24)
					} else {
						a.homeShortcuts(c, p, leftWidth-24)
						a.homeHeatmapSection(c, p, leftWidth-24)
					}
				})
			ui.Box(c).Width(columnGap).Shrink(0)
			ui.Column(c).Width(statsRailWidth).Shrink(0).
				Padding(12, 0, 0, 0).Gap(24).Children(func() {
				if a.statistics.hadActivity {
					a.homeInsightsSidebar(c, p)
				} else {
					a.homeStatsRail(c, p)
				}
			})
		})
	})
}

// ij1 uses a 1px radial dot on an 8px grid, attached to the viewport.
func drawHomeDots(p *ui.Painter, r ui.Rect, dark bool) {
	color := ui.RGBA(119, 119, 119, 0.3)
	if dark {
		color = ui.RGBA(242, 241, 240, 0.2)
	}
	p.Clip(r, 20, func() {
		for y := float32(math.Ceil(float64((r.Y-4)/8)))*8 + 4; y < r.Y+r.H; y += 8 {
			for x := float32(math.Ceil(float64((r.X-4)/8)))*8 + 4; x < r.X+r.W; x += 8 {
				p.FillRadialGradient(ui.Rect{X: x - 1, Y: y - 1, W: 2, H: 2}, ui.RadialGradient{
					Stops: []ui.GradientStop{{Color: color, At: 0}, {Color: color.Alpha(0), At: 1}}, Radius: 1,
				}, 1)
			}
		}
	})
}

func homeImageKey(c *ui.Context) string {
	if c.Theme().Dark {
		return "home-dark"
	}
	return "home-light"
}

func (a *App) homeShortcuts(c *ui.Context, p palette, width float32) {
	cards := []shortcutCard{
		{"口述", "杂乱的想法 → 清晰的文字", a.settings.DictationShortcut, ""},
		{"翻译", "自然的语言 → 清晰、地道的写作", a.settings.TranslationShortcut, "translate"},
		{"问任何问题", "编辑或询问文本", a.settings.AskAnythingShortcut, "askAnything"},
	}
	ui.Column(c).Padding(4, 16).Radius(20).Background(p.backgroundTopLayer).Children(func() {
		for i, sc := range cards {
			if sc.accelerator == "" {
				continue
			}
			a.homeShortcutRow(c, p, sc, i == len(cards)-1, width-32)
		}
	})
}

func (a *App) homeShortcutRow(c *ui.Context, p palette, sc shortcutCard, last bool, width float32) {
	row := ui.Row(c).AlignItems(ui.Center).Padding(12, 0).Gap(12)
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin)
	}
	row.Children(func() {
		labelWidth := min(360, max(256, 256+(width-500)*104/258))
		ui.Column(c).Width(labelWidth).Shrink(0).MinWidth(0).Gap(2).Children(func() {
			hubText(c, sc.label).FontSize(14).FixedLineHeight(16).FontWeight(600).TextColor(p.textPrimary)
			hubText(c, sc.description).FontSize(12).FixedLineHeight(18).FontWeight(400).TextColor(p.textTertiary).Wrap()
		})
		ui.Row(c).Grow(1).Shrink(0).Gap(12).AlignItems(ui.Center).Children(func() {
			for _, key := range strings.Split(sc.accelerator, "+") {
				key = homeKeyLabel(key)
				pill := ui.Box(c).Height(shortcutPillSize).Radius(6).Center().Clip().Shrink(0).
					Background(p.backgroundMain).BorderWidth(1).BorderColor(p.textPrimary)
				if len([]rune(key)) <= 2 {
					pill.Width(shortcutPillSize)
				} else {
					pill.Padding(0, 6)
				}
				if sc.accent != "" {
					accent := ui.RGBA(52, 107, 255, 0.5)
					if sc.accent == "askAnything" {
						accent = ui.RGBA(0, 163, 124, 0.5)
					}
					if c.Theme().Dark {
						accent.A = 153
					}
					pill.Draw(func(painter *ui.Painter, r ui.Rect) {
						painter.Shadow(ui.Rect{X: r.X, Y: r.Y + r.H - 4, W: r.W, H: 8}, 0, 0, 0, 11, 0, accent)
					})
				}
				pill.Children(func() {
					hubText(c, key).FontSize(16).FixedLineHeight(20).FontWeight(590).TextColor(p.textPrimary)
				})
			}
		})
	})
}

func homeKeyLabel(key string) string {
	switch key {
	case "KeyCode179", "KeyCode63", "Globe":
		return "Fn"
	case "LeftShift", "RightShift", "LeftControl", "RightControl", "LeftAlt", "RightAlt", "LeftCommand", "RightCommand":
		if strings.HasPrefix(key, "Left") {
			return "Left " + strings.TrimPrefix(key, "Left")
		}
		return "Right " + strings.TrimPrefix(key, "Right")
	default:
		return key
	}
}

func (a *App) homeUseCasesGrid(c *ui.Context, p palette) {
	ui.Column(c).Gap(12).Children(func() {
		hubText(c, "热门使用案例").FontSize(16).FixedLineHeight(20).FontWeight(600).TextColor(p.textPrimary)
		ui.Grid(c).Columns(3).Gap(12).Children(func() {
			for _, uc := range homeUseCases {
				a.useCaseCard(c, p, uc)
			}
		})
		a.viewAllUseCases(c, p)
	})
}

func (a *App) useCaseCard(c *ui.Context, p palette, uc useCase) {
	card := ui.ButtonBase(c.Key("use-" + uc.name)).Column().Radius(20).Padding(16).Gap(8).
		MinHeight(160).AlignItems(ui.Stretch).Justify(ui.Start).Clip().Label(localized(c, uc.name))
	hovered := card.Hovered() || card.Focused()
	background := p.backgroundTopLayer
	if hovered {
		background = p.fillHover.Over(background)
	}
	card.Background(card.AnimateColor("background", background, homeHoverAnimation))
	card.Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Start).Justify(ui.SpaceBetween).Children(func() {
			if uc.iconKey == "chatgpt" {
				ui.Icon(c, chatGPTIcon).Size(32, 32).TextColor(p.textPrimary)
			} else if src := useCaseIcons[uc.iconKey]; src != nil {
				ui.Image(c, src).Size(32, 32).Fit(ui.Contain)
			}
			arrow := ui.Box(c).Width(32).Height(32).MinWidth(32).Radius(999).Center().
				Background(p.fillHover)
			arrow.Opacity(card.AnimateTo("arrow", boolOpacity(hovered), homeHoverAnimation))
			arrow.Children(func() {
				ui.Icon(c, referenceIcons["arrow"]).Size(16, 16).TextColor(p.textPrimary)
			})
		})
		hubText(c, uc.name).FontSize(14).FixedLineHeight(16).FontWeight(600).TextColor(p.textPrimary).MaxLines(1)
		hubText(c, uc.description).FontSize(12).FixedLineHeight(18).FontWeight(400).TextColor(p.textSecondary).Wrap()
	})
	if card.Clicked() && a.onOpenUseCase != nil {
		a.onOpenUseCase(uc.name, uc.url, uc.application)
	}
}

func (a *App) viewAllUseCases(c *ui.Context, p palette) {
	ui.Row(c).FillWidth().Justify(ui.Center).Children(func() {
		button := ui.ButtonBase(c.Key("home-use-cases-view-all")).
			MinHeight(viewAllButtonHeight).Radius(999).Padding(6, 12).Gap(6).AlignItems(ui.Center).
			Background(p.backgroundTopLayer).Label(localized(c, "查看全部"))
		if button.Hovered() {
			button.Background(p.fillHover)
		}
		button.Children(func() {
			hubText(c, "查看全部").FontSize(14).FixedLineHeight(16).FontWeight(400).TextColor(p.textPrimary)
			ui.Icon(c, referenceIcons["arrow"]).Size(14, 14).TextColor(p.textPrimary)
		})
		if button.Clicked() {
			c.OpenURL("https://typeless.com/use-cases")
		}
	})
}

func (a *App) homeStatsRail(c *ui.Context, p palette) {
	items := []statItem{
		{"clock", "总口述时间", "--"},
		{"mic", "口述字数", "--"},
		{"bolt", "平均口述速度", "--"},
		{"hourglass", "节省时间", "--"},
		{"personal", "个性化", "--"},
	}
	ui.Column(c).FillWidth().Padding(statsRailPad).Radius(20).
		Background(p.fillContainerThin).Children(func() {
		for _, it := range items {
			row := ui.Row(c).Padding(8).Gap(8).AlignItems(ui.Center)
			row.Tooltip(localized(c, it.label))
			row.Children(func() {
				ui.Icon(c, homeStatIcons[it.icon]).Size(16, 16).TextColor(p.textPrimary)
				hubText(c, it.value).FontSize(16).FixedLineHeight(20).FontWeight(700).TextColor(p.textTertiary)
			})
		}
	})
}

func (a *App) referralBanner(c *ui.Context, p palette) {
	a.homeBanner(c, p, homeBanner{
		key:             "referral",
		title:           "推荐朋友",
		prefix:          "获得",
		highlight:       "$5 代金券",
		suffix:          "每个邀请。",
		url:             "https://typeless.com/referral",
		lightBackground: "referral-light",
		darkBackground:  "referral-dark",
		lightColor:      ui.RGBA(237, 245, 248, 1),
		darkColor:       ui.RGBA(52, 66, 73, 1),
	})
}

func (a *App) affiliateBanner(c *ui.Context, p palette) {
	a.homeBanner(c, p, homeBanner{
		key:              "affiliate",
		title:            "联盟计划",
		prefix:           "赚取",
		highlight:        "25%",
		suffix:           "重复佣金。",
		url:              "https://typeless.com/affiliate",
		lightBackground:  "affiliate-light",
		darkBackground:   "affiliate-dark",
		lightColor:       ui.RGBA(239, 242, 249, 1),
		darkColor:        ui.RGBA(78, 78, 97, 1),
		descriptionWidth: 140,
	})
}

func (a *App) homeBanner(c *ui.Context, p palette, b homeBanner) {
	dark := c.Theme().Dark
	background := b.lightColor
	imageKey := b.lightBackground
	titleColor := p.textPrimary
	descriptionColor := p.textSecondary
	if dark {
		background = b.darkColor
		imageKey = b.darkBackground
		titleColor = ui.RGBA(242, 241, 240, 1)
		descriptionColor = ui.RGBA(242, 241, 240, 0.75)
	}

	button := ui.ButtonBase(c.Key("home-banner-"+b.key)).Column().FillWidth().MinHeight(bannerMinHeight).
		Radius(20).Padding(12, 36, 12, 12).AlignItems(ui.Start).Justify(ui.Start).Clip().
		Background(background).Label(localized(c, b.title))
	hovered := button.Hovered() || button.Focused()
	scale := button.AnimateTo("background-scale", 1+0.1*boolOpacity(hovered),
		ui.Animation{Duration: 250 * time.Millisecond, Ease: homeHoverAnimation.Ease})
	button.Draw(func(painter *ui.Painter, r ui.Rect) {
		painter.Clip(r, 20, func() {
			painter.Image(homeImages[imageKey], ui.Rect{X: r.X - r.W*(scale-1)/2,
				Y: r.Y + r.H - bannerMinHeight - bannerMinHeight*(scale-1)/2,
				W: r.W * scale, H: bannerMinHeight * scale}, ui.Cover)
		})
	})
	button.Children(func() {
		content := ui.Column(c).Width(bannerWidth).Gap(8)
		content.Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Start).Justify(ui.SpaceBetween).Children(func() {
				hubText(c, b.title).FontSize(16).FixedLineHeight(20).FontWeight(700).TextColor(titleColor)
				arrow := ui.Box(c).Width(bannerArrowSize).Height(bannerArrowSize).Center().Radius(999).Margin(-3, 0, 0, 0)
				arrow.Opacity(button.AnimateTo("arrow", boolOpacity(hovered), homeHoverAnimation))
				arrow.Children(func() {
					ui.Icon(c, referenceIcons["arrow"]).Size(14, 14).TextColor(descriptionColor)
				})
			})
			description := ui.RichText(c,
				ui.Span{Text: b.prefix + " ", Size: 14},
				ui.Span{Text: b.highlight, Size: 14, Weight: 590, Color: titleColor},
				ui.Span{Text: " " + b.suffix, Size: 14},
			).Width(bannerWidth).FontSize(14).FixedLineHeight(22).FontWeight(400).TextColor(descriptionColor).Wrap()
			if b.descriptionWidth > 0 {
				description.Width(b.descriptionWidth)
			}
		})
	})
	if button.Clicked() {
		c.OpenURL(b.url)
	}
}
