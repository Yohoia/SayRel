package hub

import "github.com/egoist/mygo/ui"

// View renders the window like Typeless wy1 (DgIickWL.mjs:174385): a
// title-bar drag strip across the top, the sidebar drawer, and the main
// pane on background.main, with the settings modal above everything.
func (a *App) View(c *ui.Context) {
	a.collectStatistics()
	a.collectHistoryActions()
	c.SetTheme(Theme(c.Theme().Dark))
	p := paletteFor(c.Theme().Dark)
	if a.micTesting && a.micLevelFn != nil {
		a.micLevel = a.micLevelFn()
	}

	ui.Column(c).Fill().Background(p.backgroundMain).Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c, p)
			a.main(c, p)
		})
		// The drag strip overlays the top 44px of the whole window.
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(titleBarHeight).DragWindow()
	})
	a.settingsModal(c, p)
	a.wordEditor(c, p)
	a.dictionaryImport(c, p)
	a.microphoneDialog(c, p)
	a.providerEditor(c, p)
	a.languagePicker(c, p)
	a.featureTour(c, p)
	a.answerDialogView(c, p)
	a.historyDetails(c, p)
	a.confirmationDialog(c, p)
}

// sidebar is the Vf1 drawer: an 8px gutter around a rounded card on
// fill.container.thin whose top padding clears the traffic lights.
func (a *App) sidebar(c *ui.Context, p palette) {
	ui.Column(c).Width(sidebarWidth).Shrink(0).Padding(8, 0, 8, 8).Children(func() {
		card := ui.Column(c).Grow(1).Radius(sidebarRadius).Background(p.fillContainerThin).Clip()
		card.Padding(titleBarHeight, sidebarPadX, 8, sidebarPadX)
		card.Children(func() {
			// Logo row: pl 8, pt 8, pb 16, gap 8, holding a 24px-tall
			// logo (logoSize 109 at the 110×24 viewBox).
			ui.Row(c).AlignItems(ui.Center).Gap(8).Padding(8, 0, 16, 8).Height(8 + 24 + 16).Children(func() {
				hubText(c, "SayRel").Font("Prompt").FontWeight(600).FontSize(22).FixedLineHeight(24).TextColor(p.textPrimary)
			})
			ui.Column(c).Gap(navListGap).Children(func() {
				a.navItem(c, p, RouteHome, "首页", referenceIcons["home"])
				a.navItem(c, p, RouteProviders, "服务商", referenceIcons["sparkle"])
				a.navItem(c, p, RouteHistory, "历史记录", referenceIcons["history"])
				a.navItem(c, p, RouteDictionary, "词典", referenceIcons["dictionary"])
			})
			ui.Box(c).Grow(1)
			a.bottomMenu(c, p)
		})
	})
}

// navItem is Zp: radius 8, padding 10, gap 10, 14px weight 400 in
// text.secondary; hover fills fill.none.hover, selection fill.none.selected
// and turns the label and icon text.primary.
func (a *App) navItem(c *ui.Context, p palette, route Route, label string, icon *ui.SVG) {
	selected := a.route == route
	row := ui.ButtonBase(c.Key("nav-" + route)).Radius(navRadius).Padding(navPad).Gap(navGap).AlignItems(ui.Center).Justify(ui.Start)
	row.Label(localized(c, label)).Selected(selected)
	color := p.textSecondary
	switch {
	case selected:
		row.Background(p.fillSelected)
		color = p.textPrimary
	case row.Hovered():
		row.Background(p.fillHover)
	}
	row.Children(func() {
		ui.Icon(c, icon).Size(iconSize, iconSize).TextColor(color)
		hubText(c, label).FontSize(navFont).FixedLineHeight(16).FontWeight(400).TextColor(color).MaxLines(1)
	})
	if row.Clicked() {
		a.SetRoute(route)
	}
}

// bottomMenu is df1: a thin divider, then account on the left and
// contact/settings/help on the right, each a 32×32 Ba icon button.
func (a *App) bottomMenu(c *ui.Context, p palette) {
	ui.Box(c).Height(1).Background(p.borderThin).Margin(2, 0)
	ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
		ui.Box(c).Grow(1)
		ui.Row(c).Children(func() {
			a.iconButton(c, p, "settings", "设置", referenceIcons["settings"], func() { a.OpenMenu(MenuSettings) })
			a.iconButton(c, p, "help", "探索功能、帮助中心和版本说明", referenceIcons["help"], func() { a.OpenMenu(MenuHelp) })
		})
	})
}

func (a *App) iconButton(c *ui.Context, p palette, key, tip string, icon *ui.SVG, onClick func()) {
	b := ui.ButtonBase(c.Key("icon-"+key)).Size(iconButtonSize, iconButtonSize).Radius(iconButtonRadius).Center()
	b.Label(localized(c, tip)).Tooltip(localized(c, tip))
	if b.Hovered() {
		b.Background(p.fillHover)
	}
	b.Children(func() {
		ui.Icon(c, icon).Size(iconSize, iconSize).TextColor(p.textSecondary)
	})
	if b.Clicked() {
		onClick()
	}
}

// main is the scrolling page pane: px 24, min width 540, top padding the
// title bar height.
func (a *App) main(c *ui.Context, p palette) {
	ui.Column(c).Grow(1).MinWidth(contentMinWidth).Children(func() {
		if a.route != RouteHome {
			ui.Column(c).Grow(1).Padding(contentPadTop, contentPadX, 16, contentPadX).Children(func() {
				if a.route == RouteHistory {
					a.historyPage(c, p)
				} else if a.route == RouteProviders {
					scroll(c.Key("providers-list")).TrackScroll(&a.pageScroll).Grow(1).Children(func() { a.providersPage(c, p) })
				} else {
					a.dictionaryPage(c, p)
				}
			})
			return
		}
		scroll(c).TrackScroll(&a.pageScroll).Grow(1).Children(func() {
			ui.Column(c).Padding(contentPadTop, contentPadX, 16, contentPadX).Gap(24).Children(func() {
				switch a.route {
				case RouteHistory:
					a.historyPage(c, p)
				case RouteDictionary:
					a.dictionaryPage(c, p)
				default:
					a.homePage(c, p)
				}
			})
		})
		if a.route == RouteHome {
			a.versionFooter(c, p)
		}
	})
}

// pageTitle is tf/jM1: Prompt 36/40 weight 500 in text.primary.
func pageTitle(c *ui.Context, p palette, title string) {
	hubText(c, title).Font("Prompt").FontWeight(500).FontSize(pageTitleSize).
		FixedLineHeight(pageTitleLine).TextColor(p.textPrimary)
}

func (a *App) homePage(c *ui.Context, p palette) {
	a.homePageV2(c, p)
}

// versionFooter is Jj1, fixed over the main pane and aligned with the stats
// rail. It keeps 32px of fade above the text and 14px below it.
func (a *App) versionFooter(c *ui.Context, p palette) {
	width, _ := c.Size()
	left, gap := homeColumnSizes(width)
	// Jj1 anchors to the actual sidebar rectangle. In narrow windows that
	// sidebar is beyond the viewport; pinning to the visible right edge
	// instead would cover heatmap cells and navigation controls.
	ui.Box(c).Absolute().Left(contentPadX + left + gap).Bottom(0).Width(statsRailWidth).
		Height(versionFooterReserved).PassThrough().Children(func() {
		ui.Box(c).Absolute().Left(0).Right(0).Top(0).Height(32).
			LinearGradient(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
				{Color: ui.RGBA(0, 0, 0, 0), At: 0},
				{Color: p.backgroundMain, At: 0.26},
			}}).PassThrough()
		footer := ui.Column(c).Absolute().Left(0).Right(0).Bottom(0).AlignItems(ui.End).
			Padding(0, 0, 14, 0).Gap(4).Background(p.backgroundMain)
		footer.Children(func() {
			hubText(c, localized(c, "版本")+" v"+a.version).FontSize(12).FixedLineHeight(18).FontWeight(400).
				TextColor(p.textTertiary)
			button := ui.ButtonBase(c.Key("home-check-updates")).Padding(0).
				Background(ui.RGBA(0, 0, 0, 0)).Label(localized(c, "检查更新"))
			button.Children(func() {
				hubText(c, "检查更新").FontSize(12).FixedLineHeight(18).FontWeight(400).Underline().
					TextColor(p.textTertiary)
			})
			if button.Clicked() && a.onCheckUpdates != nil {
				a.onCheckUpdates()
			}
		})
	})
}

// placeholder marks pages whose Typeless content is not ported yet.
func placeholder(c *ui.Context, p palette, text string) {
	hubText(c, text).FontSize(rowTextSize).TextColor(p.textTertiary)
}
