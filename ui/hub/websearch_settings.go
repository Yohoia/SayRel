package hub

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

func (a *App) SetWebSearch(config websearch.Config, save func(websearch.Config) error) {
	if config.Provider == "" {
		config.Provider = "deepseek"
	}
	a.webSearch, a.webSearchSaved, a.onSaveWebSearch = config, config, save
}

// Reuse the SayRel provider editor fields and existing Typeless tokens.
// Firecrawl configuration is a local-adapter addition, not a Typeless setting.
func (a *App) webSearchSettings(c *ui.Context, p palette) {
	ui.Column(c).Gap(16).MaxWidth(620).Children(func() {
		provider := "DeepSeek"
		if a.webSearch.Provider == "firecrawl" {
			provider = "Firecrawl"
		}
		ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			hubText(c, provider).FontSize(18).FixedLineHeight(26).FontWeight(600).TextColor(p.textPrimary)
			providerButton(c, "web-search-provider", provider, false).Menu(func(m *ui.Menu) {
				for _, option := range []struct{ id, label string }{{"deepseek", "DeepSeek"}, {"firecrawl", "Firecrawl"}} {
					if m.Item(option.label).Checked(a.webSearch.Provider == option.id).Chosen() {
						a.webSearch.Provider = option.id
						a.webSearchMessage = ""
					}
				}
			})
		})
		hubText(c, "在答案卡中回答联网问题，并附上网页来源。检索使用口述内容；网页正文交给当前文本润色模型生成答案。").FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
		ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
			hubText(c, "启用网页检索").Grow(1).FontSize(14).TextColor(p.textPrimary)
			typelessSwitch(c, p, "web-search-enabled", "网页检索开关", &a.webSearch.Enabled)
		})
		if a.webSearch.Provider == "firecrawl" {
			providerField(c, "web-search-key", "Firecrawl API Key", &a.webSearch.APIKey, true, "输入 Firecrawl API Key")
		} else {
			hubText(c, "复用当前 DeepSeek 润写模型的 API Key，无需单独填写检索凭据。每次搜索的问题最多 128 个字符。").FontSize(13).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
		}
		if a.webSearch.Provider == "firecrawl" && a.webSearch.CredentialsUnavailable {
			hubText(c, "无法读取检索凭据。请重新填写 API Key；原有凭据已保留。").FontSize(13).TextColor(c.Theme().Danger).Wrap()
		}
		if a.webSearch.Provider == "firecrawl" {
			ui.Link(c, localized(c, "获取 Firecrawl API Key"), "https://www.firecrawl.dev/app/api-keys").FontSize(13).TextColor(p.textSecondary)
		}
		if a.webSearchMessage != "" {
			hubText(c, a.webSearchMessage).FontSize(13).TextColor(p.textSecondary).Wrap()
		}
		ui.Row(c).Gap(12).Children(func() {
			if providerButton(c, "web-search-save", "保存", true).Clicked() {
				a.saveWebSearch()
			}
			if providerButton(c, "web-search-reset", "取消", false).Clicked() {
				a.webSearch = a.webSearchSaved
				a.webSearchMessage = ""
			}
		})
	})
}

func (a *App) saveWebSearch() {
	next := a.webSearch
	next.APIKey = strings.TrimSpace(next.APIKey)
	if next.Enabled && next.Provider == "firecrawl" && next.APIKey == "" {
		a.webSearchMessage = "启用前请填写 Firecrawl API Key。"
		return
	}
	if next.Enabled && next.Provider == "deepseek" {
		p, _, ok, err := providers.SelectedProvider(a.providers, providers.ServiceRefinement)
		if err != nil || !ok || !providers.SupportsDeepSeekSearch(p) {
			a.webSearchMessage = "请先配置并选择 DeepSeek 润写模型，再启用 DeepSeek 网页检索。"
			return
		}
	}
	if a.onSaveWebSearch != nil {
		if err := a.onSaveWebSearch(next); err != nil {
			a.webSearchMessage = err.Error()
			return
		}
	}
	if next.APIKey != "" {
		next.CredentialsUnavailable = false
	}
	a.webSearch, a.webSearchSaved = next, next
	a.webSearchMessage = "已保存"
}
