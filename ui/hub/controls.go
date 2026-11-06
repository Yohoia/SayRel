package hub

import "github.com/egoist/mygo/ui"

// Keep wheel/trackpad, focus and accessibility scrolling while hiding the
// overlay indicators and their drag targets throughout the application.
func scroll(c *ui.Context) ui.Element { return ui.Scroll(c).Scrollbars(false) }

// Shared controls reproduce the renderer's neutral pills, 32px actions,
// and compact dialogs rather than inheriting toolkit widget styling.
func pillButton(c *ui.Context, p palette, key, label string, primary bool) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(32).Padding(6, 12).Radius(999).Gap(6).Label(localized(c, label))
	color, background := p.textPrimary, p.backgroundTopLayer
	if primary {
		background, color = actionLight, ui.Hex("#FFFFFF")
		if c.Theme().Dark {
			background, color = actionDark, ui.Hex("#111111")
		}
	} else {
		b.Border(1, ui.RGBA(119, 119, 119, 0.15))
	}
	if b.Hovered() {
		background = p.fillHover.Over(background)
	}
	b.Background(background).Children(func() { hubText(c, label).FontSize(14).FixedLineHeight(16).FontWeight(400).TextColor(color) })
	return b
}

func compactIcon(c *ui.Context, p palette, key, label, icon string) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(32, 32).Radius(6).Center().Label(localized(c, label)).Tooltip(localized(c, label))
	if b.Hovered() {
		b.Background(p.fillHover)
	}
	b.Children(func() { ui.Icon(c, referenceIcons[icon]).Size(14, 14).TextColor(p.textSecondary) })
	return b
}

func sourceTabs(c *ui.Context, p palette, key string, selected *int, labels []string, icons []string) {
	fill := ui.RGBA(119, 119, 119, 0.1)
	if c.Theme().Dark {
		fill = ui.RGBA(119, 119, 119, 0.2)
	}
	ui.Row(c).Padding(4).Gap(4).Radius(999).Background(fill).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			b := ui.ButtonBase(c.Key(key + label)).MinWidth(40).Padding(8).Radius(999).Gap(4).Label(localized(c, label)).Selected(*selected == i)
			color := p.textSecondary
			if *selected == i {
				b.Background(p.backgroundMain)
				color = p.textPrimary
			} else if b.Hovered() {
				b.Background(p.fillHover)
			}
			b.Children(func() {
				if i < len(icons) && icons[i] != "" {
					ui.Icon(c, referenceIcons[icons[i]]).Size(14, 14).TextColor(p.textTertiary)
				}
				hubText(c, label).FontSize(14).FixedLineHeight(16).TextColor(color)
			})
			if b.Clicked() {
				*selected = i
			}
		}
	})
}

func pageHeading(c *ui.Context, p palette, title string, actions func()) {
	ui.Row(c).Height(pageTitleLine).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		ui.Box(c).Grow(1).Height(pageTitleLine).Children(func() {
			hubText(c, title).Absolute().Top(-6).Font("Prompt").FontSize(pageTitleSize).FixedLineHeight(pageTitleLine).FontWeight(500).TextColor(p.textPrimary)
		})
		if actions != nil {
			ui.Row(c).Gap(8).Children(actions)
		}
	})
}

func smallDialog(c *ui.Context, p palette, open *bool, title string, width float32, body func()) {
	ui.DialogBase(c, open, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Width(width).MaxWidthPercent(90).Padding(24).Radius(12).Background(p.backgroundTopLayer).Column().Gap(20)
		panel.Children(func() {
			hubText(c, title).FontSize(18).FixedLineHeight(24).FontWeight(700).TextColor(p.textPrimary)
			body()
		})
	})
}

func (a *App) confirmationDialog(c *ui.Context, p palette) {
	d := &a.confirmation
	smallDialog(c, p, &d.open, d.title, 448, func() {
		hubText(c, d.description).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).Wrap()
		if d.error != "" {
			hubText(c, d.error).FontSize(14).TextColor(c.Theme().Danger).Wrap()
		}
		ui.Row(c).Justify(ui.End).Gap(8).Children(func() {
			if pillButton(c, p, "confirm-cancel", "取消", false).Clicked() {
				d.open = false
			}
			if pillButton(c, p, "confirm-action", d.action, true).Clicked() {
				if d.onConfirm != nil {
					if err := d.onConfirm(); err != nil {
						d.error = err.Error()
						a.ShowToast(d.error, ToastError)
						return
					}
				}
				d.open = false
				a.refreshLibrary()
				switch d.action {
				case "删除", "删除所有":
					a.ShowToast("已删除", ToastSuccess)
				case "移除":
					a.ShowToast("已移除", ToastSuccess)
				case "清空":
					a.ShowToast("已清空", ToastSuccess)
				}
			}
		})
	})
}
