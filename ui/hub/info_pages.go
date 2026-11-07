package hub

import (
	"github.com/egoist/mygo/ui"
	"math"
	"net/url"
)

// D51/T51 and k51: compact 24/32 headers, 24px gap, plain settings rows.
func (a *App) aboutSection(c *ui.Context, p palette) {
	ui.Column(c).Gap(24).Children(func() {
		hubText(c, "关于").FontSize(24).FixedLineHeight(32).FontWeight(500).TextColor(p.textPrimary)
		ui.Column(c).Children(func() {
			row(c, p, "版本", "v"+a.version, func() {
				if pillButton(c, p, "about-updates", "检查更新", false).Clicked() && a.onCheckUpdates != nil {
					a.onCheckUpdates()
				}
			})
			// These are Typeless's legal documents; do not relabel them as
			// SayRel policies or imply that its hosted account service exists.
			linkSetting(c, p, "privacy", "隐私政策（Typeless）", "https://typeless.com/privacy")
			linkSetting(c, p, "terms", "服务条款（Typeless）", "https://typeless.com/terms")
		})
	})
}

func linkSetting(c *ui.Context, p palette, key, title, url string) {
	b := ui.ButtonBase(c.Key("link-"+key)).Padding(8, 0).Gap(8).Label(localized(c, title)).Justify(ui.SpaceBetween)
	b.Children(func() {
		hubText(c, title).FontSize(14).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
		ui.Icon(c, referenceIcons["arrow"]).Size(16, 16).TextColor(p.textTertiary)
	})
	if b.Clicked() {
		c.OpenURL(url)
	}
}

func (a *App) helpSection(c *ui.Context, p palette) {
	ui.Column(c).Gap(24).Children(func() {
		hubText(c, "帮助").FontSize(24).FixedLineHeight(32).FontWeight(500).TextColor(p.textPrimary)
		ui.Column(c).Children(func() {
			row(c, p, "探索关键功能", "关于口述、翻译和提问的指导示例。", func() {
				if pillButton(c, p, "feature-tour", "开始", false).Clicked() {
					a.tourOpen = true
				}
			})
			linkSetting(c, p, "help-center", "帮助中心", "https://typeless.com/help")
			linkSetting(c, p, "release-notes", "版本说明", "https://typeless.com/help/release-notes/macos?lang="+url.QueryEscape(c.Locale()))
		})
	})
}

// Ex1/HP, empty/error state. SayRel has no Typeless personalization stats
// service, so never invent categories, percentages or a successful enable.
func (a *App) personalSection(c *ui.Context, p palette) {
	ui.Column(c).Gap(24).Children(func() {
		ui.Row(c).Gap(4).Children(func() {
			hubText(c, "个性化").FontSize(24).FixedLineHeight(32).FontWeight(500).TextColor(p.textPrimary)
			ui.Icon(c, referenceIcons["help"]).Size(12, 12).TextColor(p.textTertiary).Tooltip(localized(c, "SayRel学习您独特的写作风格和语气，并调整您的口述表达方式。"))
		})
		ui.Column(c).Padding(16).Gap(16).Radius(16).Background(p.fillContainerThin).Children(func() {
			ui.Row(c).Gap(4).Children(func() {
				hubText(c, "整体个性化：").FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary)
				hubText(c, "--").FontSize(18).FixedLineHeight(22).FontWeight(700).TextColor(p.textTertiary)
			})
			ui.Row(c).MinHeight(360).Gap(16).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Height(360).Draw(func(painter *ui.Painter, r ui.Rect) {
					drawPersonalPlaceholder(painter, r, p)
				})
				ui.Box(c).Width(210).Height(360).Center().Children(func() { hubText(c, "数据不足").FontSize(12).FixedLineHeight(14).TextColor(p.textTertiary) })
			})
		})
	})
}

// BH1/NH1: the original feature picker, opening the real practice pipeline.
func (a *App) featureTourPicker(c *ui.Context, p palette) {
	width, height := c.Size()
	ui.DialogBase(c, &a.tourOpen, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Column().Width(min(940, width-80)).Height(min(652, height-80)).Padding(24).Gap(16).Radius(12).Background(p.backgroundTopLayer)
		panel.Children(func() {
			ui.Column(c).AlignItems(ui.Center).Gap(8).Children(func() {
				hubText(c, "探索关键功能").Font("Prompt").FontSize(36).FixedLineHeight(40).FontWeight(500).TextColor(p.textPrimary)
				hubText(c, "关于口述、翻译和提问的指导示例。").FontSize(16).FixedLineHeight(24).TextColor(p.textSecondary)
				if a.guide.err != "" {
					ui.Text(c, localized(c, a.guide.err)).FontSize(14).TextColor(p.errorMain).Wrap()
				}
			})
			scroll(c.Key("tour-features")).Grow(1).Children(func() {
				ui.Row(c).Gap(24).Children(func() {
					for i, item := range []struct{ key, title, description string }{{"dictate", "口述", "杂乱的想法 → 清晰的文字"}, {"translate", "翻译", "自然的语言 → 清晰、地道的写作"}, {"ask", "问任何问题", "编辑或询问文本"}} {
						ui.Column(c).Grow(1).Basis(0).MinWidth(0).Height(max(290, min(652, height-80)-136)).Gap(16).Padding(16).Radius(16).Border(1, p.borderThin).Background(p.backgroundTopLayer).Children(func() {
							ui.Box(c).Grow(1).MinHeight(120).Radius(8).Center().Draw(func(painter *ui.Painter, r ui.Rect) {
								painter.Clip(r, 8, func() { painter.Image(tourImages[item.key], r, ui.FillBox) })
							}).Children(func() {
								icon := referenceIcons["mic"]
								if i == 1 {
									icon = tourTranslateIcon
								}
								if i == 2 {
									icon = referenceIcons["sparkle"]
								}
								ui.Icon(c, icon).Size(48, 48).TextColor(ui.RGBA(17, 17, 17, 0.6))
							})
							ui.Column(c).MinHeight(74).Gap(2).Children(func() {
								hubText(c, item.title).Font("Prompt").FontSize(24).FixedLineHeight(28).FontWeight(500).TextColor(p.textPrimary).MaxLines(1)
								hubText(c, item.description).FontSize(14).FixedLineHeight(22).TextColor(p.textTertiary).Wrap()
							})
							if pillButton(c, p, "tour-start-"+item.key, "开始", true).Label(localized(c, "开始") + ": " + localized(c, item.title)).Clicked() {
								a.beginTour(item.key)
							}
						})
					}
				})
			})
			if compactIcon(c, p, "tour-close", "关闭", "close").Label(guideText(c, "Close feature tour", "关闭功能导览")).Absolute().Right(12).Top(12).Size(24, 24).Clicked() {
				a.tourOpen = false
			}
		})
	})
}

// drawPersonalPlaceholder is the 14-slice empty personalization chart (HP).
func drawPersonalPlaceholder(painter *ui.Painter, r ui.Rect, p palette) {
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	radius := min(r.W, r.H) / 2 / 1.05
	for i := 0; i < 14; i++ {
		start := math.Pi + float64(i)*2*math.Pi/14
		end := start + 2*math.Pi/14 - .5*math.Pi/180
		var path ui.Path
		path.MoveTo(cx, cy)
		for step := 0; step <= 20; step++ {
			angle := start + (end-start)*float64(step)/20
			path.LineTo(cx+radius*float32(math.Cos(angle)), cy+radius*float32(math.Sin(angle)))
		}
		path.Close()
		painter.FillPath(&path, p.fillContainerThin)
	}
}
