package audio

import (
	"bytes"
	"context"
	"errors"
	"math"
	"testing"
)

func TestHistoryOpusDecodeRateLengthAndSeek(t *testing.T) {
	pcm := make([]float32, 16000)
	for i := range pcm {
		pcm[i] = float32(.25 * math.Sin(2*math.Pi*440*float64(i)/16000))
	}
	ogg, err := EncodeOpus(pcm, 16000, 1, 32000)
	if err != nil {
		t.Fatal(err)
	}
	decoded, rate, err := DecodeOpusMono(context.Background(), bytes.NewReader(ogg))
	if err != nil {
		t.Fatal(err)
	}
	if rate != 48000 || len(decoded) != 48000 {
		t.Fatalf("rate=%d samples=%d", rate, len(decoded))
	}
	d, err := NewOpusDecoder(bytes.NewReader(ogg))
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != 48000 || d.Channels() != 1 {
		t.Fatal("invalid stream metadata")
	}
	if err := d.SetPosition(24000); err != nil {
		t.Fatal(err)
	}
	buf := make([]float32, 480)
	n, err := d.Read(buf)
	if err != nil || n != 480 {
		t.Fatalf("seek read=%d %v", n, err)
	}
	energy := float32(0)
	for _, sample := range buf {
		energy += sample * sample
	}
	if energy < .1 {
		t.Fatal("seek lost audible content")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := DecodeOpusMono(ctx, bytes.NewReader(ogg)); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel=%v", err)
	}
	if _, err := NewOpusDecoder(bytes.NewReader([]byte("broken audio"))); err == nil {
		t.Fatal("accepted corrupt audio")
	}
}
