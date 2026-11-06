package hub

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	mygoaudio "github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/audio"
	"github.com/yohoia/mygo-sayrel/internal/history"
	"github.com/yohoia/mygo-sayrel/internal/insertion"
)

type HistoryActions struct {
	Retry       func(id string, refine bool) error
	ExportAudio func(id, title string) (canceled bool, err error)
	OpenAudio   func(id string) (io.ReadSeekCloser, error)
}

type historyActionResult struct {
	id, kind   string
	generation int
	canceled   bool
	err        error
	player     *mygoaudio.Player
}
type historyWorkState struct {
	id, kind, message string
	err               bool
	results           chan historyActionResult
}
type historyPlayback struct {
	id         string
	player     *mygoaudio.Player
	generation int
	done       chan struct{}
	startedAt  time.Time
}
type closingOpusDecoder struct {
	*audio.OpusDecoder
	io.Closer
}

func (a *App) SetHistoryActions(actions HistoryActions) { a.historyActions = actions }

func historyAudioExists(r history.Record) bool {
	if r.AudioLocalPath == "" {
		return false
	}
	info, err := os.Stat(r.AudioLocalPath)
	return err == nil && info.Mode().IsRegular()
}

func (a *App) runHistoryAction(r history.Record, kind, title string) {
	if a.historyWork.id != "" {
		return
	}
	if (kind == "retry" || kind == "refine") && a.historyActions.Retry == nil || kind == "play" && a.historyActions.OpenAudio == nil || kind == "export" && a.historyActions.ExportAudio == nil {
		return
	}
	a.historyWork.id, a.historyWork.kind, a.historyWork.message = r.ID, kind, ""
	a.historyWork.err = false
	if a.historyWork.results == nil {
		a.historyWork.results = make(chan historyActionResult, 1)
	}
	if kind == "play" || kind == "retry" || kind == "refine" {
		a.StopHistoryPlayback()
	}
	results, actions, generation, win := a.historyWork.results, a.historyActions, a.playback.generation, a.win
	go func() {
		result := historyActionResult{id: r.ID, kind: kind, generation: generation}
		switch kind {
		case "retry", "refine":
			result.err = actions.Retry(r.ID, kind == "refine")
		case "export":
			result.canceled, result.err = actions.ExportAudio(r.ID, title)
		case "play":
			var stream io.ReadSeekCloser
			stream, result.err = actions.OpenAudio(r.ID)
			if result.err == nil {
				var decoder *audio.OpusDecoder
				decoder, result.err = audio.NewOpusDecoder(stream)
				if result.err != nil {
					stream.Close()
					result.err = errors.New("无法播放录音。音频文件可能已损坏。")
				} else {
					result.player = mygoaudio.NewPlayer(closingOpusDecoder{decoder, stream})
				}
			}
		}
		results <- result
		if win != nil {
			win.Invalidate()
		}
	}()
}

func (a *App) collectHistoryActions() {
	if player := a.playback.player; player != nil {
		if player.Playing() && time.Since(a.playback.startedAt) > 300*time.Millisecond && mygoaudio.Err() != nil {
			a.historyWork.message, a.historyWork.err = "无法播放录音，请检查音频输出设备。", true
			a.StopHistoryPlayback()
		} else if !player.Playing() && a.playback.done != nil {
			close(a.playback.done)
			a.playback.done = nil
		}
	}
	if a.historyWork.results == nil {
		return
	}
	select {
	case result := <-a.historyWork.results:
		a.historyWork.id, a.historyWork.kind = "", ""
		if result.kind == "play" && result.generation != a.playback.generation {
			if result.player != nil {
				result.player.Close()
			}
			return
		}
		if result.err != nil {
			a.historyWork.message = result.err.Error()
			a.historyWork.err = true
		} else if !result.canceled {
			switch result.kind {
			case "retry", "refine":
				a.historyWork.message = "重试完成"
			case "export":
				a.historyWork.message = "音频已保存"
			case "play":
				a.playback.id, a.playback.player = result.id, result.player
				result.player.Play()
				a.playback.startedAt = time.Now()
				a.startPlaybackTicks()
			}
		}
		if result.kind == "retry" || result.kind == "refine" {
			a.refreshLibrary()
			if a.historyDetail != nil {
				for _, r := range a.records {
					if r.ID == a.historyDetail.ID {
						copy := r
						a.historyDetail = &copy
						break
					}
				}
			}
		}
		if !result.canceled && a.historyWork.message != "" {
			kind := ToastSuccess
			if a.historyWork.err {
				kind = ToastError
			}
			a.ShowToast(a.historyWork.message, kind)
		}
	default:
	}
}

func (a *App) startPlaybackTicks() {
	if a.playback.done != nil || a.win == nil {
		return
	}
	done, win := make(chan struct{}), a.win
	a.playback.done = done
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				win.Invalidate()
			}
		}
	}()
}

// StopHistoryPlayback is also called when live capture starts or the app quits.
func (a *App) StopHistoryPlayback() {
	a.playback.generation++
	if a.playback.done != nil {
		close(a.playback.done)
		a.playback.done = nil
	}
	if a.playback.player != nil {
		a.playback.player.Close()
		a.playback.player = nil
	}
	a.playback.id = ""
}

func (a *App) historyPlayer(c *ui.Context, p palette, r history.Record) {
	player := a.playback.player
	if player == nil || a.playback.id != r.ID {
		return
	}
	ui.Row(c.Key("audio-player-" + r.ID)).AlignItems(ui.Center).Gap(8).Children(func() {
		position, duration := player.Position().Seconds(), player.Duration().Seconds()
		ui.Text(c, fmt.Sprintf("%s / %s", audioTime(position), audioTime(duration))).Shrink(0).MaxLines(1).FontSize(12).TextColor(p.textSecondary)
		if ui.Slider(c.Key("audio-position-"+r.ID), &position, 0, max(duration, .01)).Grow(1).Label(localized(c, "播放进度")).Changed() {
			player.Seek(time.Duration(position * float64(time.Second)))
		}
		if compactIcon(c, p, "stop-audio-"+r.ID, "停止播放", "close").Clicked() {
			a.StopHistoryPlayback()
		}
	})
}
func audioTime(seconds float64) string {
	s := max(0, int(seconds))
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func (a *App) historyDetails(c *ui.Context, p palette) {
	if a.historyDetail == nil {
		return
	}
	r := *a.historyDetail
	var meta history.Meta
	_ = json.Unmarshal(r.ModeMeta, &meta)
	open := true
	smallDialog(c, p, &open, "转写详情", 640, func() {
		if a.historyWork.message != "" {
			color := p.textSecondary
			if a.historyWork.err {
				color = c.Theme().Danger
			}
			hubText(c, a.historyWork.message).FontSize(14).TextColor(color).Wrap()
		}
		scroll(c.Key("history-details")).MaxHeight(350).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				if message := insertion.StatusText(historyInsertion(meta.Insertion)); message != nil {
					hubText(c, *message).FontSize(13).FixedLineHeight(21).TextColor(p.errorMain).Wrap()
				}
				if meta.Refinement != nil && meta.Refinement.Kind == "fallback" {
					hubText(c, "Text refinement failed. Your original transcript is available. Retry refinement to open the revised text in a card.").FontSize(13).FixedLineHeight(21).TextColor(p.textSecondary).Wrap()
				}
				for _, part := range []struct{ title, text string }{{"原始转写", meta.Transcript}, {"润写结果", r.RefinedText}} {
					hubText(c, part.title).FontSize(14).FontWeight(500).TextColor(p.textSecondary)
					ui.Text(c, part.text).FontSize(14).FixedLineHeight(22).TextColor(p.textPrimary).Wrap().Selectable()
				}
			})
		})
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if pillButton(c, p, "detail-refine-"+r.ID, "使用当前设置重新润写", false).Disabled(a.historyWork.id != "" || a.historyActions.Retry == nil || meta.Transcript == "").Clicked() {
				a.runHistoryAction(r, "refine", "")
			}
			if pillButton(c, p, "detail-copy-"+r.ID, "复制文本", true).Clicked() {
				c.WriteClipboard(r.RefinedText)
			}
		})
	})
	if !open {
		a.historyDetail = nil
	}
}

func historyInsertion(value *history.Insertion) *insertion.Outcome {
	if value == nil {
		return nil
	}
	return &insertion.Outcome{Verification: insertion.Verification(value.Verification), Method: insertion.Method(value.Method), OK: value.OK, Error: value.Error}
}
