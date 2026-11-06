package hub

import (
	"context"
	"encoding/json"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

// SH1/fH1/_H1/HH1/kf1: Typeless's local-history view. Cloud controls are
// intentionally absent, as requested for SayRel's local-only edition.
func (a *App) historyPage(c *ui.Context, p palette) {
	if a.historyScroll.MaxY > 0 && a.historyScroll.Y >= a.historyScroll.MaxY-80 {
		a.loadMoreHistory()
	}
	ui.Column(c).Grow(1).Gap(12).Children(func() {
		pageHeading(c, p, "历史记录", func() {
			compactIcon(c, p, "history-actions", "更多", "more").Menu(func(m *ui.Menu) {
				if m.Item(localized(c, "删除所有")).Disabled(len(a.records) == 0 || a.historyWork.id != "").Chosen() {
					a.confirm("删除所有历史记录？", "您所有的本地历史记录将被永久删除，无法恢复。", "删除所有", func() error {
						if a.library == nil {
							return nil
						}
						a.StopHistoryPlayback()
						_, err := a.library.Clear(context.Background())
						return err
					})
				}
			})
		})
		ui.Column(c).Grow(1).Gap(16).Children(func() {
			a.historyPrivacyPanel(c, p)
			if a.historyWork.message != "" {
				color := p.textSecondary
				if a.historyWork.err {
					color = c.Theme().Danger
				}
				hubText(c, a.historyWork.message).FontSize(14).TextColor(color).Wrap()
			}
			previousTab := a.historyTab
			sourceTabs(c, p, "history-tab-", &a.historyTab, []string{"全部", "听写", "问任何问题"}, nil)
			if a.historyTab != previousTab {
				a.historyScroll.Y = 0
			}
			if a.libraryError != "" {
				a.libraryErrorRow(c, p)
				return
			}
			var visible []history.Record
			for {
				visible = make([]history.Record, 0, len(a.records))
				for _, r := range a.records {
					ask := r.Mode == "voice_command" || r.Mode == "ask_anything"
					if a.historyTab == 1 && ask || a.historyTab == 2 && !ask {
						continue
					}
					visible = append(visible, r)
				}
				if !a.historyHasMore || len(visible) >= 20 {
					break
				}
				a.loadMoreHistory()
			}
			if len(visible) == 0 {
				ui.Column(c).Grow(1).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Width(320).Gap(8).AlignItems(ui.Center).Children(func() {
						hubText(c, "尚无口述").FontSize(20).FixedLineHeight(28).FontWeight(500).TextColor(p.textPrimary)
						hubText(c, "一旦您在不同应用中进行口述，您的所有口述历史将出现在这里。").Width(320).FontSize(14).FixedLineHeight(19.6).TextColor(p.textSecondary).TextAlign(ui.Center).Wrap()
					})
				})
				return
			}
			scroll(c.Key("history-list")).TrackScroll(&a.historyScroll).Grow(1).Children(func() {
				ui.Column(c).Children(func() {
					for start := 0; start < len(visible); {
						date := historyDate(visible[start].CreatedAt)
						end := start + 1
						for end < len(visible) && historyDate(visible[end].CreatedAt) == date {
							end++
						}
						hubText(c, date).Padding(12, 0).FontSize(12).FixedLineHeight(18).TextColor(p.textSecondary)
						ui.Column(c).Radius(10).Border(1, p.borderThin).Clip().Children(func() {
							for _, record := range visible[start:end] {
								a.historyRecord(c, p, record)
							}
						})
						start = end
					}
				})
			})
		})
	})
}

var retentionDays = []int{0, 1, 7, 30, 365, -1}
var retentionLabels = []string{"从不", "24 小时", "1 周", "1 个月", "1 年", "永远"}

func (a *App) historyPrivacyPanel(c *ui.Context, p palette) {
	ui.Column(c).Padding(12).Gap(12).Radius(8).Background(p.fillContainerThin).Children(func() {
		ui.Row(c).Padding(0, 0, 12, 0).BorderWidth(0, 0, 0.5, 0).BorderColor(p.borderThin).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).Gap(6).Children(func() {
				historyLabel(c, p, "history", "保存历史")
				hubText(c, "选择在此设备上保留历史记录的时间。").FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary)
			})
			index := 5
			if !a.settings.HistoryEnabled {
				index = 0
			} else {
				for i, d := range retentionDays[1:] {
					if d == a.settings.HistoryRetentionDays {
						index = i + 1
					}
				}
			}
			pillButton(c, p, "history-retention", retentionLabels[index], false).Menu(func(m *ui.Menu) {
				for i, label := range retentionLabels {
					if m.Item(localized(c, label)).Checked(i == index).Chosen() {
						days := retentionDays[i]
						apply := func() error {
							a.settings.HistoryEnabled = days != 0
							a.settings.HistoryRetentionDays = max(0, days)
							if err := a.commitSettings(); err != nil {
								return err
							}
							return nil
						}
						if days == 0 {
							a.confirm("从不保存历史？", "您所有的本地历史记录将被永久删除，无法恢复。", "确认", apply)
						} else if days > 0 && (a.settings.HistoryRetentionDays == 0 || days < a.settings.HistoryRetentionDays) && len(a.records) > 0 {
							a.confirm("删除旧历史记录？", "早于所选保留期限的本地历史记录将被永久删除，无法恢复。", "确认", apply)
						} else {
							_ = apply()
						}
					}
				}
			})
		})
		ui.Column(c).Gap(6).Children(func() {
			historyLabel(c, p, "shield", "您的数据保持私密")
			hubText(c, "历史记录仅保存在此设备上。录音会发送至您选择的转写服务商进行处理。").FontSize(14).FixedLineHeight(20).TextColor(p.textSecondary).Wrap()
		})
	})
}

func historyLabel(c *ui.Context, p palette, icon, label string) {
	ui.Row(c).Gap(4).Children(func() {
		ui.Icon(c, referenceIcons[icon]).Size(14, 14).TextColor(p.textPrimary)
		hubText(c, label).FontSize(14).FixedLineHeight(20).FontWeight(500).TextColor(p.textPrimary)
	})
}

func (a *App) historyRecord(c *ui.Context, p palette, r history.Record) {
	ui.Column(c.Key("history-" + r.ID)).Children(func() {
		row := ui.Row(c).Padding(8, 12).Gap(12).AlignItems(ui.Start)
		if row.Hovered() {
			row.Background(p.fillHover)
		}
		row.Children(func() {
			at, _ := time.Parse(time.RFC3339Nano, r.CreatedAt)
			hubText(c, at.Local().Format("03:04 PM")).Width(60).Shrink(0).MaxLines(1).Padding(4, 0, 0, 0).FontSize(12).FixedLineHeight(20).TextColor(p.textTertiary)
			var meta history.Meta
			_ = json.Unmarshal(r.ModeMeta, &meta)
			busy := a.historyWork.id != ""
			hasAudio := historyAudioExists(r)
			text, color := r.RefinedText, p.textPrimary
			if r.Status == history.StatusFailed {
				text = "转录失败"
				color = c.Theme().Danger
			} else if r.Status == history.StatusCancelled {
				text = "已取消"
				color = p.textTertiary
			} else if text == "" {
				text = "未检测到语音"
				color = p.textTertiary
			}
			if a.historyWork.id == r.ID {
				if a.historyWork.kind == "refine" || a.historyWork.kind == "retry" && meta.Refinement != nil && meta.Refinement.Kind == "fallback" {
					text = "正在重新润写…"
				} else if a.historyWork.kind == "retry" {
					text = "正在重新处理音频…"
				}
			}
			ui.Column(c).Grow(1).Basis(0).Gap(6).Children(func() {
				hubText(c, text).Padding(4, 0).FontSize(14).FixedLineHeight(22).TextColor(color).Wrap().Selectable()
				if meta.Refinement != nil && meta.Refinement.Kind == "fallback" {
					hubText(c, "润写失败，已使用原始转写。").FontSize(12).TextColor(p.textSecondary).Wrap()
				}
			})
			ui.Row(c).Shrink(0).Children(func() {
				playing := a.playback.id == r.ID && a.playback.player != nil && a.playback.player.Playing()
				playLabel := "播放录音"
				if playing {
					playLabel = "暂停播放"
				}
				if pillButton(c, p, "play-"+r.ID, playLabel, false).BorderWidth(0).Disabled(!hasAudio || busy || a.historyActions.OpenAudio == nil).Clicked() {
					if a.playback.id == r.ID && a.playback.player != nil {
						if playing {
							a.playback.player.Pause()
						} else {
							a.playback.player.Play()
							a.playback.startedAt = time.Now()
							a.startPlaybackTicks()
						}
					} else {
						a.runHistoryAction(r, "play", "")
					}
				}
				if r.Mode == "voice_transcript" && meta.Transcript != "" {
					if pillButton(c, p, "details-"+r.ID, "查看详情", false).BorderWidth(0).Clicked() {
						copy := r
						a.historyDetail = &copy
					}
				}
				if (r.Mode == "ask_anything" || r.Mode == "voice_command") && r.RefinedText != "" {
					if pillButton(c, p, "view-answer-"+r.ID, "查看答案", false).BorderWidth(0).Clicked() {
						var meta history.Meta
						_ = json.Unmarshal(r.ModeMeta, &meta)
						payload := AnswerPayload{UserPrompt: meta.Transcript, SelectedText: meta.SelectedText, Answer: r.RefinedText, Insertion: historyInsertion(meta.Insertion)}
						if meta.AIResult != nil {
							payload.WebMetadata = meta.AIResult.WebMetadata
						}
						a.answer = NewAnswerView(payload, func() { a.answerDialog = false })
						a.answerDialog = true
					}
				}
				if compactIcon(c, p, "copy-"+r.ID, "复制转录", "copy").Disabled(r.RefinedText == "").Clicked() {
					c.WriteClipboard(r.RefinedText)
				}
				compactIcon(c, p, "more-"+r.ID, "更多操作", "more").Menu(func(m *ui.Menu) {
					retryLabel := "重试转录"
					savedFallback := meta.Refinement != nil && meta.Refinement.Kind == "fallback" && meta.Transcript != ""
					if savedFallback {
						retryLabel = "重试润写"
					}
					if m.Item(localized(c, retryLabel)).Disabled(busy || a.historyActions.Retry == nil || !hasAudio && !savedFallback).Chosen() {
						a.runHistoryAction(r, "retry", "")
					}
					if r.Mode == "voice_transcript" && meta.Transcript != "" {
						if m.Item(localized(c, "使用当前设置重新润写")).Disabled(busy || a.historyActions.Retry == nil).Chosen() {
							a.runHistoryAction(r, "refine", "")
						}
					}
					if m.Item(localized(c, "下载音频")).Disabled(busy || !hasAudio || a.historyActions.ExportAudio == nil).Chosen() {
						a.runHistoryAction(r, "export", localized(c, "下载音频"))
					}
					m.Separator()
					if m.Item(localized(c, "删除转录")).Disabled(busy).Chosen() {
						a.confirm("删除转录？", "此转录将被永久删除，无法恢复。", "删除", func() error {
							if a.library == nil {
								return nil
							}
							if a.playback.id == r.ID {
								a.StopHistoryPlayback()
							}
							return a.library.Delete(context.Background(), r.ID)
						})
					}
				})
			})
		})
		if a.playback.id == r.ID && a.playback.player != nil {
			ui.Column(c).Padding(0, 12, 8, 96).Children(func() { a.historyPlayer(c, p, r) })
		}
	})
}

func historyDate(value string) string {
	at, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return value
	}
	at = at.Local()
	now := time.Now()
	if at.Format("2006-01-02") == now.Format("2006-01-02") {
		return "今天"
	}
	if at.Format("2006-01-02") == now.AddDate(0, 0, -1).Format("2006-01-02") {
		return "昨天"
	}
	return at.Format("2006年1月2日")
}

func (a *App) libraryErrorRow(c *ui.Context, p palette) {
	hubText(c, a.libraryError).FontSize(14).TextColor(c.Theme().Danger).Wrap()
	if pillButton(c, p, "library-retry", "重试", false).Clicked() {
		a.refreshLibrary()
	}
}
