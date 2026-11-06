package hub

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/providers"
)

// Provider structure and elements come from SayRel's Providers.tsx:
// service tabs, provider cards, editor fields, models and action footer.
// All visual tokens come from the current Typeless palette.
type providerResult struct {
	generation int
	message    string
	err        error
	models     []string
	fetched    bool
	kind       ToastKind
}

func (a *App) SetUnavailableProviders(ids []string) { a.unavailableProviders = slices.Clone(ids) }

func (a *App) SetProviders(state providers.ServiceProviders, save func(providers.ServiceProviders) error) {
	a.providers = state
	a.onSaveProviders = save
}

func providerButton(c *ui.Context, key, label string, primary bool) ui.Element {
	p := paletteFor(c.Theme().Dark)
	b := ui.ButtonBase(c.Key(key)).Height(38).Padding(0, 16).Radius(10).Border(1, p.borderThin).Label(localized(c, label))
	background, color := p.backgroundTopLayer, p.textSecondary
	if primary {
		background, color = actionLight, ui.Hex("#FFFFFF")
		if c.Theme().Dark {
			background, color = actionDark, ui.Hex("#111111")
		}
	}
	if b.Hovered() {
		background = p.fillHover.Over(background)
	}
	b.Background(background).Children(func() { hubText(c, label).FontSize(13).FixedLineHeight(20).FontWeight(500).TextColor(color) })
	return b
}

func (a *App) providersPage(c *ui.Context, p palette) {
	width, _ := c.Size()
	// Two wider cards preserve the provider identity; narrow windows use one.
	contentWidth := max(contentMinWidth, width-sidebarWidth) - 2*contentPadX
	columns := 1
	if contentWidth >= 2*280+12 {
		columns = 2
	}
	ui.Column(c).Gap(24).Children(func() {
		if len(a.unavailableProviders) > 0 {
			hubText(c, "部分凭据无法读取或迁移。请重新输入标记服务商的凭据；若本地加密文件丢失，请先恢复备份。原有记录已保留。").FontSize(14).FixedLineHeight(20).TextColor(c.Theme().Danger).Wrap()
		}
		pageHeading(c, p, "服务商", nil)
		ui.Row(c).Gap(24).Children(func() {
			for i, label := range []string{"语音转写", "文本润色", "网页检索"} {
				b := ui.ButtonBase(c.Key("provider-tab-"+label)).Padding(9, 0, 12, 0).Label(localized(c, label))
				if a.providerTab == i {
					b.BorderWidth(0, 0, 2, 0).BorderColor(p.textPrimary)
				}
				b.Children(func() { hubText(c, label).FontSize(14).FixedLineHeight(20).TextColor(p.textPrimary) })
				if b.Clicked() {
					a.providerTab = i
					a.pageScroll.Y = 0
				}
			}
		})
		if a.providerTab == 2 {
			a.webSearchSettings(c, p)
			return
		}
		ui.Column(c).Gap(14).Children(func() {
			ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
				title := "语音转写服务商"
				if a.providerTab == 1 {
					title = "文本润色服务商"
				}
				hubText(c, title).FontSize(18).FixedLineHeight(26).FontWeight(600).TextColor(p.textPrimary)
				if providerButton(c, "provider-add", "添加", false).Height(34).Clicked() {
					service, protocol := providers.ServiceTranscription, "openai-transcription"
					if a.providerTab == 1 {
						service, protocol = providers.ServiceRefinement, "openai-chat"
					}
					a.openProvider(providers.Profile{ID: fmt.Sprintf("custom-%d", time.Now().UnixNano()), PresetID: "custom", Name: "自定义服务商", Service: service, Protocol: protocol, ResourceID: "volc.bigasr.sauc.duration", APIVersion: "2024-10-21", ThinkingMode: "auto"}, "")
				}
			})
			ui.Grid(c).Columns(columns).Gap(12).Children(func() {
				for _, profile := range providers.CatalogProfiles(a.providers) {
					if a.providerTab == 0 && profile.Service != providers.ServiceTranscription || a.providerTab == 1 && profile.Service != providers.ServiceRefinement {
						continue
					}
					selection := a.providers.Transcription
					saved := slices.ContainsFunc(a.providers.Profiles, func(v providers.Profile) bool { return v.ID == profile.ID })
					if a.providerTab == 1 {
						selection = a.providers.Refinement
					}
					current := selection != nil && selection.ProviderID == profile.ID
					card := ui.ButtonBase(c.Key("provider-"+profile.ID)).Column().Height(96).Padding(18, 16, 14, 16).Gap(14).Radius(10).Border(1, p.borderThin).Label(localized(c, profile.Name)).AlignItems(ui.Stretch).Justify(ui.Start)
					if current {
						card.Background(p.backgroundTopLayer).BorderColor(p.textPrimary)
					} else if card.Hovered() {
						card.Background(p.fillHover)
					}
					card.Children(func() {
						ui.Row(c).Gap(8).Height(32).Shrink(0).AlignItems(ui.Center).Children(func() {
							if logo := allProviderLogos[profile.PresetID]; logo != nil {
								ui.Image(c, logo).Size(32, 32).Fit(ui.Contain)
							} else {
								ui.Box(c).Size(32, 32).Radius(10).Center().Background(p.fillSelected).Children(func() {
									hubText(c, providerInitial(profile.Name)).FontSize(14).FontWeight(590).TextColor(p.textPrimary)
								})
							}
							hubText(c, profile.Name).Grow(1).Basis(0).FontSize(15).FixedLineHeight(22).FontWeight(550).TextColor(p.textPrimary).SingleLine().Tooltip(localized(c, profile.Name))
							status := p.textTertiary
							if profile.Enabled {
								status = c.Theme().Success
							}
							ui.Box(c).Size(6, 6).Radius(10).Background(status)
						})
						label := "点击配置"
						if slices.Contains(a.unavailableProviders, profile.ID) {
							label = "重新输入凭据"
						} else if current {
							label = strings.ReplaceAll(localized(c, "使用中 · {{model}}"), "{{model}}", selection.Model)
						} else if saved && providers.ProviderConfigurationIssue(profile) == "" {
							label = "已配置"
						} else if saved && !profile.Enabled {
							label = "已停用"
						}
						ui.Row(c).Gap(4).Height(16).Shrink(0).AlignItems(ui.Center).Children(func() {
							hubText(c, label).Grow(1).Basis(0).FontSize(13).FixedLineHeight(16).TextColor(p.textTertiary).SingleLine().Tooltip(localized(c, label))
							hubText(c, "›").FontSize(16).TextColor(p.textTertiary)
						})
					})
					if card.Clicked() {
						model := ""
						if current {
							model = selection.Model
						}
						a.openProvider(profile, model)
					}
				}
			})
		})
	})
}

func (a *App) openProvider(profile providers.Profile, model string) {
	profile.Models = slices.Clone(profile.Models)
	a.providerDraft = profile
	a.providerBaseline = profile
	a.providerBaseline.Models = slices.Clone(profile.Models)
	a.providerVolcLegacy = profile.APIKey == "" && profile.AppID != ""
	if slices.Contains(profile.Models, profile.PreferredModel) {
		model = profile.PreferredModel
	}
	a.providerModel = model
	if model == "" && len(profile.Models) > 0 {
		a.providerModel = profile.Models[0]
	}
	a.providerBaselineModel = a.providerModel
	a.providerDialog = true
	a.providerShowSecret = false
	a.providerError = ""
	a.providerModelInput = ""
	a.providerGeneration++
	a.providerTesting = false
}

func (a *App) collectProviderResults() {
	if a.providerResults == nil {
		return
	}
	for {
		select {
		case result, ok := <-a.providerResults:
			if !ok {
				a.providerResults = nil
				return
			}
			if a.providerDialog && result.generation == a.providerGeneration {
				a.providerTesting = false
				message, kind := result.message, result.kind
				a.providerError = ""
				if result.err == nil && (result.fetched || result.models != nil) {
					for _, model := range result.models {
						if !slices.Contains(a.providerDraft.Models, model) {
							a.providerDraft.Models = append(a.providerDraft.Models, model)
						}
					}
					if len(result.models) == 0 {
						message, kind = "服务商未返回可用模型。", ToastInfo
					} else {
						message, kind = "模型已加载", ToastSuccess
					}
					if len(a.providerDraft.Models) > 200 {
						a.providerDraft.Models = a.providerDraft.Models[:200]
					}
					if !slices.Contains(a.providerDraft.Models, a.providerModel) {
						a.providerModel = ""
						if len(result.models) > 0 {
							a.providerModel = result.models[0]
						}
					}
				}
				if result.err != nil {
					a.providerError = result.err.Error()
					message, kind = result.err.Error(), ToastError
				}
				if kind == ToastError {
					a.providerError = message
				}
				a.ShowToast(message, kind)
			}
		default:
			return
		}
	}
}

func (a *App) providerEditor(c *ui.Context, p palette) {
	before := a.providerDraft
	before.Models = slices.Clone(before.Models)
	beforeModel, beforeInput := a.providerModel, a.providerModelInput
	draft := &a.providerDraft
	wasOpen := a.providerDialog
	preset := providerPreset(draft.PresetID)
	ui.DialogBase(c, &a.providerDialog, func(backdrop, panel ui.Element) {
		backdrop.Background(p.scrim)
		panel.Column().Width(700).MaxWidthPercent(90).Height(650).MaxHeightPercent(90).Padding(24).Radius(12).Background(p.backgroundTopLayer).Gap(20)
		panel.Children(func() {
			hubText(c, "配置服务商").FontSize(22).FixedLineHeight(28).FontWeight(500).TextColor(p.textPrimary)
			scroll(c.Key("provider-editor-" + draft.ID)).Grow(1).Children(func() {
				ui.Column(c).Padding(0, 8, 4, 0).Gap(18).Children(func() {
					ui.Row(c).Gap(10).Children(func() {
						if logo := allProviderLogos[draft.PresetID]; logo != nil {
							ui.Image(c, logo).Size(40, 40).Fit(ui.Contain)
						}
						ui.Column(c).Grow(1).Basis(0).Gap(4).Children(func() {
							hubText(c, draft.Name).FontSize(21).FixedLineHeight(28).FontWeight(600).TextColor(p.textPrimary).Wrap()
							if preview := providers.RequestPreview(*draft, a.providerModel); preview != "" {
								hubText(c, preview).FontSize(13).FixedLineHeight(18).TextColor(p.textTertiary).Wrap().Selectable()
							}
						})
						ui.Row(c).Gap(8).Children(func() {
							label := "已停用"
							if draft.Enabled {
								label = "已启用"
							}
							hubText(c, label).FontSize(13).FixedLineHeight(18).TextColor(p.textTertiary)
							typelessSwitch(c, p, "provider-enabled", "启用服务商", &draft.Enabled)
						})
					})
					editableProtocol := draft.PresetID == "" || draft.PresetID == "custom" || draft.PresetID == "asr-openai" || draft.PresetID == "asr-audio-chat" || draft.PresetID == "llm-openai_compatible"
					fields := ui.Row(c).Gap(16).AlignItems(ui.Start)
					width, _ := c.Size()
					if width <= 760 {
						fields.Column()
					}
					fields.Children(func() {
						nameField := providerField(c, "provider-name", "名称", &draft.Name, false)
						if width > 760 {
							nameField.Grow(1).Basis(0)
						} else {
							nameField.FillWidth()
						}
						if editableProtocol {
							protocolField := ui.Column(c).Gap(8)
							if width > 760 {
								protocolField.Grow(1).Basis(0)
							} else {
								protocolField.FillWidth()
							}
							protocolField.Children(func() {
								hubText(c, "协议").FontSize(13).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
								providerButton(c, "provider-protocol", providers.ProtocolLabels[draft.Protocol], false).Menu(func(m *ui.Menu) {
									protocols := providers.RefinementProtocols
									if draft.Service == providers.ServiceTranscription {
										protocols = providers.TranscriptionProtocols
									}
									for _, protocol := range protocols {
										if m.Item(providers.ProtocolLabels[protocol]).Checked(protocol == draft.Protocol).Chosen() {
											draft.Protocol = protocol
										}
									}
								})
							})
						}
					})
					if draft.Protocol != "local-whisper" {
						if draft.Protocol == "volcengine-asr" {
							row(c, p, "身份验证", "", func() {
								label := "API Key"
								if a.providerVolcLegacy {
									label = "App ID + Access Token"
								}
								providerButton(c, "provider-auth", label, false).Menu(func(m *ui.Menu) {
									for _, legacy := range []bool{false, true} {
										name := "API Key"
										if legacy {
											name = "App ID + Access Token"
										}
										if m.Item(localized(c, name)).Checked(a.providerVolcLegacy == legacy).Chosen() {
											a.providerVolcLegacy = legacy
											if legacy {
												draft.APIKey = ""
											} else {
												draft.AppID = ""
												draft.AccessToken = ""
											}
										}
									}
								})
							})
						}
						if draft.Protocol == "volcengine-asr" && a.providerVolcLegacy {
							providerField(c, "provider-appid", "App ID", &draft.AppID, false)
							a.providerSecretField(c, p, "provider-token", "Access Token", &draft.AccessToken, preset)
						} else {
							a.providerSecretField(c, p, "provider-key", "API Key / Access Token", &draft.APIKey, preset)
						}
						if draft.Protocol == "volcengine-asr" {
							providerField(c, "provider-resource", "Resource ID", &draft.ResourceID, false)
						}
					}
					endpointLabel := "API 基础 URL"
					if draft.Protocol == "local-whisper" {
						endpointLabel = "whisper-cli 可执行文件"
					}
					providerField(c, "provider-url", endpointLabel, &draft.Endpoint, false)
					if draft.Protocol == "azure-openai" {
						providerField(c, "provider-api-version", "API 版本", &draft.APIVersion, false)
					}
					if providers.SupportsDeepSeekThinking(*draft, a.providerModel) {
						ui.Column(c).Gap(8).Children(func() {
							hubText(c, "思考模式").FontSize(13).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
							ui.Row(c).Gap(8).Children(func() {
								for i, mode := range []string{"auto", "enabled", "disabled"} {
									b := providerButton(c, "thinking-"+mode, []string{"自动", "开启", "关闭"}[i], false)
									if mode == draft.ThinkingMode {
										b.Background(p.fillSelected).BorderColor(p.textPrimary)
									}
									if b.Clicked() {
										draft.ThinkingMode = mode
									}
								}
							})
							description := "自动模式在听写润写时使用低推理强度，其他写作任务沿用模型默认设置。"
							if draft.ThinkingMode == "enabled" {
								description = "此服务商已开启思考，使用模型标准推理强度，可能增加等待时间和 Token 用量。"
							}
							if draft.ThinkingMode == "disabled" {
								description = "此服务商已关闭思考，通常更快，但复杂纠正的准确性可能降低。"
							}
							hubText(c, description).FontSize(13).FixedLineHeight(20).TextColor(p.textTertiary).Wrap()
						})
					}
					ui.Column(c).Gap(8).Padding(18, 0, 0, 0).BorderWidth(1, 0, 0, 0).BorderColor(p.borderThin).Children(func() {
						modelLabel := "模型"
						if draft.Protocol == "local-whisper" {
							modelLabel = "本地模型文件路径"
						} else if draft.Protocol == "azure-openai" {
							modelLabel = "模型部署名称"
						}
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							hubText(c, modelLabel).Grow(1).FontSize(14).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
							if slices.Contains([]string{"openai-chat", "openai-responses", "anthropic", "gemini", "ollama"}, draft.Protocol) {
								if providerButton(c, "fetch-models", "获取模型", false).Height(28).Padding(0, 6).BorderWidth(0).Disabled(a.providerTesting).Clicked() {
									a.fetchProviderModels()
								}
							}
							if preset != nil && preset.DocsURL != "" {
								if providerInlineLink(c, p, "provider-docs", "模型文档 ↗").Clicked() {
									c.OpenURL(preset.DocsURL)
								}
							}
						})
						if preset != nil {
							for _, model := range preset.Models {
								if !slices.Contains(draft.Models, model) {
									if providerButton(c, "restore-model-"+model, "添加模型: "+model, false).Height(28).BorderWidth(0).Disabled(len(draft.Models) >= 200).Clicked() {
										draft.Models = append(draft.Models, model)
										if a.providerModel == "" {
											a.providerModel = model
										}
										a.ShowToast("模型已添加", ToastSuccess)
									}
								}
							}
						}
						if len(draft.Models) == 0 && draft.Protocol != "local-whisper" {
							hubText(c, "添加模型 ID，然后选择要使用的模型。").FontSize(13).FixedLineHeight(20).TextColor(p.textTertiary).Wrap()
						}

						for _, model := range slices.Clone(draft.Models) {
							ui.Row(c).Radius(10).Border(1, p.borderThin).Padding(0, 8, 0, 0).AlignItems(ui.Center).Children(func() {
								b := ui.ButtonBase(c.Key("model-" + model)).Grow(1).Padding(12).Gap(10).Label(localized(c, model)).Justify(ui.Start)
								b.Children(func() {
									dot := ui.Box(c).Size(16, 16).Radius(8).Border(1, p.borderThin).Center()
									if a.providerModel == model {
										dot.Children(func() { ui.Box(c).Size(8, 8).Radius(4).Background(p.textPrimary) })
									}
									hubText(c, model).FontSize(13).FixedLineHeight(20).TextColor(p.textPrimary).Wrap()
								})
								if b.Clicked() {
									a.providerModel = model
									a.providerError = ""
								}
								if compactIcon(c, p, "remove-model-"+model, "移除模型 "+model, "close").Clicked() {
									draft.Models = slices.DeleteFunc(draft.Models, func(v string) bool { return v == model })
									if a.providerModel == model {
										a.providerModel = ""
										if len(draft.Models) > 0 {
											a.providerModel = draft.Models[0]
										}
									}
									a.ShowToast("模型已移除", ToastSuccess)
								}
							})
						}
						ui.Row(c).Gap(8).Children(func() {
							placeholder, label := "输入模型 ID", "模型 ID"
							if draft.Protocol == "local-whisper" {
								placeholder, label = "/path/to/ggml-model.bin", "模型文件路径"
							}
							input := ui.TextInputBase(c.Key("model-input"), &a.providerModelInput).Grow(1).Height(40).Padding(8, 12).Radius(10).Border(1, p.borderThin).TextColor(p.textPrimary).Label(localized(c, label)).Placeholder(localized(c, placeholder))
							if providerButton(c, "model-add", "添加模型", false).Clicked() || input.Submitted() {
								model := strings.TrimSpace(a.providerModelInput)
								if utf8.RuneCountInString(model) > 200 || model == "" {
									a.providerFailure("请输入 1–200 个字符的模型 ID。")
									return
								}
								if slices.Contains(draft.Models, model) {
									a.providerFailure("此模型 ID 已存在。")
									return
								}
								if len(draft.Models) >= 200 {
									a.providerFailure("最多可添加 200 个模型。")
									return
								}
								if model != "" {
									draft.Models = append(draft.Models, model)
									if a.providerModel == "" {
										a.providerModel = model
									}
								}
								a.providerModelInput = ""
								a.ShowToast("模型已添加", ToastSuccess)
							}
						})
					})
				})
			})
			if a.providerError != "" {
				hubText(c, a.providerError).FontSize(13).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
			}
			ui.Row(c).Gap(8).Padding(16, 0, 6, 0).BorderWidth(1, 0, 0, 0).BorderColor(p.borderThin).Children(func() {
				label := "测试连接"
				if a.providerTesting {
					label = "测试中…"
				}
				if draft.Protocol != "local-whisper" {
					if providerButton(c, "provider-test", label, false).Disabled(a.providerTesting).Clicked() {
						a.testProvider()
					}
				}
				if slices.ContainsFunc(a.providers.Profiles, func(p providers.Profile) bool { return p.ID == draft.ID }) {
					if providerButton(c, "provider-remove", "移除配置", false).Disabled(a.providerTesting).Clicked() {
						a.confirm("移除此服务商配置？", "保存的配置和凭据将被移除，其默认模型也会被清除。", "移除", func() error {
							state := a.providers
							state.Profiles = slices.DeleteFunc(slices.Clone(state.Profiles), func(v providers.Profile) bool { return v.ID == draft.ID })
							if state.Transcription != nil && state.Transcription.ProviderID == draft.ID {
								state.Transcription = nil
							}
							if state.Refinement != nil && state.Refinement.ProviderID == draft.ID {
								state.Refinement = nil
							}
							if a.onSaveProviders != nil {
								if err := a.onSaveProviders(state); err != nil {
									return err
								}
							}
							a.providers = state
							a.providerDialog = false
							return nil
						})
					}
				}
				ui.Box(c).Grow(1)
				if providerButton(c, "provider-cancel", "取消", false).Clicked() {
					a.closeProvider()
				}
				if providerButton(c, "provider-save", "保存配置", true).Clicked() {
					a.saveProvider()
				}
			})
		})
	})
	if !reflect.DeepEqual(before, a.providerDraft) || beforeModel != a.providerModel || beforeInput != a.providerModelInput {
		a.providerGeneration++
		a.providerTesting = false
		a.providerError = ""
	}
	if wasOpen && !a.providerDialog {
		a.closeProvider()
	}
}

func providerPreset(id string) *providers.Preset {
	for i := range providers.Presets {
		if providers.Presets[i].ID == id {
			return &providers.Presets[i]
		}
	}
	return nil
}
func providerInitial(name string) string {
	for _, r := range name {
		return strings.ToUpper(string(r))
	}
	return "?"
}
func (a *App) closeProvider() {
	a.providerGeneration++
	a.providerTesting = false
	if !reflect.DeepEqual(a.providerDraft, a.providerBaseline) || a.providerModel != a.providerBaselineModel || strings.TrimSpace(a.providerModelInput) != "" {
		a.providerDialog = true
		a.confirm("放弃未保存的更改？", "未保存的更改将会丢失。", "放弃", func() error { a.providerDialog = false; return nil })
	} else {
		a.providerDialog = false
	}
}

func providerField(c *ui.Context, key, label string, value *string, secret bool, inputLabels ...string) ui.Element {
	p := paletteFor(c.Theme().Dark)
	field := ui.Column(c).Gap(8).Children(func() {
		if label != "" {
			hubText(c, label).FontSize(13).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
		}
		inputLabel := label
		if len(inputLabels) > 0 {
			inputLabel = inputLabels[0]
		}
		input := ui.TextInputBase(c.Key(key), value).Height(40).Padding(8, 12).Radius(10).Border(1, p.borderThin).Background(p.backgroundTopLayer).FontSize(13).TextColor(p.textPrimary).Label(localized(c, inputLabel))
		if secret {
			input.Password()
		}
	})
	return field
}

func (a *App) saveProvider() {
	draft := a.providerDraft
	draft.PreferredModel = a.providerModel
	validated, err := providers.ValidateProfile(draft, true)
	if err != nil {
		a.providerFailure(err.Error())
		return
	}
	draft = validated
	if a.providerModel == "" || !slices.Contains(draft.Models, a.providerModel) {
		a.providerFailure("请选择模型。")
		return
	}
	state := a.providers
	state.Profiles = slices.Clone(state.Profiles)
	found := false
	for i, profile := range state.Profiles {
		if profile.ID == draft.ID {
			state.Profiles[i] = draft
			found = true
		}
	}
	if !found {
		state.Profiles = append(state.Profiles, draft)
	}
	var choice *providers.Selection
	if providers.ProviderConfigurationIssue(draft) == "" {
		choice = &providers.Selection{ProviderID: draft.ID, Model: a.providerModel}
	}
	if draft.Service == providers.ServiceTranscription {
		if choice != nil || state.Transcription != nil && state.Transcription.ProviderID == draft.ID {
			state.Transcription = choice
		}
	} else {
		if choice != nil || state.Refinement != nil && state.Refinement.ProviderID == draft.ID {
			state.Refinement = choice
		}
	}
	if a.onSaveProviders == nil {
		a.providerFailure("服务商配置不可用。")
		return
	}
	if err := a.onSaveProviders(state); err != nil {
		a.providerFailure(err.Error())
		return
	}
	a.providers = state
	a.providerDraft = draft
	a.providerBaseline = draft
	a.providerBaselineModel = a.providerModel
	a.providerModelInput = ""
	a.providerDialog = false
	a.providerGeneration++
	a.ShowToast("保存成功", ToastSuccess)
}

func (a *App) providerFailure(message string) {
	a.providerError = message
	a.ShowToast(message, ToastError)
}

func (a *App) testProvider() {
	profile, err := providers.ValidateProfile(a.providerDraft, true)
	if err != nil {
		a.providerFailure(err.Error())
		return
	}
	if issue := providers.ProviderConfigurationIssue(profile); issue != "" {
		a.providerFailure(issue)
		return
	}

	if a.providerResults == nil {
		a.providerResults = make(chan providerResult, 8)
	}
	a.providerTesting = true
	a.providerError = ""
	a.providerGeneration++
	generation, model, results := a.providerGeneration, a.providerModel, a.providerResults
	profile.Models = slices.Clone(profile.Models)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		result := providers.TestProvider(ctx, profile, model)
		message, kind := result.Message, ToastError
		if result.OK {
			message = fmt.Sprintf("连接成功 · %d ms", result.LatencyMs)
			kind = ToastSuccess
		}
		select {
		case results <- providerResult{generation: generation, message: message, kind: kind}:
		default:
		}
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}

func (a *App) fetchProviderModels() {
	profile, err := providers.ValidateProfile(a.providerDraft, false)
	if err != nil {
		a.providerFailure(err.Error())
		return
	}
	if issue := providers.ModelsConfigurationIssue(profile); issue != "" {
		a.providerFailure(issue)
		return
	}

	if a.providerResults == nil {
		a.providerResults = make(chan providerResult, 8)
	}
	a.providerTesting = true
	a.providerError = ""
	a.providerGeneration++
	generation, results := a.providerGeneration, a.providerResults
	profile.Models = slices.Clone(profile.Models)
	go func() {
		models, err := providers.ListProviderModels(context.Background(), profile)
		select {
		case results <- providerResult{generation: generation, models: models, err: err, fetched: true}:
		default:
		}
		if a.win != nil {
			a.win.Invalidate()
		}
	}()
}
