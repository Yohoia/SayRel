package hub

import (
	"context"
	"github.com/yohoia/mygo-sayrel/internal/textutil"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// MM1/WM1/ZM1/CM1/PM1/RM1, Typeless 2.10.0: filters and search above
// a three-column word grid; editing and deletion use separate dialogs.
func (a *App) dictionaryPage(c *ui.Context, p palette) {
	ui.Column(c).Grow(1).Gap(16).Children(func() {
		pageHeading(c, p, "词典", func() {
			if pillButton(c, p, "dictionary-add", "新词汇", true).Clicked() {
				a.wordEditingID = ""
				a.wordDraft = ""
				a.wordError = ""
				a.wordDialog = true
			}
		})
		ui.Row(c).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			if len(a.selectedWords) > 0 {
				ui.Row(c).Gap(8).Children(func() {
					if compactIcon(c, p, "clear-selected", "清除选择", "close").Clicked() {
						a.selectedWords = nil
					}
					key := "hub__dictionary__selection__count_other"
					if len(a.selectedWords) == 1 {
						key = "hub__dictionary__selection__count_one"
					}
					ui.Text(c, sourceText(c, key, map[string]string{"COUNT": strconv.Itoa(len(a.selectedWords))})).FontSize(14).TextColor(p.textPrimary)
					if pillButton(c, p, "delete-selected", "删除", false).Clicked() {
						ids := make([]string, 0, len(a.selectedWords))
						for id := range a.selectedWords {
							ids = append(ids, id)
						}
						a.confirm("删除所选词汇？", "所选词汇将被永久删除，无法恢复。", "删除", func() error {
							if a.library != nil {
								for _, id := range ids {
									if err := a.library.RemoveDictionary(context.Background(), id); err != nil {
										return err
									}
									delete(a.selectedWords, id)
								}
							}
							a.selectedWords = nil
							return nil
						})
					}
				})
			} else {
				sourceTabs(c, p, "dictionary-tab-", &a.dictionaryTab, []string{"所有", "自动添加", "手动添加"}, []string{"", "sparkle", "manual-word"})
			}
			ui.Row(c).Radius(999).Background(p.fillContainerThin).Children(func() {
				if a.dictionarySearch {
					ui.TextInputBase(c.Key("dictionary-search-input"), &a.dictionaryQuery).Width(180).Height(32).Padding(6, 10).FontSize(14).Placeholder(localized(c, "搜索")).Label(localized(c, "搜索词典")).TextColor(p.textPrimary)
					if compactIcon(c, p, "dictionary-search-close", "关闭搜索", "close").Clicked() {
						a.dictionaryQuery = ""
						a.dictionarySearch = false
					}
				} else if compactIcon(c, p, "dictionary-search", "搜索词典", "search").Clicked() {
					a.dictionarySearch = true
				}
			})
		})
		if a.libraryError != "" {
			a.libraryErrorRow(c, p)
			return
		}
		visible := make([]history.DictionaryEntry, 0, len(a.words))
		for _, word := range a.words {
			if a.dictionaryTab == 1 && word.Source != "auto" || a.dictionaryTab == 2 && word.Source == "auto" {
				continue
			}
			if !strings.Contains(strings.ToLower(word.Word), strings.ToLower(a.dictionaryQuery)) {
				continue
			}
			visible = append(visible, word)
		}
		scroll(c.Key("dictionary-list")).Grow(1).Children(func() {
			ui.Column(c).Gap(16).Children(func() {
				a.dictionaryLearningPanel(c, p)
				if len(visible) == 0 {
					ui.Column(c).Grow(1).Padding(96, 0, 0, 0).Gap(8).AlignItems(ui.Center).Children(func() {
						if a.dictionaryQuery == "" {
							hubText(c, "还没有词汇").FontSize(20).FixedLineHeight(24).FontWeight(700).TextColor(p.textPrimary)
						}
						text := "SayRel会记住您从编辑建议中确认或手动添加的名称和术语。"
						if a.dictionaryTab == 1 {
							text = "SayRel会从您的编辑中建议名称和术语。确认建议后即可添加到个人词典。"
						}
						if a.dictionaryTab == 2 {
							text = "您可以手动将独特的名称和词汇添加到您的个人词典中。"
						}
						if a.dictionaryQuery != "" {
							text = "未找到与搜索匹配的词汇。"
						}
						hubText(c, text).MaxWidth(470).FontSize(14).FixedLineHeight(16).TextColor(p.textTertiary).TextAlign(ui.Center).Wrap()
					})
					return
				}
				ui.Grid(c).Columns(3).GapX(6).GapY(12).Children(func() {
					for _, word := range visible {
						a.dictionaryWord(c, p, word)
					}
				})
			})
		})
	})
}

func (a *App) dictionaryWord(c *ui.Context, p palette, word history.DictionaryEntry) {
	selected := a.selectedWords[word.ID]
	cell := ui.Row(c.Key("word-" + word.ID)).Padding(8).Gap(4).MinHeight(36).Radius(10).AlignItems(ui.Center)
	hover := cell.Hovered()
	showActions := hover || len(a.selectedWords) > 0
	if selected {
		cell.Background(p.fillSelected)
	} else if hover {
		cell.Background(p.fillHover)
	}
	cell.Children(func() {
		icon, color, tip := "manual-word", p.textTertiary, "手动添加"
		if word.Source == "auto" {
			icon, color, tip = "sparkle", ui.Hex("#00A37C"), "自动添加"
		}
		ui.Icon(c, referenceIcons[icon]).Size(12, 12).TextColor(color).Tooltip(localized(c, tip))
		var actionSpace float32
		if showActions {
			actionSpace = 68
			if len(a.selectedWords) > 0 {
				actionSpace = 36
			}
		}
		hubText(c, word.Word).Grow(1).Basis(0).Padding(0, actionSpace, 0, 0).FontSize(14).FixedLineHeight(16).TextColor(p.textPrimary).MaxLines(1).Tooltip(localized(c, word.Word))
		// Typeless RM1 positions the 32px actions outside the flex flow.
		// In-flow controls grow this 36px row on hover and shift the grid.
		actions := ui.Row(c.Key("word-actions-"+word.ID)).Absolute().Right(1).TopPercent(50).Translate(0, -16).Height(32).Padding(0, 0, 0, 4).AlignItems(ui.Center)
		if !showActions {
			actions.Invisible()
		}
		actions.Children(func() {
			if len(a.selectedWords) == 0 {
				compactIcon(c, p, "word-more-"+word.ID, "编辑和删除 "+word.Word, "more").Menu(func(m *ui.Menu) {
					if m.Item(localized(c, "编辑")).Chosen() {
						a.wordEditingID = word.ID
						a.wordDraft = word.Word
						a.wordError = ""
						a.wordDialog = true
					}
					m.Separator()
					if m.Item(localized(c, "删除")).Chosen() {
						a.confirm("删除词汇？", "“"+word.Word+"”将被永久删除，无法恢复。", "删除", func() error {
							if a.library == nil {
								return nil
							}
							return a.library.RemoveDictionary(context.Background(), word.ID)
						})
					}
				})
			}
			if ui.CheckboxBase(c.Key("select-word-"+word.ID), &selected).Size(32, 32).Center().Label("选择 " + word.Word).Children(func() {
				box := ui.Box(c).Size(14, 14).Radius(3).Border(1, p.textTertiary).Center()
				if selected {
					box.Background(p.textPrimary)
					box.Children(func() { ui.Icon(c, referenceIcons["check"]).Size(12, 12).TextColor(p.backgroundMain) })
				}
			}).Changed() {
				if a.selectedWords == nil {
					a.selectedWords = map[string]bool{}
				}
				if selected {
					a.selectedWords[word.ID] = true
				} else {
					delete(a.selectedWords, word.ID)
				}
			}
		})
	})
}

func (a *App) wordEditor(c *ui.Context, p palette) {
	title, action := "添加到词典", "添加词汇"
	if a.wordEditingID != "" {
		title, action = "编辑词汇", "保存"
	}
	smallDialog(c, p, &a.wordDialog, title, 448, func() {
		input := ui.TextInputBase(c.Key("word-draft"), &a.wordDraft).AutoFocus().Height(48).Padding(12, 16).Radius(8).Border(1, ui.RGBA(119, 119, 119, 0.3)).Background(p.backgroundMain).FontSize(16).TextColor(p.textPrimary).Placeholder(localized(c, "添加新词")).Label(localized(c, "词汇"))
		if a.wordError != "" {
			hubText(c, a.wordError).FontSize(14).TextColor(c.Theme().Danger).Wrap()
		}
		ui.Row(c).Gap(8).Children(func() {
			if a.wordEditingID == "" {
				if pillButton(c, p, "word-import", "导入 CSV", false).Disabled(a.importPicking || a.onPickDictionaryCSV == nil).Tooltip(localized(c, "使用一列的 CSV 文件，每行一个单词。")).Clicked() {
					a.pickDictionaryCSV()
				}
			}
			ui.Box(c).Grow(1)
			if pillButton(c, p, "word-cancel", "取消", false).Clicked() {
				a.wordDialog = false
			}
			if pillButton(c, p, "word-save", action, true).Disabled(strings.TrimSpace(a.wordDraft) == "").Clicked() || input.Submitted() {
				if textutil.UTF16Len(strings.TrimSpace(a.wordDraft)) > 100 {
					a.wordError = "名称超过了长度限制。"
					a.ShowToast(a.wordError, ToastError)
					return
				}
				if strings.TrimSpace(a.wordDraft) == "" {
					a.wordError = "请输入词汇。"
					a.ShowToast(a.wordError, ToastError)
					return
				}
				if a.library == nil {
					a.wordError = "词典不可用，请重试。"
					a.ShowToast(a.wordError, ToastError)
					return
				}
				var err error
				if a.wordEditingID == "" {
					_, err = a.library.AddDictionary(context.Background(), a.wordDraft, "manual", nil)
				} else {
					_, err = a.library.UpdateDictionary(context.Background(), a.wordEditingID, a.wordDraft)
				}
				if err != nil {
					a.wordError = err.Error()
					a.ShowToast(a.wordError, ToastError)
					return
				}
				a.wordDialog = false
				a.refreshLibrary()
				a.ShowToast("保存成功", ToastSuccess)
			}
		})
	})
}
