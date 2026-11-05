package hub

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// Home page v2 (gy1/ey1 in Typeless DgIickWL.mjs). The local edition shows
// one layout whatever the history: the "Speak, don't type" title, the three
// shortcut rows and the Typeless insights heatmap on the left, and the
// usage-stats rail on the right. Use cases and personalization are left out
// (Settings keeps personalization).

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
					// Local edition: one home whatever the history, with no
					// use cases or personalization (Settings keeps that).
					a.homeShortcuts(c, p, leftWidth-24)
					a.homeActivityPanel(c, p, leftWidth-24)
				})
			ui.Box(c).Width(columnGap).Shrink(0)
			ui.Column(c).Width(statsRailWidth).Shrink(0).
				Padding(12, 0, 0, 0).Gap(24).Children(func() {
				a.homeStatsRail(c, p)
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
				short := len([]rune(key)) <= 2
				pill := ui.Grid(c).Columns(1).Height(shortcutPillSize).Radius(6).Center().Clip().Shrink(0).
					Background(p.backgroundMain).BorderWidth(1).BorderColor(p.textPrimary)
				if short {
					pill.Width(shortcutPillSize)
				}
				pill.Children(func() {
					// sy1: an 8px strip, 4px below the key, blurred by 5.5px.
					// Keep it in a clipped child: custom Draw runs before Clip,
					// and an outer Shadow leaves the strip's rectangle unpainted.
					if sc.accent != "" {
						accent := ui.RGBA(52, 107, 255, 0.5)
						if sc.accent == "askAnything" {
							accent = ui.RGBA(0, 163, 124, 0.5)
						}
						if c.Theme().Dark {
							accent.A = 153
						}
						// Overlap the background and label in one grid cell so the
						// label paints last, as sy1's z-index:1 does.
						ui.Box(c).ColumnStart(1).RowStart(1).Fill().PassThrough().Children(func() {
							ui.Box(c).Absolute().Left(-1).Right(-1).Bottom(-4).Height(8).
								Background(accent).Blur(5.5).PassThrough()
						})
					}
					label := hubText(c, key).ColumnStart(1).RowStart(1).TextAlign(ui.Center).
						FontSize(16).FixedLineHeight(20).FontWeight(590).TextColor(p.textPrimary)
					if !short {
						label.Padding(0, 6)
					}
				})
			}
		})
	})
}

// homeKeyLabel shows a key as the settings caps do (Fs).
func homeKeyLabel(key string) string { return shortcutKeyLabel(key) }

// homeStatsRail is ly1 (DgIickWL.mjs:173903): four ze rows on
// fill.container.thin, radius 20, padding 8, each a 16px icon and iy1's
// 16/20 weight 700 value with a 12/20 weight 510 unit, "--" until loaded.
// The local edition leaves out the personalization row.
func (a *App) homeStatsRail(c *ui.Context, p palette) {
	u := history.UsageStatistics{}
	missing := a.statistics.value == nil
	if !missing {
		u = a.statistics.value.Usage
	}
	rows := []struct {
		key, icon, label string
		target           float64
		kind             string
	}{
		{"duration", "clock", "总口述时间", u.DurationMs, "duration"},
		{"words", "mic", "口述字数", float64(u.Words), "words"},
		{"speed", "bolt", "平均口述速度", float64(valueOrZero(u.WordsPerMinute)), "speed"},
		{"saved", "hourglass", "节省时间", u.SavedTimeMs, "duration"},
	}
	ui.Column(c).FillWidth().Padding(statsRailPad).Radius(20).Background(p.fillContainerThin).Children(func() {
		for _, r := range rows {
			row := ui.Row(c.Key("rail-" + r.key)).FillWidth().Padding(8).Gap(8).AlignItems(ui.Center).Tooltip(localized(c, r.label))
			value := float64(row.AnimateTo("value", float32(r.target), statisticAnimation))
			var parts []statisticPart
			switch r.kind {
			case "duration":
				parts = durationStatistic(value)
			case "words":
				parts = []statisticPart{{compactStatistic(value), "字"}}
			case "speed":
				parts = []statisticPart{{compactStatistic(value), "每分钟字数"}}
			}
			// Speed wraps its unit below the value (unitPlacement
			// wrapBelowValue), so its row aligns to the top.
			wrap := r.kind == "speed"
			if wrap {
				row.AlignItems(ui.Start)
			}
			isDefault := missing || r.kind == "speed" && u.WordsPerMinute == nil
			color := p.textPrimary
			if isDefault {
				color = p.textTertiary
				parts = []statisticPart{{"--", ""}}
			}
			row.Children(func() {
				icon := ui.Icon(c, homeStatIcons[r.icon]).Size(16, 16).Shrink(0).TextColor(p.textPrimary)
				if wrap {
					icon.Margin(2, 0, 0, 0)
				}
				ui.Row(c).Grow(1).Basis(0).MinWidth(0).Wrap().Gap(4).AlignItems(ui.End).Children(func() {
					for _, part := range parts {
						ui.Row(c).Gap(4).AlignItems(ui.End).Children(func() {
							ui.Text(c, part.value).Shrink(0).FontSize(16).FixedLineHeight(20).FontWeight(700).TextColor(color)
							if part.unit != "" {
								hubText(c, part.unit).FontSize(12).FixedLineHeight(20).FontWeight(510).TextColor(color).SingleLine()
							}
						})
					}
				})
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
