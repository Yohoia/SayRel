package hub

import (
	"context"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/providers"
	"github.com/yohoia/mygo-sayrel/internal/websearch"
)

type searchProviderInfo struct{ id, name, help, docs string }

var searchProviderInfos = []searchProviderInfo{
	{"firecrawl", "Firecrawl", "https://www.firecrawl.dev/app/api-keys", "https://docs.firecrawl.dev/features/search"},
	{"tavily", "Tavily", "https://app.tavily.com/", "https://docs.tavily.com/documentation/api-reference/endpoint/search"},
}

type searchTestResult struct {
	generation int
	err        error
}

func searchProviderLogo(c *ui.Context, p palette, id string, size float32) {
	if id == "firecrawl" {
		ui.Image(c, allProviderLogos["search-firecrawl"]).Size(size, size).Fit(ui.Contain)
	} else {
		ui.Icon(c, referenceIcons["search-"+id]).Size(size, size).TextColor(p.textPrimary)
	}
}

func (a *App) SetWebSearch(config websearch.Config, save func(websearch.Config) error) {
	a.webSearch = config.Normalize()
	a.webSearchSaved = a.webSearch.Clone()
	a.onSaveWebSearch = save
}
func (a *App) persistWebSearch(next websearch.Config) error {
	if a.onSaveWebSearch != nil {
		if err := a.onSaveWebSearch(next.Clone()); err != nil {
			return err
		}
	}
	a.webSearch = next.Clone()
	a.webSearchSaved = next.Clone()
	return nil
}
func (a *App) webSearchSettings(c *ui.Context, p palette) {
	width, _ := c.Size()
	columns := 1
	if max(contentMinWidth, width-sidebarWidth)-2*contentPadX >= 572 {
		columns = 2
	}
	ui.Column(c).Gap(14).Children(func() {
		hubText(c, "网页检索服务商").FontSize(18).FixedLineHeight(26).FontWeight(600).TextColor(p.textPrimary)
		row(c, p, "启用网页检索", "在答案卡中回答联网问题，并附上网页来源。检索使用口述内容；网页正文交给当前文本润色模型生成答案。", func() {
			enabled := a.webSearch.Enabled
			if typelessSwitch(c, p, "web-search-enabled", "网页检索开关", &enabled).Changed() {
				next := a.webSearch.Clone()
				next.Enabled = enabled
				if enabled {
					var err error
					next, err = enableConfiguredSearch(next)
					if err != nil {
						a.ShowToast(err.Error(), ToastError)
						return
					}
				}
				if err := a.persistWebSearch(next); err != nil {
					a.ShowToast(err.Error(), ToastError)
				}
			}
		})
		ui.Grid(c).Columns(columns).Gap(12).Children(func() {
			for _, info := range searchProviderInfos {
				profile := a.webSearch.Profile(info.id)
				current := a.webSearch.Provider == info.id
				card := ui.ButtonBase(c.Key("search-"+info.id)).Column().Height(96).Padding(18, 16, 14, 16).Gap(14).Radius(10).Border(1, p.borderThin).Label(info.name).AlignItems(ui.Stretch).Justify(ui.Start)
				if current {
					card.Background(p.backgroundTopLayer).BorderColor(p.textPrimary)
				} else if card.Hovered() {
					card.Background(p.fillHover)
				}
				card.Children(func() {
					ui.Row(c).Gap(8).Height(32).Shrink(0).AlignItems(ui.Center).Children(func() {
						searchProviderLogo(c, p, info.id, 32)
						ui.Text(c, info.name).Grow(1).FontSize(15).FixedLineHeight(22).FontWeight(550).TextColor(p.textPrimary)
						color := p.textTertiary
						if profile.Enabled {
							color = c.Theme().Success
						}
						ui.Box(c).Size(6, 6).Radius(10).Background(color)
					})
					label := "点击配置"
					if profile.CredentialsUnavailable {
						label = "重新输入凭据"
					} else if current && a.webSearch.Enabled {
						label = "使用中"
					} else if current {
						label = "默认检索服务"
					} else if profile.APIKey != "" {
						label = "已配置"
					}
					ui.Row(c).Gap(4).Height(16).Children(func() {
						hubText(c, label).Grow(1).FontSize(13).FixedLineHeight(16).TextColor(p.textTertiary)
						hubText(c, "›").FontSize(16).TextColor(p.textTertiary)
					})
				})
				if card.Clicked() {
					a.closeSearchTest()
					a.searchDraft = profile
					a.searchBaseline = profile
					a.searchDefault = current
					a.searchBaselineDefault = current
					a.searchDialog = true
					a.searchError = ""
					a.providerShowSecret = false
					a.searchGeneration++
				}
			}
		})
	})
}
func (a *App) searchProviderEditor(c *ui.Context, p palette) {
	if !a.searchDialog {
		return
	}
	before := a.searchDraft
	beforeDefault := a.searchDefault
	wasOpen := a.searchDialog
	info := searchProviderInfos[0]
	for _, v := range searchProviderInfos {
		if v.id == a.searchDraft.Provider {
			info = v
		}
	}
	ui.DialogBase(c, &a.searchDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Column().Width(700).MaxWidthPercent(90).Height(500).MaxHeightPercent(90).Padding(24).Radius(12).Background(p.backgroundTopLayer).Gap(20)
		panel.Children(func() {
			hubText(c, "配置服务商").FontSize(22).FixedLineHeight(28).FontWeight(500).TextColor(p.textPrimary)
			scroll(c.Key("search-editor-" + info.id)).Grow(1).Children(func() {
				ui.Column(c).Padding(0, 8, 4, 0).Gap(18).Children(func() {
					ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
						searchProviderLogo(c, p, info.id, 40)
						ui.Text(c, info.name).Grow(1).FontSize(21).FontWeight(600).TextColor(p.textPrimary)
						typelessSwitch(c, p, "search-provider-enabled", "启用服务商", &a.searchDraft.Enabled)
					})
					a.providerSecretField(c, p, "search-api-key", "API Key / Access Token", &a.searchDraft.APIKey, &providers.Preset{HelpURL: info.help})
					ui.Row(c).AlignItems(ui.Center).Children(func() {
						hubText(c, "API 基础 URL").Grow(1).FontSize(13).FontWeight(500).TextColor(p.textPrimary)
						if providerInlineLink(c, p, "search-docs", "接口文档 ↗").Clicked() {
							c.OpenURL(info.docs)
						}
					})
					providerField(c, "search-endpoint", "", &a.searchDraft.Endpoint, false, "检索 API 基础 URL")
					row(c, p, "默认检索服务", "", func() { typelessSwitch(c, p, "search-default", "作为默认检索服务", &a.searchDefault) })
					if a.searchDraft.CredentialsUnavailable {
						hubText(c, "无法读取检索凭据。请重新填写 API Key；原有凭据已保留。").FontSize(13).TextColor(c.Theme().Danger).Wrap()
					}
					hubText(c, "测试连接会执行一次固定关键词检索。").FontSize(13).TextColor(p.textTertiary).Wrap()
				})
			})
			if a.searchError != "" {
				hubText(c, a.searchError).FontSize(13).FixedLineHeight(20).TextColor(c.Theme().Danger).Wrap()
			}
			ui.Row(c).Gap(8).Padding(16, 0, 6, 0).BorderWidth(1, 0, 0, 0).BorderColor(p.borderThin).Children(func() {
				label := "测试连接"
				if a.searchTesting {
					label = "测试中…"
				}
				if providerButton(c, "search-test", label, false).Disabled(a.searchTesting).Clicked() {
					a.testSearchProvider()
				}
				ui.Box(c).Grow(1)
				if providerButton(c, "search-cancel", "取消", false).Clicked() {
					a.requestCloseSearch()
					wasOpen = false
				}
				if providerButton(c, "search-save", "保存配置", true).Clicked() {
					a.saveSearchProvider()
					wasOpen = false
				}
			})
		})
	})
	if before.Enabled && !a.searchDraft.Enabled {
		a.searchDefault = false
	}
	if before != a.searchDraft || beforeDefault != a.searchDefault {
		a.closeSearchTest()
		a.searchGeneration++
	}
	if wasOpen && !a.searchDialog {
		a.searchDialog = true
		a.requestCloseSearch()
	}
}
func (a *App) requestCloseSearch() {
	if a.searchDraft != a.searchBaseline || a.searchDefault != a.searchBaselineDefault {
		a.confirm("放弃未保存的更改？", "未保存的更改将会丢失。", "放弃", func() error { a.searchDialog = false; a.closeSearchTest(); a.searchGeneration++; return nil })
		return
	}
	a.searchDialog = false
	a.closeSearchTest()
	a.searchGeneration++
}
func (a *App) closeSearchTest() {
	if a.searchCancel != nil {
		a.searchCancel()
		a.searchCancel = nil
	}
	a.searchTesting = false
}
func (a *App) searchFailure(message string) {
	a.searchError = message
	a.ShowToast(message, ToastError)
}
func (a *App) saveSearchProvider() {
	draft, err := websearch.Validate(a.searchDraft, a.searchDraft.Enabled || a.searchDefault)
	if err != nil {
		a.searchFailure(err.Error())
		return
	}
	if a.searchDefault && !draft.Enabled {
		a.searchFailure("请先启用服务商，再设为默认。")
		return
	}
	if draft.APIKey != "" {
		draft.CredentialsUnavailable = false
	}
	next := a.webSearch.Clone()
	next.Put(draft)
	useDefault := a.searchDefault
	// Like the original provider editor's activateModel save path, a first
	// usable provider gets a default without requiring a second selection.
	// Saving configuration alone does not turn on the global search switch.
	if next.Provider == "" && !useDefault && draft.Enabled && draft.APIKey != "" {
		next.Provider = draft.Provider
		useDefault = true
	}
	if useDefault {
		if next.Provider != draft.Provider {
			next.Enabled = true
		}
		next.Provider = draft.Provider
	} else if next.Provider == draft.Provider {
		next.Provider = ""
		next.Enabled = false
	}
	if err := a.persistWebSearch(next); err != nil {
		a.searchFailure(err.Error())
		return
	}
	a.searchBaseline = draft
	a.searchDefault = useDefault
	a.searchBaselineDefault = useDefault
	a.searchDraft = draft
	a.searchDialog = false
	a.closeSearchTest()
	a.searchGeneration++
	a.ShowToast("已保存", ToastSuccess)
}
func (a *App) testSearchProvider() {
	draft, err := websearch.Validate(a.searchDraft, true)
	if err != nil {
		a.searchFailure(err.Error())
		return
	}
	a.closeSearchTest()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	a.searchCancel = cancel
	a.searchTesting = true
	a.searchError = ""
	a.searchGeneration++
	if a.searchResults == nil {
		a.searchResults = make(chan searchTestResult, 8)
	}
	generation, results := a.searchGeneration, a.searchResults
	run := a.searchTest
	if run == nil {
		run = func(ctx context.Context, p websearch.Profile) error {
			_, err := websearch.SearchProfile(ctx, p, "SayRel connection test")
			return err
		}
	}
	go func() {
		defer cancel()
		err := run(ctx, draft)
		select {
		case results <- searchTestResult{generation, err}:
		default:
		}
		a.invalidate()
	}()
}
func (a *App) collectSearchResults() {
	if a.searchResults == nil {
		return
	}
	for {
		select {
		case result := <-a.searchResults:
			if a.searchDialog && result.generation == a.searchGeneration {
				a.searchTesting = false
				if result.err != nil {
					a.searchFailure(result.err.Error())
				} else {
					a.searchError = ""
					a.ShowToast("连接成功", ToastSuccess)
				}
			}
		default:
			return
		}
	}
}
