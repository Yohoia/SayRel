package audio

import (
	"bytes"
	"math"
	"os"
	"runtime"
	"testing"
	"time"

	mygoaudio "github.com/egoist/mygo/audio"
)

// Opt-in device check: plays only a quiet, generated quarter-second tone.
// Normal test runs never open an audio output or play saved user recordings.
func TestHistoryNativePlaybackOutput(t *testing.T) {
	if runtime.GOOS != "darwin" || os.Getenv("SAYREL_AUDIO_OUTPUT_CHECK") != "1" {
		t.Skip("opt-in macOS output check")
	}
	pcm := make([]float32, 4000)
	for i := range pcm {
		pcm[i] = float32(.03 * math.Sin(2*math.Pi*440*float64(i)/16000))
	}
	ogg, err := EncodeOpus(pcm, 16000, 1, 32000)
	if err != nil {
		t.Fatal(err)
	}
	d, err := NewOpusDecoder(bytes.NewReader(ogg))
	if err != nil {
		t.Fatal(err)
	}
	p := mygoaudio.NewPlayer(d)
	defer p.Close()
	ended := make(chan struct{}, 1)
	off := p.OnEnd(func() { ended <- struct{}{} })
	defer off()
	p.Play()
	select {
	case <-ended:
	case <-time.After(3 * time.Second):
		t.Fatal("native playback did not finish")
	}
	if err := mygoaudio.Err(); err != nil {
		t.Fatalf("native output: %v", err)
	}
	if p.Playing() || p.Position() < 200*time.Millisecond {
		t.Fatal("playback did not reach its end")
	}
}
