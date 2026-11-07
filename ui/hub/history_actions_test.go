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
	"github.com/yohoia/mygo-sayrel/internal/webaction"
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
		retried.Store(id == r.ID && !refine)
		return errors.New("fixture retry failed")
	}, ExportAudio: func(id, title string) (bool, error) { return true, nil }})
	tt := ui.NewTester(a.View, 1080, 750)
	tt.SetLocale("zh-CN")
	tt.Frame()
	if err := tt.Click("更多操作"); err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"重试转录", "下载音频", "删除转录"} {
		if !slices.Contains(tt.Menu(), label) {
			t.Fatalf("menu missing %q: %v", label, tt.Menu())
		}
	}
	if err := tt.ChooseMenuItem("重试转录"); err != nil {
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
	if tt.HasText("查看详情") || slices.Contains(tt.Menu(), "使用当前设置重新润写") {
		t.Fatal("history exposed unsupported manual refinement controls")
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
		if tt.HasText("播放进度") || tt.HasText("播放录音") {
			t.Fatal("Typeless history must not expose the old inline audio player")
		}
		tt.SetSize(750, 520)
		tt.Frame()
		save(t, os.Getenv("SAYREL_SHOTS"), "history-audio-small-"+mode, tt)
		a.StopHistoryPlayback()
	}
}

func TestSavedExternalAnswerOpensOnlyOnExplicitView(t *testing.T) {
	a := NewApp()
	called := 0
	a.SetHistoryActions(HistoryActions{OpenURL: func(target string) error {
		called++
		if target != "https://example.com/page" {
			t.Fatalf("target=%q", target)
		}
		return nil
	}})
	r := history.Record{Mode: "ask_anything", RefinedText: "打开网页"}
	meta := history.Meta{Transcript: "打开 https://example.com/page", AIResult: &history.AIResult{Delivery: "external", ExternalAction: &webaction.Action{Type: "open_url", Target: "https://example.com/page"}}}
	// Neither constructing nor rendering history performs an external action.
	if called != 0 {
		t.Fatal("opened without user action")
	}
	a.openHistoryAnswer(r, meta)
	if called != 1 || a.answerDialog {
		t.Fatal("external result opened a card or failed to open the URL")
	}
	meta.AIResult.ExternalAction.Target = "file:///private/tmp/test"
	a.openHistoryAnswer(r, meta)
	if called != 1 || !a.historyWork.err {
		t.Fatal("unsafe saved target was opened")
	}
	a.openHistoryAnswer(r, history.Meta{Transcript: "问题"})
	if !a.answerDialog {
		t.Fatal("regular result did not reopen its card")
	}
}
