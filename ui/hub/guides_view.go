package hub

import (
	"embed"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/recording"
	"github.com/yohoia/mygo-sayrel/ui/brand"
)

// Original onboarding backgrounds: 5Il34t3K, 2hLN7eco and BdWIyy5_.
//
//go:embed assets/guide-*.webp
var guideAssetFS embed.FS
var guideImages = func() map[string]ui.ImageSource {
	result := map[string]ui.ImageSource{}
	for _, name := range []string{"intro", "done", "microphone"} {
		data, err := guideAssetFS.ReadFile("assets/guide-" + name + ".webp")
		if err != nil {
			panic(err)
		}
		image, err := ui.DecodeImage(data)
		if err != nil {
			panic(err)
		}
		result[name] = image
	}
	return result
}()

func guideButton(c *ui.Context, p palette, key, label string, primary bool) ui.Element {
	return pillButton(c, p, key, label, primary).Height(40).Padding(8, 16).
		Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Colors: true})
}

func guideTitle(c *ui.Context, p palette, title string) {
	ui.Text(c, title).Font("Prompt").FontSize(30).FixedLineHeight(34).FontWeight(600).TextColor(p.textPrimary).Wrap()
}

func guideParagraph(c *ui.Context, p palette, text string) {
	ui.Text(c, text).FontSize(16).FixedLineHeight(24).TextColor(p.textSecondary).Wrap()
}

func guideProgress(c *ui.Context, p palette, value float32) {
	bar := ui.Box(c.Key("guide-progress")).FillWidth().Height(4).Background(p.fillContainerThin)
	progress := bar.Animate("progress", value, 300*time.Millisecond)
	bar.Draw(func(painter *ui.Painter, r ui.Rect) { r.W *= progress; painter.Fill(r, p.textPrimary, 0) })
}

// The split, 30/34 heading and 18/22 lead follow JIU9bOLS onboarding
// setup views. Scroll at the existing hub's smaller supported window sizes.
func guideSplit(c *ui.Context, p palette, left, right func(), background string) {
	width, height := c.Size()
	compact := width < 860
	row := ui.Column(c)
	if !compact {
		row.Row().AlignItems(ui.Stretch)
	}
	row.FillWidth().MinHeight(max(440, height-110)).Children(func() {
		l := ui.Column(c).MinWidth(0).Padding(48, 40).Gap(24)
		if compact {
			l.FillWidth().Shrink(0)
		} else {
			l.Grow(1).Basis(0)
		}
		l.Children(left)
		r := ui.Column(c).MinWidth(0).MinHeight(320).Padding(40).Gap(24).Justify(ui.Center).Background(p.fillContainerThin)
		if compact {
			r.FillWidth().Shrink(0)
		} else {
			r.Grow(1).Basis(0)
		}
		if image := guideImages[background]; image != nil {
			r.Draw(guideBackground(c, p, background))
		}
		r.Children(right)
	})
}

func (a *App) onboardingPage(c *ui.Context, p palette) {
	ui.Column(c).Fill().Background(p.backgroundMain).Children(func() {
		ui.Row(c).Height(64).Padding(0, 40, 0, 80).AlignItems(ui.Center).Gap(24).Children(func() {
			brand.Sidebar(c)
			ui.Box(c).Grow(1)
			ui.Text(c, guideText(c, "Set up", "设置")).FontSize(14).TextColor(p.textSecondary)
			ui.Icon(c, referenceIcons["arrow"]).Size(12, 12).TextColor(p.textTertiary)
			ui.Text(c, guideText(c, "Try it out", "体验一下")).FontSize(14).TextColor(p.textTertiary)
		})
		guideProgress(c, p, float32(a.setup.step+1)/4)
		scroll(c.Key("setup-body")).Grow(1).Children(func() {
			if a.setup.step == 3 {
				a.guideDone(c, p, true)
				return
			}
			guideSplit(c, p, func() {
				if a.setup.step > 0 && guideButton(c, p, "setup-back", guideT(c, "base__button__back"), false).Clicked() {
					a.setSetupStep(a.setup.step - 1)
				}
				switch a.setup.step {
				case 0:
					key := "permissions__title__setup"
					if a.settings.Accessibility && a.settings.MicPermission {
						key = "permissions__title__thanks"
					}
					guideTitle(c, p, guideT(c, key))
					a.permissionRow(c, p, "accessibility", a.settings.Accessibility, "permissions__accessibility__primary", "permissions__accessibility__secondary", func() {
						if a.onGrantAccessibility != nil {
							a.onGrantAccessibility()
						}
					})
					a.permissionRow(c, p, "microphone", a.settings.MicPermission, "permissions__microphone__primary", "permissions__microphone__secondary", func() {
						if a.guideActions.RequestMicrophone != nil {
							a.guideActions.RequestMicrophone()
						}
					})
					if guideButton(c, p, "setup-next", guideT(c, "base__button__continue"), true).Disabled(!a.settings.Accessibility || !a.settings.MicPermission).Clicked() {
						a.setSetupStep(1)
					}
				case 1:
					guideTitle(c, p, guideT(c, "setup__microphone_test__title"))
					guideParagraph(c, p, guideT(c, "setup__microphone_test__description"))
					guideParagraph(c, p, guideT(c, "setup__microphone_test__question"))
					if a.micError != "" {
						ui.Text(c, localized(c, a.micError)).FontSize(14).TextColor(p.errorMain).Wrap()
					}
					ui.Row(c).Gap(8).Wrap().Children(func() {
						if guideButton(c, p, "setup-mic-change", guideT(c, "setup__microphone_test__button_no"), false).Clicked() {
							a.micDialog = true
							if a.onRefreshMicDevices != nil {
								a.onRefreshMicDevices()
							}
						}
						if guideButton(c, p, "setup-next", guideT(c, "setup__microphone_test__button_yes"), true).Disabled(!a.micTesting).Clicked() {
							a.setSetupStep(2)
						}
					})
				case 2:
					guideTitle(c, p, guideT(c, "setup__hotkey_test__title"))
					guideParagraph(c, p, guideT(c, "setup__hotkey_test__description_prefix")+" "+a.guideShortcut()+" "+guideT(c, "setup__hotkey_test__description_suffix"))
					guideParagraph(c, p, guideT(c, "setup__hotkey_test__question"))
					a.guideShortcutActions(c, p, func() { a.setSetupStep(3) })
				}
				if a.setup.err != "" {
					ui.Text(c, a.setup.err).FontSize(14).TextColor(p.errorMain).Wrap()
				}
				ui.Box(c).Grow(1)
				if guideButton(c, p, "setup-later", guideText(c, "Set up later", "稍后设置"), false).Clicked() {
					a.completeSetup()
				}
			}, func() {
				switch a.setup.step {
				case 0:
					ui.Icon(c, referenceIcons["shield"]).Size(48, 48).TextColor(p.textPrimary)
					guideTitle(c, p, guideT(c, "permissions__privacy__everything_local__title"))
					guideParagraph(c, p, guideText(c, "History stays on this device. Audio and permitted context are sent to the model providers you choose.", "历史记录保存在此设备上。录音及允许发送的上下文会交由您选择的模型服务商处理。"))
				case 1:
					ui.Column(c).Padding(24).Gap(24).Radius(16).Background(p.backgroundTopLayer).Children(func() {
						ui.Icon(c, referenceIcons["mic"]).Size(48, 48).TextColor(p.textPrimary)
						ui.Text(c, localized(c, a.selectedMicLabel())).FontSize(18).FixedLineHeight(24).TextColor(p.textPrimary).Wrap()
						a.microphoneBars(c, p)
					})
				case 2:
					a.guideShortcutVisual(c, p)
				}
			}, map[int]string{1: "microphone"}[a.setup.step])
		})
		ui.Box(c).Absolute().Top(0).Left(0).Right(0).Height(44).DragWindow()
	})
}

func (a *App) permissionRow(c *ui.Context, p palette, key string, granted bool, title, description string, request func()) {
	ui.Column(c).Gap(8).Padding(16, 0).BorderWidth(0, 0, 1, 0).BorderColor(p.borderThin).Children(func() {
		ui.Text(c, guideT(c, title)).FontSize(16).FixedLineHeight(24).FontWeight(500).TextColor(p.textPrimary).Wrap()
		ui.Text(c, guideT(c, description)).FontSize(14).FixedLineHeight(22).TextColor(p.textSecondary).Wrap()
		if granted {
			ui.Icon(c, referenceIcons["check-circle"]).Size(24, 24).TextColor(c.Theme().Success)
		} else if guideButton(c, p, "setup-permission-"+key, guideT(c, "permissions__button__allow"), true).Label(guideT(c, "permissions__button__allow") + ": " + guideT(c, title)).Clicked() {
			request()
		}
	})
}

func (a *App) guideShortcutActions(c *ui.Context, p palette, next func()) {
	ui.Row(c).Gap(8).Wrap().Children(func() {
		if guideButton(c, p, "guide-change-shortcut", guideT(c, "setup__hotkey_test__button_no"), false).Clicked() {
			a.guide.shortcutDialog = true
			if a.onCancelShortcutCapture != nil {
				a.onCancelShortcutCapture()
			}
			a.guide.capturing = false
		}
		if guideButton(c, p, "guide-shortcut-next", guideT(c, "setup__hotkey_test__button_yes"), true).Clicked() {
			next()
		}
	})
}

func (a *App) guideShortcutVisual(c *ui.Context, p palette) {
	background := p.backgroundTopLayer
	if a.guide.pressed {
		background = accentLight
		if c.Theme().Dark {
			background = accentDark
		}
	}
	ui.Column(c).MinHeight(180).Padding(32).Radius(16).Gap(24).AlignItems(ui.Center).Justify(ui.Center).Background(background).
		Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Colors: true}).Children(func() {
		ui.Row(c).Gap(8).Children(func() { shortcutKeyCaps(c, p, a.guideShortcut()) })
		label := guideText(c, "Press your shortcut to try", "按下快捷键试一试")
		if a.guide.tested {
			label = guideText(c, "Shortcut tested", "快捷键已测试")
		}
		if a.guide.pressed {
			label = guideText(c, "Listening", "正在聆听")
		}
		textColor := p.textPrimary
		if a.guide.pressed {
			textColor = ui.RGB(255, 255, 255)
		}
		ui.Text(c, label).FontSize(16).FixedLineHeight(24).TextColor(textColor)
	})
}

func (a *App) guideShortcutDialog(c *ui.Context, p palette) {
	wasOpen := a.guide.shortcutDialog
	smallDialog(c, p, &a.guide.shortcutDialog, guideText(c, "Change shortcut", "更改快捷键"), 448, func() {
		a.shortcutSetting(c, p, a.guideShortcutKey(), guideName(c, a.guide.feature), "")
		if a.settingsError != "" {
			ui.Text(c, localized(c, a.settingsError)).FontSize(14).TextColor(p.errorMain).Wrap()
		}
		if guideButton(c, p, "guide-shortcut-done", guideText(c, "Done", "完成"), true).Clicked() {
			a.guide.shortcutDialog = false
		}
	})
	if wasOpen && !a.guide.shortcutDialog {
		a.CancelShortcutCapture()
		a.ResumeGuide()
	}
}

func (a *App) featureTour(c *ui.Context, p palette) {
	if a.guide.feature == "" {
		a.featureTourPicker(c, p)
		return
	}
	if !a.tourOpen {
		return
	}
	// Match the original portal: the flow must share the dialog overlay
	// layer, otherwise the still-open Help dialog paints and handles input
	// above a normal absolute element.
	ui.Overlay(c, func() { a.featureTourFlow(c, p) })
}

func (a *App) featureTourFlow(c *ui.Context, p palette) {
	// Original feature-tour flow fills the hub and has its own Back/Exit;
	// no backdrop dismissal can abandon an active microphone silently.
	ui.Column(c.Key("guide-flow")).Absolute().Top(0).Left(0).Right(0).Bottom(0).Modal().Background(p.backgroundMain).Children(func() {
		ui.Row(c).Height(48).Padding(0, 24).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			if guideButton(c, p, "guide-back", guideT(c, "base__button__back"), false).Disabled(a.guide.index == 0).Clicked() {
				a.setTourStep(a.guide.index - 1)
			}
			ui.Text(c, guideName(c, a.guide.feature)).FontSize(14).TextColor(p.textPrimary)
			if guideButton(c, p, "guide-exit", guideText(c, "Exit", "退出"), false).Clicked() {
				a.exitTour()
			}
		})
		guideProgress(c, p, float32(a.guide.index)/float32(len(guideSteps[a.guide.feature])-1))
		scroll(c.Key("guide-body")).Grow(1).Children(func() {
			switch a.guideStep() {
			case "intro":
				a.guideIntro(c, p)
			case "shortcut":
				guideSplit(c, p, func() {
					key := map[string]string{"dictate": "setup__hotkey_test__title", "translate": "translation__shortcut__title", "ask": "ask_anything__shortcut__title"}[a.guide.feature]
					guideTitle(c, p, guideT(c, key))
					guideParagraph(c, p, guideT(c, "setup__hotkey_test__description_prefix")+" "+a.guideShortcut()+" "+guideT(c, "setup__hotkey_test__description_suffix"))
					guideParagraph(c, p, guideT(c, "setup__hotkey_test__question"))
					a.guideShortcutActions(c, p, func() { a.setTourStep(a.guide.index + 1) })
				}, func() { a.guideShortcutVisual(c, p) }, "")
			case "languages":
				guideSplit(c, p, func() {
					guideTitle(c, p, guideName(c, "translate"))
					guideParagraph(c, p, guideT(c, "translation__settings__description"))
					if guideButton(c, p, "guide-next", guideT(c, "base__button__continue"), true).Clicked() {
						a.setTourStep(a.guide.index + 1)
					}
				}, func() {
					guideTitle(c, p, guideT(c, "translation__settings_card__title"))
					for _, code := range a.settings.TranslationTargets {
						ui.Text(c, languageLabel(c, code)).FontSize(18).TextColor(p.textPrimary)
					}
					if guideButton(c, p, "guide-languages", guideText(c, "Choose languages", "选择语言"), false).Clicked() {
						a.languageDialog = "translation"
					}
				}, "")
			case "example":
				a.practiceView(c, p)
			case "done":
				a.guideDone(c, p, false)
			}
			if a.guide.err != "" && a.guideStep() != "example" {
				ui.Text(c, localized(c, a.guide.err)).Padding(24).FontSize(14).TextColor(p.errorMain).Wrap()
			}
		})
	})
}

func (a *App) guideIntro(c *ui.Context, p palette) {
	_, height := c.Size()
	ui.Column(c).FillWidth().MinHeight(max(440, height-80)).Padding(64, 32).Gap(24).AlignItems(ui.Center).Justify(ui.Center).Draw(guideBackground(c, p, "intro")).Children(func() {
		key := map[string]string{"dictate": "dictation__start_page__title", "translate": "translation__start_page__title", "ask": "ask_anything__start_page__title"}[a.guide.feature]
		ui.Text(c, guideT(c, key)).Font("Prompt").FontSize(48).FixedLineHeight(58).FontWeight(600).TextColor(p.textPrimary).TextAlign(ui.Center).Wrap()
		guideParagraph(c, p, guideT(c, "dictation__start_page__description"))
		if guideButton(c, p, "guide-next", guideT(c, "base__button__continue"), true).Clicked() {
			a.setTourStep(a.guide.index + 1)
		}
	})
}

func (a *App) guideDone(c *ui.Context, p palette, setup bool) {
	_, height := c.Size()
	ui.Column(c).FillWidth().MinHeight(max(440, height-80)).Padding(64, 32).Gap(24).AlignItems(ui.Center).Justify(ui.Center).Draw(guideBackground(c, p, "done")).Children(func() {
		ui.Text(c, guideT(c, "good_to_go__title")).Font("Prompt").FontSize(36).FixedLineHeight(40).FontWeight(600).TextColor(p.textPrimary).Wrap()
		ui.Row(c).Gap(24).Wrap().Justify(ui.Center).Children(func() {
			for _, feature := range []string{"dictate", "translate", "ask"} {
				ui.Column(c).Gap(12).AlignItems(ui.Center).Children(func() {
					ui.Text(c, guideName(c, feature)).FontSize(16).TextColor(p.textPrimary)
					ui.Row(c).Gap(4).Children(func() {
						values := a.savedShortcutSlots(feature)
						if len(values) > 0 {
							shortcutKeyCaps(c, p, values[0])
						}
					})
				})
			}
		})
		if setup && a.setup.err != "" {
			ui.Text(c, a.setup.err).FontSize(14).TextColor(p.errorMain).Wrap()
		}
		label := guideT(c, "good_to_go__button__finish")
		if !setup {
			label = guideT(c, "explore_key_features__button__finish")
		}
		if guideButton(c, p, "guide-done", label, true).Clicked() {
			if setup {
				a.completeSetup()
			} else {
				a.exitTour()
			}
		}
	})
}

func (a *App) practiceView(c *ui.Context, p palette) {
	g := &a.guide
	example := practiceExample(g.feature, a.guideExampleIndex(), c.Locale())
	busy := g.phase == recording.PhaseStarting || g.phase == recording.PhaseRecording || g.phase == recording.PhaseFinishing
	guideSplit(c, p, func() {
		guideTitle(c, p, guideName(c, g.feature))
		ui.Row(c).Gap(4).Children(func() { shortcutKeyCaps(c, p, a.guideShortcut()) })
		instruction := guideT(c, "try_it__dictate_message_title")
		if g.feature == "ask" {
			instruction = guideT(c, "try_it__speak_to_rewrite_selected_text")
			if a.guideExampleIndex() == 0 {
				instruction = guideT(c, "ask_anything__help_me_write__desc")
			}
			if a.guideExampleIndex() == 2 {
				instruction = guideT(c, "try_it__ask_about_text_title")
			}
			if a.guideExampleIndex() == 3 {
				instruction = guideT(c, "ask_anything__example_3__desc")
			}
		}
		guideParagraph(c, p, instruction)
		ui.Column(c).Gap(16).Padding(20).Radius(12).Background(p.fillContainerThin).Children(func() {
			guideParagraph(c, p, guideText(c, "Press your shortcut once, read the message below, then press it again to finish.", "按一次快捷键，朗读下面的内容，再按一次结束。"))
			ui.Text(c, example.prompt).FontSize(18).FixedLineHeight(28).TextColor(p.textPrimary).Wrap()
		})
		if g.feature == "ask" && (a.guideExampleIndex() == 1 || a.guideExampleIndex() == 2) {
			guideParagraph(c, p, guideT(c, "try_it__select_all_text_instruction"))
		}
		if g.err != "" {
			ui.Text(c, localized(c, g.err)).FontSize(14).TextColor(p.errorMain).Wrap()
		}
		if g.issueService != "" {
			a.guideProviderButton(c, p)
		}
		ui.Row(c).Gap(8).Wrap().Children(func() {
			label := guideT(c, "try_it__button__start_speaking")
			if g.phase == recording.PhaseFinishing {
				label = guideText(c, "Thinking", "思考中")
			} else if busy {
				label = guideText(c, "Finish", "完成")
			}
			if guideButton(c, p, "practice-record", label, false).Disabled(!g.ready || a.guideActions.Start == nil || a.guideShortcut() == "" || g.phase == recording.PhaseFinishing).Clicked() {
				if busy {
					if a.guideActions.Finish != nil {
						a.guideActions.Finish()
					}
				} else if a.guideActions.Start != nil {
					a.guideActions.Start(g.target.Mode)
				}
			}
			if guideButton(c, p, "guide-next", guideT(c, "base__button__continue"), true).Disabled(busy).Clicked() {
				a.setTourStep(g.index + 1)
			}
		})
	}, func() {
		ui.Column(c).FillWidth().MinHeight(350).Padding(24).Gap(16).Radius(16).Background(p.backgroundTopLayer).Border(1, p.borderThin).Children(func() {
			title := guideText(c, "Selected text", "选中的文本")
			if g.feature == "ask" && a.guideExampleIndex() == 0 {
				title = guideText(c, "Email", "邮件")
			}
			if g.feature == "dictate" {
				title = guideText(c, "Message", "消息")
				if a.guideExampleIndex() == 1 {
					title = guideText(c, "Email", "邮件")
				} else if a.guideExampleIndex() >= 2 {
					title = guideText(c, "Notes", "笔记")
				}
			} else if g.feature == "translate" {
				title = guideText(c, "Translation", "翻译")
			}
			ui.Text(c, title).FontSize(18).FixedLineHeight(24).FontWeight(500).TextColor(p.textPrimary)
			if g.refinement == "fallback" || g.refinement == "skipped" {
				ui.Text(c, guideText(c, "Text refinement did not complete. Your original transcript is shown below.", "润写未完成，下面显示原始转写。请检查润写模型或重新录音。 ")).FontSize(14).FixedLineHeight(22).TextColor(c.Theme().Warning).Wrap()
				a.guideProviderButton(c, p)
			}
			if g.feature == "ask" && a.guideExampleIndex() == 2 {
				guideParagraph(c, p, example.selected)
			} else if g.feature == "ask" && a.guideExampleIndex() == 3 {
				ui.Icon(c, referenceIcons["sparkle"]).Size(48, 48).TextColor(p.textTertiary)
			} else {
				input := ui.TextArea(c.Key("practice-text"), &g.text).FillWidth().MinHeight(180).FontSize(16).TextColor(p.textPrimary).Label(guideText(c, "Practice text", "练习文本")).Placeholder(guideText(c, "Press your shortcut and start speaking", "按下快捷键并开始说话"))
				if g.focusInput {
					input.Focus()
					if g.target != nil && g.target.Kind == "rewrite" {
						input.SetTextSelection(0, len([]rune(g.text)))
					}
					g.focusInput = false
				}
				start, end := input.TextSelection()
				if g.target != nil && g.target.Kind == "rewrite" && end > start && (start != g.selectionStart || end != g.selectionEnd || g.target.SelectedText != string([]rune(g.text)[start:end])) {
					g.selectionStart, g.selectionEnd = start, end
					g.target.SelectedText = string([]rune(g.text)[start:end])
					if a.guideActions.Scope != nil {
						if err := a.guideActions.Scope(g.target, false); err != nil {
							g.err = err.Error()
						}
					}
				}
			}
			if g.transcript != "" {
				ui.Text(c, guideText(c, "Original transcript", "原始转写")).FontSize(12).TextColor(p.textTertiary)
				guideParagraph(c, p, g.transcript)
			}
			if g.answer != "" {
				ui.Text(c, guideText(c, "Answer", "回答")).FontSize(14).FontWeight(600).TextColor(p.textPrimary)
				guideParagraph(c, p, g.answer)
			}
			if g.completed && !busy {
				ui.Row(c).Gap(8).Children(func() {
					ui.Icon(c, referenceIcons["check"]).Size(16, 16).TextColor(c.Theme().Success)
					ui.Text(c, guideText(c, "Practice complete", "练习完成")).FontSize(14).TextColor(c.Theme().Success)
				})
			}
		})
	}, "")
}

func (a *App) guideProviderButton(c *ui.Context, p palette) {
	if guideButton(c, p, "guide-open-providers", guideText(c, "Open Providers", "打开服务商"), false).Clicked() {
		service := a.guide.issueService
		a.exitTour()
		a.tourOpen = false
		a.modalOpen = false
		a.OpenProviders(service)
	}
}

func guideBackground(c *ui.Context, p palette, name string) func(*ui.Painter, ui.Rect) {
	return func(painter *ui.Painter, r ui.Rect) {
		painter.Image(guideImages[name], r, ui.FillBox)
		if c.Theme().Dark {
			painter.Fill(r, ui.RGBA(36, 33, 33, .7), 0)
		}
	}
}
