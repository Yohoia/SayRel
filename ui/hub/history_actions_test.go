package hub

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	mygoaudio "github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/ui"
	"github.com/yohoia/mygo-sayrel/internal/audio"
	"github.com/yohoia/mygo-sayrel/internal/history"
)

func historyUIFixture(t *testing.T) (*App, history.Record, string) {
	t.Helper()
	ogg, err := audio.EncodeOpus(make([]float32, 16000), 16000, 1, 32000)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "synthetic.ogg")
	if err := os.WriteFile(path, ogg, 0600); err != nil {
		t.Fatal(err)
	}
	meta, _ := json.Marshal(history.Meta{Transcript: "这是原始转写。", Refinement: &history.Refinement{Kind: "completed"}})
	r := history.Record{ID: "synthetic", Mode: "voice_transcript", Status: history.StatusCompleted, RefinedText: "这是润写后的结果。", CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), AudioLocalPath: path, ModeMeta: meta}
	a := NewApp()
	a.SetRoute(RouteHistory)
	a.records = []history.Record{r}
	a.settings.HistoryEnabled = true
	return a, r, path
}
func waitHistoryUI(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for a.historyWork.id != "" && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if a.historyWork.id != "" {
		t.Fatal("history UI operation did not finish")
	}
}

func TestHistoryMenuDispatchAndExportCancellation(t *testing.T) {
	a, r, _ := historyUIFixture(t)
	var retried atomic.Bool
	a.SetHistoryActions(HistoryActions{Retry: func(id string, refine bool) error {
		retried.Store(id == r.ID && refine)
		return errors.New("fixture retry failed")
	}, ExportAudio: func(id, title string) (bool, error) { return true, nil }})
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if err := tt.Click("更多操作"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"重试转录", "使用当前设置重新润写", "下载音频", "删除转录"} {
		if !slices.Contains(tt.Menu(), label) {
			t.Fatalf("menu missing %q: %v", label, tt.Menu())
		}
	}
	if err := tt.ChooseMenuItem("使用当前设置重新润写"); err != nil {
		t.Fatal(err)
	}
	waitHistoryUI(t, a, tt)
	if !retried.Load() || !a.historyWork.err || a.historyWork.message != "fixture retry failed" || a.records[0].RefinedText != r.RefinedText {
		t.Fatal("retry failure not shown or prior result lost")
	}
	a.runHistoryAction(r, "export", "下载音频")
	waitHistoryUI(t, a, tt)
	if a.historyWork.message != "" || a.historyWork.err {
		t.Fatal("canceled save reported success or failure")
	}
	if err := tt.Click("查看详情"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("这是原始转写。") || !tt.HasText("这是润写后的结果。") {
		t.Fatal("details lost text comparison")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if a.historyDetail != nil {
		t.Fatal("details did not close with Escape")
	}
	a.records[0].AudioLocalPath = ""
	tt.Frame()
	if err := tt.Click("更多操作"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("下载音频"); err == nil {
		t.Fatal("download enabled with no saved audio")
	}
}

type trackedAudio struct {
	*os.File
	closed *atomic.Int32
}

func (f trackedAudio) Close() error { f.closed.Add(1); return f.File.Close() }

func TestPlaybackLoadFinishingAfterNavigationClosesStream(t *testing.T) {
	a, r, path := historyUIFixture(t)
	entered, release := make(chan struct{}), make(chan struct{})
	var closed atomic.Int32
	a.SetHistoryActions(HistoryActions{OpenAudio: func(string) (io.ReadSeekCloser, error) {
		f, err := os.Open(path)
		close(entered)
		<-release
		return trackedAudio{f, &closed}, err
	}})
	a.runHistoryAction(r, "play", "")
	select {
	case <-entered:
	case <-time.After(time.Second):
		close(release)
		t.Fatal("audio not opened")
	}
	a.SetRoute(RouteHome)
	close(release)
	tt := ui.NewTester(a.View, 1080, 750)
	waitHistoryUI(t, a, tt)
	deadline := time.Now().Add(time.Second)
	for closed.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if closed.Load() != 1 || a.playback.player != nil {
		t.Fatal("stale load played or leaked audio")
	}
}

func TestHistoryPlaybackAndDetailsRender(t *testing.T) {
	if err := RegisterFonts(); err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		a, r, path := historyUIFixture(t)
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		d, err := audio.NewOpusDecoder(f)
		if err != nil {
			f.Close()
			t.Fatal(err)
		}
		a.playback.player = mygoaudio.NewPlayer(closingOpusDecoder{d, f})
		a.playback.id = r.ID
		a.SetHistoryActions(HistoryActions{OpenAudio: func(string) (io.ReadSeekCloser, error) { return os.Open(path) }})
		tt := ui.NewTester(a.View, 1080, 750)
		tt.SetLocale("zh-CN")
		tt.SetDark(dark)
		tt.Frame()
		mode := "light"
		if dark {
			mode = "dark"
		}
		save(t, os.Getenv("SAYREL_SHOTS"), "history-audio-"+mode, tt)
		if track, ok := tt.Find("播放进度"); ok {
			tt.ClickAt(track.X+track.W*.75, track.Y+track.H/2)
			tt.Frame()
			if pos := a.playback.player.Position(); pos < 500*time.Millisecond {
				t.Fatalf("slider did not seek: %v", pos)
			}
		} else {
			t.Fatal("playback slider missing")
		}
		tt.SetSize(750, 520)
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "history-audio-small-"+mode, tt)
		a.historyDetail = &r
		tt.SetSize(1080, 750)
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "history-details-"+mode, tt)
		a.StopHistoryPlayback()
	}
}
