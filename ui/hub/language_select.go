package hub

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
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

// To: searchable, anchored language choices, never a second dialog.
func languageDropdown(c *ui.Context, p palette, key, title, current string, options []languageChoice, width float32, autoOpen bool, selected []string) (string, bool, bool) {
	host := ui.Box(c.Key(key)).Width(width).Height(40)
	query := ui.Local(host, "query", func() string { return "" })
	opened := ui.Local(host, "opened", func() bool { return false })
	var chosen string
	var changed bool
	var open bool
	host.Children(func() {
		cb := ui.ComboboxBase(c.Key("input"), query)
		if autoOpen && !*opened {
			cb.SetOpen(true)
			cb.Input.Focus()
			*opened = true
		}
		label := languageLabel(c, current)
		if current == "" {
			label = localized(c, "搜索语言")
		}
		cb.Input.Fill().Padding(6, 32, 6, 8).Radius(10).Border(1, ui.RGBA(119, 119, 119, .3)).Background(ui.Transparent).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).Placeholder(label).PlaceholderColor(p.textSecondary).Label(localized(c, title) + ": " + label)
		if cb.Input.Hovered() {
			cb.Input.BorderColor(p.textTertiary)
		}
		if cb.Input.Focused() {
			cb.Input.BorderColor(p.textPrimary)
		}
		ui.Icon(c, referenceIcons["chevron-down"]).Absolute().Right(8).Top(12).Size(16, 16).TextColor(p.textSecondary).PassThrough()
		cb.Popup(func(panel ui.Element) {
			panel.Column().Width(width).MaxHeight(258).Padding(4).Margin(8, 0, 0, 0).Radius(8).Border(1, p.borderThin).Background(p.backgroundTopLayer).Shadow(0, 4, 8, -2, ui.RGBA(17, 17, 17, .12))
			panel.Children(func() {
				scroll(c).MaxHeight(250).Children(func() {
					count := 0
					for _, option := range options {
						if cb.Filtering() && !strings.Contains(strings.ToLower(option.Code+" "+option.Native+" "+option.English+" "+option.Chinese), strings.ToLower(*query)) {
							continue
						}
						count++
						item := cb.Item(option.Code).FillWidth().Padding(8, 12).Margin(4, 0).Radius(8).Gap(8).AlignItems(ui.Center)
						if item.Highlighted() {
							item.Background(p.fillHover)
						}
						item.Children(func() {
							ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
								hubText(c, option.Native).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary)
								label := option.English
								if strings.HasPrefix(c.Locale(), "zh") {
									label = option.Chinese
								}
								if label != option.Native {
									hubText(c, label).FontSize(12).FixedLineHeight(14).TextColor(p.textTertiary)
								}
							})
							if option.Code == current || slices.Contains(selected, option.Code) {
								ui.Icon(c, referenceIcons["check"]).Size(12, 12).TextColor(p.textPrimary)
							}
						})
					}
					if count == 0 {
						cb.Item("").Disabled(true).Padding(8, 12).Children(func() { hubText(c, "没有选项").FontSize(14).TextColor(p.textTertiary) })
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
	})
	return chosen, changed, open
}

// Wx1/O6: 198×40 trigger and a menu of 36px options with a checkmark.
func settingDropdown(c *ui.Context, p palette, key, title, current string, options []languageOption) (string, bool) {
	selected := current
	sel := ui.SelectBase(c.Key(key), &selected)
	label := current
	for _, option := range options {
		if option.code == current {
			label = localized(c, option.label)
		}
	}
	sel.Trigger.Width(198).Height(40).Padding(4, 8).Radius(10).Border(1, ui.RGBA(119, 119, 119, .3)).Background(ui.Transparent).Gap(8).Label(localized(c, title) + ": " + label)
	if sel.Trigger.Hovered() {
		sel.Trigger.Background(p.fillHover)
	}
	sel.Trigger.Children(func() {
		hubText(c, label).Grow(1).Basis(0).FontSize(14).FixedLineHeight(16).TextColor(p.textSecondary).SingleLine()
		ui.Icon(c, referenceIcons["chevron-down"]).Size(16, 16).TextColor(p.textSecondary)
	})
	sel.Popup(func(panel ui.Element) {
		panel.Column().Width(198).Padding(4).Margin(4, 0, 0, 0).Radius(8).Border(1, p.borderThin).Background(p.backgroundTopLayer).Shadow(0, 4, 8, -2, ui.RGBA(17, 17, 17, .12))
		panel.Children(func() {
			for _, option := range options {
				item := sel.Item(option.code).Height(36).Padding(0, 12).Radius(8).Gap(8).AlignItems(ui.Center)
				if item.Highlighted() {
					item.Background(p.fillHover)
				}
				item.Children(func() {
					hubText(c, option.label).Grow(1).Basis(0).FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary).SingleLine()
					if option.code == current {
						ui.Icon(c, referenceIcons["check"]).Size(12, 12).TextColor(p.textPrimary)
					}
				})
			}
		})
	})
	return selected, sel.Trigger.Changed()
}
