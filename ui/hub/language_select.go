package hub

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/ui/locale"
)

type languageChoice struct {
	Code    string `json:"code"`
	Base    string `json:"base"`
	Native  string `json:"native"`
	English string `json:"en"`
	Chinese string `json:"zh"`
}

// Typeless DOsqn1Op.js Ze/If and its client language labels.
//
//go:embed languages.json
var languagesJSON []byte

//go:embed assets/language-drag.svg
var languageDragSVG []byte
var languageDragIcon = ui.MustParseSVG(languageDragSVG)
var rawLanguageChoices = func() []languageChoice {
	var rows []languageChoice
	if err := json.Unmarshal(languagesJSON, &rows); err != nil {
		panic(err)
	}
	return rows
}()

var languageChoices = func() []languageChoice {
	rows := slices.Clone(rawLanguageChoices)
	slices.SortStableFunc(rows, func(a, b languageChoice) int {
		if (a.Base == "zh") != (b.Base == "zh") {
			if a.Base == "zh" {
				return 1
			}
			return -1
		}
		return strings.Compare(strings.ToLower(a.English), strings.ToLower(b.English))
	})
	return rows
}()

func languageLabel(c *ui.Context, code string) string {
	key := "language_selector__option__" + strings.ReplaceAll(strings.ToLower(code), "-", "_")
	if !strings.HasPrefix(c.Locale(), "en") && locale.Canonical(c.Locale()) != "zh-CN" {
		if label := locale.Text(c.Locale(), key); label != "" {
			return label
		}
	}
	if code == "en" || code == "es" || code == "fr" {
		if label := locale.Text(c.Locale(), key); label != "" {
			return label
		}
	}
	for _, l := range languageChoices {
		if l.Code == code {
			if strings.HasPrefix(c.Locale(), "zh") {
				return l.Chinese
			}
			return l.English
		}
	}
	return localized(c, translationTargetsLabel([]string{code}))
}

// languageDropdownOptions are To's optional parts (DyuUATRn.js:2375).
type languageDropdownOptions struct {
	width     float32
	autoOpen  bool
	selected  []string        // selectedCodes: checks and leads the list
	history   []string        // storageKey history, most recent first
	maxHeight float32         // dropdownMaxHeight, Co (280) when zero
	openIcon  string          // popupIcon while open, the chevron otherwise
	onOpen    func(open bool) // onOpen/onClose
	topMargin float32         // sx mt
}

// languageDropdownOrder is To's option order (_0x1743ce): the selected
// codes, then the recently used ones newest first, a divider when either
// shows, then the rest sorted by English name with Chinese last (ko).
func languageDropdownOrder(options []languageChoice, selected, history []string) []languageChoice {
	byCode := map[string]languageChoice{}
	for _, o := range options {
		byCode[o.Code] = o
	}
	var lead, recent, rest []languageChoice
	for _, code := range selected {
		if o, ok := byCode[code]; ok {
			lead = append(lead, o)
		}
	}
	for _, code := range history {
		if o, ok := byCode[code]; ok && !slices.Contains(selected, code) && !slices.ContainsFunc(recent, func(r languageChoice) bool { return r.Code == code }) {
			recent = append(recent, o)
		}
	}
	for _, o := range options {
		if !slices.Contains(selected, o.Code) && !slices.Contains(history, o.Code) {
			rest = append(rest, o)
		}
	}
	slices.SortStableFunc(rest, func(a, b languageChoice) int {
		az, bz := chineseLanguageCodes[a.Code], chineseLanguageCodes[b.Code]
		if az != bz {
			if az {
				return 1
			}
			return -1
		}
		return strings.Compare(strings.ToLower(a.English), strings.ToLower(b.English))
	})
	out := append(lead, recent...)
	if len(out) > 0 {
		out = append(out, languageChoice{Code: "divider"})
	}
	return append(out, rest...)
}

// Bt in DyuUATRn.js:2313.
var chineseLanguageCodes = map[string]bool{"zh-CN": true, "zh-HK": true, "zh-TW": true}

// languageDropdown is To: a searchable input whose popup lists languages,
// anchored under it, never a second dialog.
func languageDropdown(c *ui.Context, p palette, key, title, current string, options []languageChoice, o languageDropdownOptions) (string, bool, bool) {
	host := ui.Box(c.Key(key)).Width(o.width).MinHeight(40).Margin(o.topMargin, 0, 0, 0)
	query := ui.Local(host, "query", func() string { return "" })
	opened := ui.Local(host, "opened", func() bool { return false })
	wasOpen := ui.Local(host, "was-open", func() bool { return false })
	selected := o.selected
	if selected == nil && current != "" {
		selected = []string{current}
	}
	var chosen string
	var changed, open bool
	host.Children(func() {
		cb := ui.ComboboxBase(c.Key("input"), query)
		if o.autoOpen && !*opened {
			cb.SetOpen(true)
			cb.Input.Focus()
			*opened = true
		}
		label := ""
		if current != "" {
			label = languageLabel(c, current)
		}
		// getOptionLabel shows the chosen language as the input's value,
		// secondary 14/22; the placeholder is "Search language".
		if !cb.Open() && *query == "" && label != "" {
			cb.Input.Placeholder(label).PlaceholderColor(p.textSecondary)
		} else {
			cb.Input.Placeholder(localized(c, "搜索语言")).PlaceholderColor(p.textTertiary)
		}
		cb.Input.FillWidth().MinHeight(40).Padding(6, 34, 6, 8).Radius(10).Border(1, p.borderThick).Background(ui.Transparent).
			FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).FocusRing(false)
		if label != "" {
			cb.Input.Label(localized(c, title) + ": " + label)
		} else {
			cb.Input.Label(localized(c, title) + ": " + localized(c, "搜索语言"))
		}
		active := cb.Input.Hovered() || cb.Input.Focused() || cb.Open()
		if cb.Input.Hovered() {
			cb.Input.BorderColor(p.borderThickHover)
		}
		if cb.Input.Focused() || cb.Open() {
			cb.Input.BorderColor(p.borderFocusTough).Shadow(0, 0, 0, 2, p.shadowFocus)
		}
		// endAdornment: right 5, an 8px-padded button with a 14px icon.
		iconColor := p.textSecondary
		if active {
			iconColor = p.textPrimary
		}
		if cb.Open() && o.openIcon != "" {
			b := ui.ButtonBase(c.Key("close")).Absolute().Right(9).Top(9).Size(22, 22).Radius(4).Center().Label(localized(c, "关闭"))
			if b.Hovered() {
				b.Background(p.fillHover)
			}
			b.Children(func() { ui.Icon(c, referenceIcons[o.openIcon]).Size(14, 14).TextColor(p.textPrimary) })
			if b.Clicked() {
				cb.SetOpen(false)
			}
		} else {
			icon := ui.Icon(c, referenceIcons["chevron-down"]).Absolute().Right(13).Top(13).Size(14, 14).TextColor(iconColor).PassThrough()
			if cb.Open() {
				icon.Rotate(180)
			}
		}
		maxHeight := o.maxHeight
		if maxHeight == 0 {
			maxHeight = 280
		}
		cb.Popup(func(panel ui.Element) {
			panel.Column().Width(o.width).Padding(0, 4).Margin(8, 0, 0, 0).Radius(8).Border(1, p.borderThin).Background(p.backgroundTopLayer).
				Shadow(0, 31, 18, 0, p.shadowQuaternary).Shadow(0, 10, 22, 0, p.shadowTertiary).Shadow(0, 3, 8, -2, p.shadowSecondary)
			panel.Children(func() {
				scroll(c).MaxHeight(maxHeight).Children(func() {
					count := 0
					for _, option := range languageDropdownOrder(options, selected, o.history) {
						if option.Code == "divider" {
							if !cb.Filtering() {
								ui.Box(c.Key("divider")).FillWidth().Height(1).Margin(4).Background(p.borderThin)
							}
							continue
						}
						if cb.Filtering() && !strings.Contains(strings.ToLower(option.Code+","+option.Native+","+option.English+","+option.Chinese), strings.ToLower(*query)) {
							continue
						}
						count++
						item := cb.Item(option.Code).FillWidth().Padding(8, 12).Margin(4, 0).Radius(8).AlignItems(ui.Center).
							Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Colors: true})
						// Only the pointer lights an option; the keyboard
						// highlight (.Mui-focused) stays transparent.
						if item.Hovered() {
							item.Background(p.fillHover)
						}
						item.Children(func() {
							ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).AlignItems(ui.Start).Children(func() {
								ui.Text(c, option.Native).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary)
								local := languageLabel(c, option.Code)
								ui.Text(c, local).FontSize(12).FixedLineHeight(14).TextColor(p.textTertiary)
							})
							if slices.Contains(selected, option.Code) {
								ui.Icon(c, referenceIcons["check-circle"]).Size(12, 12).Margin(0, 0, 0, 12).Shrink(0).TextColor(p.textPrimary)
							}
						})
					}
					if count == 0 {
						cb.Item("").Disabled(true).Padding(8, 12).Children(func() {
							hubText(c, "没有选项").FontSize(14).TextColor(p.textTertiary)
						})
					}
				})
			})
		})
		if value, ok := cb.Chosen(); ok && value != "" {
			chosen, changed = value, true
			*query = ""
		}
		if !cb.Open() {
			*query = ""
		}
		open = cb.Open()
		if open != *wasOpen {
			*wasOpen = open
			if o.onOpen != nil {
				o.onOpen(open)
			}
		}
	})
	return chosen, changed, open
}

// settingDropdown is Wx1 (DgIickWL.mjs:159755-159948): a 198×40 select
// on border.alert with a 16px chevron in a 32px box, and a menu of 36px
// options checked with Nx1. It opens upward when there is no room below.
func settingDropdown(c *ui.Context, p palette, key, title, current string, options []languageOption) (string, bool) {
	selected := current
	sel := ui.SelectBase(c.Key(key), &selected)
	label := current
	for _, option := range options {
		if option.code == current {
			label = localized(c, option.label)
		}
	}
	sel.Trigger.Width(198).Height(40).Padding(4, 4, 4, 8).Gap(4).Radius(10).Border(1, p.borderAlert).Background(ui.Transparent).
		Justify(ui.SpaceBetween).Label(localized(c, title) + ": " + label).FocusRing(false)
	hovered := sel.Trigger.Hovered()
	if hovered {
		sel.Trigger.Background(p.fillHover)
	}
	// .Mui-focused: text.primary border with shadow.focus of the dark
	// palette and shadow.tertiary of the light one, whatever the theme.
	if sel.Open() || sel.Trigger.FocusVisible() {
		sel.Trigger.BorderColor(p.textPrimary).Shadow(0, 0, 0, 2, ui.RGBA(242, 241, 240, .15)).Shadow(0, 0, 0, 2, ui.RGBA(17, 17, 17, .1))
	}
	sel.Trigger.Children(func() {
		hubText(c, label).Grow(1).Basis(0).MinWidth(0).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary).SingleLine()
		ui.Box(c).Size(32, 32).Shrink(0).Radius(999).Center().Children(func() {
			icon := ui.Icon(c, referenceIcons["chevron-down"]).Size(16, 16).TextColor(p.textSecondary)
			if hovered {
				icon.TextColor(p.textPrimary)
			}
			if sel.Open() {
				icon.Rotate(180)
			}
		})
	})
	sel.Popup(func(panel ui.Element) {
		panel.Column().Width(198).Padding(0, 4).Margin(8, 0, 0, 0).Radius(8).Border(1, p.borderThin).Background(p.backgroundTopLayer)
		settingsMenuShadow(c, p, panel)
		panel.Children(func() {
			for _, option := range options {
				item := sel.Item(option.code).Height(36).Padding(0, 12).Margin(4, 0).Radius(8).AlignItems(ui.Center).Justify(ui.SpaceBetween)
				if item.Hovered() || item.FocusVisible() {
					item.Background(p.fillHover)
				}
				item.Children(func() {
					hubText(c, option.label).Grow(1).Basis(0).FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary).SingleLine()
					if option.code == current {
						ui.Icon(c, referenceIcons["check-circle"]).Size(12, 12).Margin(0, 0, 0, 12).Shrink(0).TextColor(p.textPrimary)
					}
				})
			}
		})
	})
	return selected, sel.Trigger.Changed()
}

// variantDropdown is O6 as Kx1 styles it (DgIickWL.mjs:160020-160245): a
// borderless 32px select, hover fill.none.hover and fill.none.selected
// while open, Material ExpandMore/ExpandLess 20px on the right, and a
// menu opening upward, right-aligned, 8 above the trigger.
func variantDropdown(c *ui.Context, p palette, key, title, current string, options []languageOption) (string, bool) {
	selected := current
	sel := ui.SelectBase(c.Key(key), &selected)
	label := current
	for _, option := range options {
		if option.code == current {
			label = option.label
		}
	}
	sel.Trigger.Height(32).Padding(6, 12).Gap(6).Radius(8).Background(ui.Transparent).Label(localized(c, title) + ": " + label).
		FocusRing(false).Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Colors: true})
	switch {
	case sel.Open() || sel.Trigger.Focused():
		sel.Trigger.Background(p.fillSelected)
	case sel.Trigger.Hovered():
		sel.Trigger.Background(p.fillHover)
	}
	iconColor := p.textPrimary
	if c.Theme().Dark {
		iconColor = p.textTertiary
	}
	sel.Trigger.Children(func() {
		ui.Text(c, label).FontSize(14).FixedLineHeight(20).TextColor(p.textPrimary).SingleLine()
		icon := "expand-more"
		if sel.Open() {
			icon = "expand-less"
		}
		ui.Icon(c, referenceIcons[icon]).Size(20, 20).Shrink(0).TextColor(iconColor)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Column().Padding(4).Radius(8).Border(1, p.borderThin).Background(p.backgroundTopLayer).
			AttachTo(sel.Trigger, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, 8, 0)
		settingsMenuShadow(c, p, panel)
		panel.Children(func() {
			for i, option := range options {
				item := sel.Item(option.code).Padding(6, 8).Radius(4).Margin(0, 0, 2, 0).AlignItems(ui.Center)
				if i == len(options)-1 {
					item.Margin(0)
				}
				switch {
				case item.Hovered():
					item.Background(p.fillHover)
				case option.code == current:
					item.Background(p.fillSelected)
				}
				item.Children(func() {
					ui.Text(c, option.label).FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).SingleLine()
				})
			}
		})
	})
	return selected, sel.Trigger.Changed()
}

// settingsMenuShadow is _0x420130 (Fr): the light palette's three layers,
// or in dark mode the light palette's secondary/tertiary/quaternary.
func settingsMenuShadow(c *ui.Context, p palette, panel ui.Element) {
	if c.Theme().Dark {
		panel.Shadow(0, 3, 8, -2, ui.RGBA(17, 17, 17, .15)).Shadow(0, 10, 22, 0, ui.RGBA(17, 17, 17, .1)).Shadow(0, 31, 18, 0, ui.RGBA(17, 17, 17, .05))
		return
	}
	panel.Shadow(0, 2, 2, 0, ui.RGBA(17, 17, 17, .03)).Shadow(0, 4, 8, -2, p.shadowQuaternary).Shadow(0, 12, 20, -6, p.shadowTertiary)
}
