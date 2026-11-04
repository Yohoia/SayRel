package hub

import "github.com/egoist/mygo/ui"

// View renders the window like Typeless wy1 (DgIickWL.mjs:174385): a
// title-bar drag strip across the top, the sidebar drawer, and the main
// pane on background.main, with the settings modal above everything.
func (a *App) View(c *ui.Context) {
	c.SetTheme(Theme(c.Theme().Dark))
	p := paletteFor(c.Theme().Dark)

	ui.Column(c).Fill().Background(p.backgroundMain).Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
			a.sidebar(c, p)
			a.main(c, p)
		})
		// The drag strip overlays the top 44px of the whole window.
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(titleBarHeight).DragWindow()
	})
	a.settingsModal(c, p)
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
				ui.Text(c, "SayRel").Font("Prompt").FontWeight(600).FontSize(22).FixedLineHeight(24).TextColor(p.textPrimary)
			})
			ui.Column(c).Gap(navListGap).Children(func() {
				a.navItem(c, p, RouteHome, "首页", referenceIcons["home"])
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
	row.Label(label).Selected(selected)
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
		ui.Text(c, label).FontSize(navFont).FixedLineHeight(16).FontWeight(400).TextColor(color).MaxLines(1)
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
		a.iconButton(c, p, "account", "账户", referenceIcons["user"], func() { a.OpenMenu(MenuAccount) })
		ui.Row(c).Children(func() {
			a.iconButton(c, p, "settings", "设置", referenceIcons["settings"], func() { a.OpenMenu(MenuSettings) })
			a.iconButton(c, p, "help", "探索功能、帮助中心和版本说明", referenceIcons["help"], func() { a.OpenMenu(MenuHelp) })
		})
	})
}

func (a *App) iconButton(c *ui.Context, p palette, key, tip string, icon *ui.SVG, onClick func()) {
	b := ui.ButtonBase(c.Key("icon-"+key)).Size(iconButtonSize, iconButtonSize).Radius(iconButtonRadius).Center()
	b.Label(tip).Tooltip(tip)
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
	ui.Scroll(c).Grow(1).MinWidth(contentMinWidth).Children(func() {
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
}

// pageTitle is tf/jM1: Prompt 36/40 weight 500 in text.primary.
func pageTitle(c *ui.Context, p palette, title string) {
	ui.Text(c, title).Font("Prompt").FontWeight(500).FontSize(pageTitleSize).
		FixedLineHeight(pageTitleLine).TextColor(p.textPrimary)
}

func (a *App) homePage(c *ui.Context, p palette) {
	// hub__home__v2__title, in the home page's larger yM1 style.
	ui.Text(c, "说话，不要打字").Font("Prompt").FontWeight(500).FontSize(homeTitleSize).
		FixedLineHeight(homeTitleLine).TextColor(p.textPrimary).Margin(homeTitleNudge, 0, 0, 0)
	placeholder(c, p, "统计与使用概览待接入。")
}

func (a *App) historyPage(c *ui.Context, p palette) {
	pageTitle(c, p, "历史记录")
	placeholder(c, p, "历史记录待接入。")
}

func (a *App) dictionaryPage(c *ui.Context, p palette) {
	pageTitle(c, p, "词典")
	placeholder(c, p, "词典与词汇学习待接入。")
}

// placeholder marks pages whose Typeless content is not ported yet.
func placeholder(c *ui.Context, p palette, text string) {
	ui.Text(c, text).FontSize(rowTextSize).TextColor(p.textTertiary)
}
