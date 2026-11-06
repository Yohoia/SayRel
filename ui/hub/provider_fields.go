package hub

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/providers"
)

func providerInlineLink(c *ui.Context, p palette, key, label string) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(20).Padding(0).Radius(2).
		Label(localized(c, label)).AlignItems(ui.Center)
	color := p.textTertiary
	if b.Hovered() {
		color = p.textSecondary
	}
	b.Gap(4).Children(func() {
		// Draw the rule below the text's line box instead of using the font's
		// underline metrics. Keep the external-link arrow outside the rule.
		text := localized(c, label)
		caption, external := strings.CutSuffix(text, " ↗")
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, caption).FontSize(12).FixedLineHeight(16).FontWeight(400).TextColor(color)
			ui.Box(c).Height(.5).FillWidth().Background(color)
		})
		if external {
			ui.Text(c, "↗").FontSize(12).FixedLineHeight(16).TextColor(color)
		}
	})
	return b
}

// Same secret-field structure and MUI glyphs as SayRel Providers.tsx;
// a shared 40px outline contains separate input and 32px eye-button areas.
func (a *App) providerSecretField(c *ui.Context, p palette, key, label string, value *string, preset *providers.Preset) {
	ui.Column(c).Gap(8).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			hubText(c, label).Grow(1).Basis(0).FontSize(13).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
			if preset != nil && preset.HelpURL != "" {
				if providerInlineLink(c, p, "provider-key-help", "获取 API Key ↗").Clicked() {
					c.OpenURL(preset.HelpURL)
				}
			}
		})
		field := ui.Row(c).Height(40).FillWidth().Padding(0, 4, 0, 0).
			AlignItems(ui.Center).Radius(10).Border(1, p.borderThin).Background(p.backgroundTopLayer)
		if field.FocusWithin() {
			field.BorderColor(c.Theme().Focus)
		}
		field.Children(func() {
			// Password glyphs can paint beyond padding. Bound and clip the
			// actual editor so long credentials cannot enter the button area.
			input := ui.TextInputBase(c.Key(key), value).Grow(1).Basis(0).MinWidth(0).
				Height(38).Padding(8, 12).Radius(9).BorderWidth(0).FocusRing(false).
				Background(ui.Transparent).Clip().FontSize(13).TextColor(p.textPrimary).
				Label(localized(c, label))
			if !a.providerShowSecret {
				input.Password()
			}
			name, icon := "显示凭据", "provider-eye"
			if a.providerShowSecret {
				name, icon = "隐藏凭据", "provider-eye-off"
			}
			button := ui.ButtonBase(c.Key("provider-reveal")).Size(32, 32).Shrink(0).
				Radius(6).Center().Selected(a.providerShowSecret).
				Label(localized(c, name)).Tooltip(localized(c, name))
			color := p.textTertiary
			if button.Hovered() {
				button.Background(p.fillHover)
				color = p.textPrimary
			}
			button.Children(func() { ui.Icon(c, referenceIcons[icon]).Size(18, 18).TextColor(color) })
			if button.Clicked() {
				a.providerShowSecret = !a.providerShowSecret
			}
		})
	})
}
