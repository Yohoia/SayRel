package hub

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// maxTranslationTargets is No in DyuUATRn.js.
const maxTranslationTargets = 3

// translationTargetNames are the target languages as the trigger and
// preview list them (_0x4de25f: t(code)).
func translationTargetNames(c *ui.Context, codes []string) []string {
	names := make([]string, 0, len(codes))
	for _, code := range codes {
		names = append(names, languageLabel(c, code))
	}
	return names
}

// translationTargetTrigger is Ho (DyuUATRn.js:3491-3685): "Add language"
// with no target, otherwise a 198-wide box listing them with a "+N" chip
// for those that do not fit and an edit icon.
func (a *App) translationTargetTrigger(c *ui.Context, p palette) {
	codes := a.settings.TranslationTargets
	if len(codes) == 0 {
		b := ui.ButtonBase(c.Key("translation-targets")).MinHeight(32).Padding(5, 11).Radius(999).Border(1, p.borderAlert).
			Background(ui.Transparent).Label(localized(c, "添加语言"))
		if b.Hovered() {
			b.BorderColor(ui.RGBA(119, 119, 119, .35)).Background(p.fillHover)
		}
		b.Children(func() { hubText(c, "添加语言").FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary) })
		if b.Clicked() {
			a.languageDialog = "translation"
		}
		return
	}
	names := translationTargetNames(c, codes)
	joined := strings.Join(names, ", ")
	// The text box is 198 - 8 - 4 (padding) - 2 (border) - 4 (gap) - 30
	// (the 14px icon with 8 padding) wide.
	const textWidth = 198 - 8 - 4 - 2 - 4 - 30
	hidden := translationOverflow(c, names, textWidth)
	b := ui.ButtonBase(c.Key("translation-targets")).Width(198).MinHeight(40).Padding(4, 4, 4, 8).Gap(4).Radius(10).
		Border(1, p.borderThick).Background(ui.Transparent).Justify(ui.Start).AlignItems(ui.Center).
		Label(localized(c, "翻译目标") + ": " + joined)
	if b.Hovered() {
		b.BorderColor(p.borderThickHover)
	}
	edit := ui.Local(b, "edit-hover", func() bool { return false })
	if !*edit {
		b.Tooltip(joined)
	}
	b.Children(func() {
		ui.Row(c).Grow(1).Basis(0).MinWidth(0).Gap(4).AlignItems(ui.Center).Clip().Children(func() {
			ui.Text(c, joined).Grow(1).Basis(0).MinWidth(0).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).SingleLine()
			if hidden > 0 {
				ui.Text(c, "+"+strconv.Itoa(hidden)).Shrink(0).MaxWidth(30).Padding(4, 8).Radius(6).Background(p.fillActionDisable).
					FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).SingleLine()
			}
		})
		icon := ui.Box(c.Key("edit")).Shrink(0).Padding(8).Radius(4).Center().Tooltip(localized(c, "编辑")).
			Transition(ui.ElementTransition{Duration: 300 * time.Millisecond, Colors: true})
		*edit = icon.Hovered()
		if icon.Hovered() {
			icon.Background(p.fillHover)
		}
		icon.Children(func() { ui.Icon(c, referenceIcons["target-edit"]).Size(14, 14).TextColor(p.textSecondary) })
	})
	if b.Clicked() {
		a.languageDialog = "translation"
	}
}

// translationOverflow is Ho's layout effect: when the names do not fit,
// keep as many as fit in width-30 (Vt) and count the rest, at least one
// shown.
func translationOverflow(c *ui.Context, names []string, width float32) int {
	measure := func(s string) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: s, Size: 14})
		return w
	}
	if len(names) == 0 || measure(strings.Join(names, ", ")) <= width {
		return 0
	}
	fit := 0
	for i := range names {
		prefix := strings.Join(names[:i], ", ")
		if i > 0 {
			prefix += ", "
		}
		if measure(prefix) < width-30 {
			fit = i + 1
		} else {
			break
		}
	}
	if fit < 1 {
		fit = 1
	}
	return len(names) - fit
}

// translationTargetDialog is Kt (DyuUATRn.js:3438-3467) over dn: 448 wide,
// the header without its bottom border, the preview, a full-width rule and
// the target list.
func (a *App) translationTargetDialog(c *ui.Context, p palette) {
	wasOpen := a.languageDialog == "translation"
	open := wasOpen
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, .5))
		panel.Column().Width(448).MaxWidthPercent(90).Padding(24).Radius(16).Background(p.backgroundTopLayer).
			Shadow(0, 11, 15, -7, ui.RGBA(0, 0, 0, .2)).Shadow(0, 24, 38, 3, ui.RGBA(0, 0, 0, .14)).Shadow(0, 9, 46, 8, ui.RGBA(0, 0, 0, .12))
		panel.Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				hubText(c, "翻译目标").Padding(0, 24, 0, 0).FontSize(18).FixedLineHeight(28).FontWeight(590).TextColor(p.textPrimary)
				hubText(c, "在翻译模式中最多选择3种目标语言进行听写。").FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
			})
			a.translationPreview(c, p)
			ui.Box(c).Margin(16, -24, 0, -24).Height(1).Background(p.borderThin)
			ui.Column(c).Padding(16, 0, 0, 0).Children(func() { a.translationTargetPicker(c, p) })
			if a.settingsError != "" {
				hubText(c, a.settingsError).Margin(8, 0, 0, 0).FontSize(13).TextColor(p.errorMain).Wrap()
			}
			// custom-modal--close-button: top/right 0 of the padded header,
			// a round 26px IconButton (padding 5) with a 16px Close.
			close := ui.ButtonBase(c.Key("close-translation-settings")).Absolute().Top(24).Right(24).Size(26, 26).Radius(13).Center().
				Label(localized(c, "关闭"))
			if close.Hovered() {
				close.Background(p.fillHover)
			}
			close.Children(func() { ui.Icon(c, referenceIcons["shortcut-clear"]).Size(16, 16).TextColor(p.textSecondary) })
			if close.Clicked() {
				open = false
			}
		})
	})
	if wasOpen && !open {
		a.languageDialog = ""
		a.addingTranslationTarget = false
	}
}

// translationPreview is Po (DyuUATRn.js:2773-3035): the floating bar's
// "Translating to" alert with its language menu open, over Lo.
func (a *App) translationPreview(c *ui.Context, p palette) {
	codes := a.settings.TranslationTargets
	if len(codes) == 0 {
		return
	}
	if len(codes) > maxTranslationTargets {
		codes = codes[:maxTranslationTargets]
	}
	names := translationTargetNames(c, codes)
	slices.Reverse(names)
	showAdd := len(names) < maxTranslationTargets
	measure := func(s string) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: s, Size: 10})
		return w
	}
	// The bar is 8 + label + 4 + chip (6 + name ≤ 57 + 6 + 8 + 4) + 4, the
	// menu 4 + the widest row (6 + text + 6, 100..183) + 4, plus borders.
	labelWidth := measure(localized(c, "翻译为"))
	chip := min(83, 6+measure(names[len(names)-1])+6+8+4)
	barWidth := 8 + labelWidth + 4 + chip + 4 + 1.3
	rowWidth := float32(100)
	for _, n := range names {
		rowWidth = max(rowWidth, min(183, 12+measure(n)))
	}
	if showAdd {
		rowWidth = max(rowWidth, min(183, 12+measure(localized(c, "添加另一种语言"))))
	}
	menuWidth := min(196, 8+rowWidth+1.3)
	// _0x495ebd … _0x4a4c0b: centre the pair in 400, keeping 16 on the right.
	menuOffset := 10 + labelWidth
	total := max(barWidth, menuOffset+menuWidth)
	left := 200 - total/2
	shift := max(0, left+total+16-400)
	barLeft := left - shift - shift
	menuLeft := left - shift + menuOffset - shift
	ui.Box(c.Key("translation-preview")).Margin(8, 0, 0, 0).FillWidth().Height(128).Radius(12).Clip().Background(ui.Hex("#FBFBFB")).Children(func() {
		ui.Image(c, translationPreviewImage).Absolute().Top(0).Left(0).Right(0).Bottom(0).Fit(ui.Cover)
		// Dark mode filters it brightness(0.8): every channel times .8,
		// which is black at 20% over it.
		if c.Theme().Dark {
			ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Background(ui.RGBA(0, 0, 0, .2)).PassThrough()
		}
		ui.Row(c).Absolute().Bottom(38).Left(barLeft).Height(31).Padding(4, 4, 4, 8).Radius(8).Gap(4).AlignItems(ui.Center).
			Border(.628, ui.RGBA(255, 255, 255, .12)).Background(ui.Hex("#1D1A1A")).
			Shadow(0, 0, .628, 0, ui.RGBA(17, 17, 17, .55)).Shadow(0, 7.533, 10.044, -2.511, ui.RGBA(17, 17, 17, .10)).Shadow(0, 2.511, 3.767, -1.256, ui.RGBA(17, 17, 17, .03)).
			Children(func() {
				hubText(c, "翻译为").Padding(4, 0).FontSize(10).FixedLineHeight(14).TextColor(ui.Hex("#E3E3E3")).SingleLine()
				ui.Row(c).MaxWidth(83).Padding(4, 4, 4, 6).Gap(6).Radius(4).AlignItems(ui.Center).
					Border(.628, ui.RGBA(255, 255, 255, .25)).Background(ui.RGBA(119, 119, 119, .4)).Children(func() {
					ui.Text(c, names[len(names)-1]).Shrink(1).MinWidth(0).Padding(4, 0).FontSize(10).FixedLineHeight(14).TextColor(ui.Hex("#F2F1F0")).SingleLine()
					ui.Icon(c, referenceIcons["chevron-down"]).Shrink(0).Size(8, 8).TextColor(ui.RGBA(242, 241, 240, .75))
				})
			})
		ui.Column(c).Absolute().Bottom(38).Left(menuLeft).MaxWidth(196).MaxHeight(138).Padding(4).Radius(8).
			Border(.628, ui.RGBA(119, 119, 119, .25)).Background(ui.Hex("#272525")).
			Shadow(0, 1.256, 1.256, 0, ui.RGBA(17, 17, 17, .03)).Shadow(0, 2.511, 5.022, -1.256, ui.RGBA(17, 17, 17, .05)).Shadow(0, 7.533, 12.555, -3.767, ui.RGBA(17, 17, 17, .10)).
			Children(func() {
				if showAdd {
					ui.Row(c).MaxWidth(183).Height(22).Padding(4, 6).AlignItems(ui.Center).Children(func() {
						hubText(c, "添加另一种语言").FontSize(10).FixedLineHeight(14).TextColor(ui.Hex("#F2F1F0")).SingleLine()
					})
					ui.Box(c).FillWidth().Padding(2, 6).Children(func() {
						ui.Box(c).FillWidth().Height(1).Background(ui.RGBA(119, 119, 119, .15))
					})
				}
				for i, name := range names {
					row := ui.Row(c.Key("preview-"+strconv.Itoa(i))).MinWidth(100).MaxWidth(183).Height(22).Padding(4, 6).Radius(4).AlignItems(ui.Center)
					if i == len(names)-1 {
						row.Background(ui.RGBA(119, 119, 119, .25))
					}
					row.Children(func() {
						ui.Text(c, name).FontSize(10).FixedLineHeight(14).TextColor(ui.Hex("#F2F1F0")).SingleLine()
					})
				}
			})
	})
}

type translationLanguageDrag struct{ Code string }

// translationTargetPicker is pn (DyuUATRn.js:3199-3436): the selected
// languages in a 12px-radius list with drag reordering and removal, an add
// row, and the searchable To dropdown once it is clicked.
func (a *App) translationTargetPicker(c *ui.Context, p palette) {
	codes := slices.Clone(a.settings.TranslationTargets)
	full := len(codes) >= maxTranslationTargets
	adding := a.addingTranslationTarget && !full
	ui.Column(c).FillWidth().Children(func() {
		if len(codes) > 0 || !adding {
			list := ui.Column(c.Key("target-list")).FillWidth().Radius(12).Border(1, p.borderThin).Clip()
			list.Children(func() {
				for i, code := range codes {
					a.translationTargetRow(c, p, codes, i, code, !adding && i == len(codes)-1)
				}
				if !adding {
					a.translationTargetAddRow(c, p, len(codes), full)
				}
			})
		}
		if adding {
			margin := float32(1)
			if len(codes) == 0 {
				margin = 2
			}
			code, changed, _ := languageDropdown(c, p, "translation-target-search", "翻译目标", "", languageChoices, languageDropdownOptions{
				width: 400, autoOpen: true, selected: codes, history: a.translationTargetHistory,
				maxHeight: 250, openIcon: "target-close", topMargin: margin,
				onOpen: func(open bool) {
					if !open {
						a.addingTranslationTarget = false
					}
				},
			})
			if changed {
				a.chooseTranslationTarget(code)
			}
		}
	})
}

// translationTargetRow is Wo with pn's drag handlers.
func (a *App) translationTargetRow(c *ui.Context, p palette, codes []string, i int, code string, last bool) {
	ui.Column(c.Key("target-" + code)).FillWidth().Children(func() {
		if i > 0 {
			ui.Box(c).FillWidth().Height(1).Background(p.borderThick)
		}
		row := ui.Row(c.Key("row")).FillWidth().Height(40).Padding(4, 4, 4, 16).Gap(8).AlignItems(ui.Center).
			Cursor(ui.CursorGrab).Drag(translationLanguageDrag{code}).
			Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Colors: true})
		dragging := row.Dragging()
		over, isOver := ui.DragOver[translationLanguageDrag](row)
		if dragging {
			row.Opacity(.5)
		}
		if row.Hovered() || (isOver && over.Code != code && len(codes) > 1) {
			row.Background(p.fillHover)
		}
		hover := row.Animate("hover", boolOpacity(row.Hovered() && !dragging), 200*time.Millisecond)
		row.Children(func() {
			if !dragging {
				ui.Row(c).Absolute().Left(2).Top(0).Bottom(0).AlignItems(ui.Center).Opacity(hover).PassThrough().Children(func() {
					ui.Icon(c, languageDragIcon).Size(12, 12).TextColor(p.textPrimary)
				})
			}
			ui.Text(c, languageLabel(c, code)).Grow(1).Basis(0).MinWidth(0).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).SingleLine()
			if len(codes) > 1 && !dragging {
				del := ui.ButtonBase(c.Key("remove")).Shrink(0).Padding(8).Radius(4).Center().Opacity(hover).Disabled(hover == 0).
					Label(localized(c, "移除") + " " + languageLabel(c, code)).Tooltip(localized(c, "移除"))
				color := p.textTertiary
				if del.Hovered() {
					del.Background(p.errorDecorateOp)
					color = p.errorMain
				}
				del.Children(func() { ui.Icon(c, referenceIcons["target-trash"]).Size(14, 14).TextColor(color) })
				if del.Clicked() {
					a.removeTranslationTarget(code)
				}
			}
		})
		if item, ok := ui.Drop[translationLanguageDrag](row); ok && len(codes) > 1 {
			a.reorderTranslationTarget(item.Code, code)
		}
	})
}

// translationTargetAddRow is pn's "Add (another) language" row: accent,
// or disabled with a tooltip once three targets are chosen.
func (a *App) translationTargetAddRow(c *ui.Context, p palette, count int, full bool) {
	label := "添加另一种语言"
	if count == 0 {
		label = "添加语言"
	}
	ui.Column(c.Key("add-target")).FillWidth().Children(func() {
		if count > 0 {
			ui.Box(c).FillWidth().Height(1).Background(p.borderThick)
		}
		b := ui.ButtonBase(c.Key("add-translation-target")).FillWidth().MinHeight(40).Padding(4, 16).Justify(ui.Start).
			Label(localized(c, "翻译目标") + ": " + localized(c, label))
		color := p.accent
		if full {
			color = p.textDisable
			b.Cursor(ui.CursorNotAllowed).Tooltip(localized(c, "选择最多 3 种目标语言。移除一种以添加另一种。"))
		} else if b.Hovered() {
			b.Background(ui.RGBA(119, 119, 119, .05))
		}
		b.Children(func() { hubText(c, label).FontSize(14).FixedLineHeight(22).TextColor(color) })
		if b.Clicked() && !full {
			a.addingTranslationTarget = true
		}
	})
}

// chooseTranslationTarget is _0x1fa2bb: a chosen selected language is
// removed (never the last), a new one is added up to three.
func (a *App) chooseTranslationTarget(code string) {
	codes := a.settings.TranslationTargets
	if slices.Contains(codes, code) {
		if len(codes) <= 1 {
			return
		}
		a.removeTranslationTarget(code)
	} else {
		if len(codes) >= maxTranslationTargets {
			return
		}
		a.settings.TranslationTargets = append(slices.Clone(codes), code)
		_ = a.commitSettings()
	}
	// storageKey history Ro: the chosen language moves to the front.
	a.translationTargetHistory = append([]string{code}, slices.DeleteFunc(slices.Clone(a.translationTargetHistory), func(v string) bool { return v == code })...)
	a.addingTranslationTarget = false
}

func (a *App) removeTranslationTarget(code string) {
	if len(a.settings.TranslationTargets) <= 1 {
		return
	}
	a.settings.TranslationTargets = slices.DeleteFunc(slices.Clone(a.settings.TranslationTargets), func(value string) bool { return value == code })
	_ = a.commitSettings()
}

func (a *App) reorderTranslationTarget(from, to string) {
	values := slices.Clone(a.settings.TranslationTargets)
	i, j := slices.Index(values, from), slices.Index(values, to)
	if i < 0 || j < 0 || i == j {
		return
	}
	values = slices.Delete(values, i, i+1)
	values = slices.Insert(values, j, from)
	a.settings.TranslationTargets = values
	_ = a.commitSettings()
}
