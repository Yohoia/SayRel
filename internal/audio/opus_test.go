package audio

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"

	"github.com/tphakala/go-opus/oggopus"
)

func TestEncodeOpusRoundTrip(t *testing.T) {
	// A 20 ms mono frame at 16 kHz, enough to produce real audio plus the
	// container's end padding.
	pcm := make([]float32, 16000)
	for i := range pcm {
		pcm[i] = float32(math.Sin(2 * math.Pi * 440 * float64(i) / 16000))
	}

	ogg, err := EncodeOpus(pcm, 16000, 1, 32000)
	if err != nil {
		t.Fatalf("EncodeOpus: %v", err)
	}
	if len(ogg) < 4 || string(ogg[:4]) != "OggS" {
		t.Fatalf("output does not start with OggS magic: %q", ogg[:4])
	}

	decoded, info, err := oggopus.DecodeInterleaved(bytes.NewReader(ogg))
	if err != nil {
		t.Fatalf("DecodeInterleaved: %v", err)
	}
	if info.Channels != 1 {
		t.Fatalf("channels = %d, want 1", info.Channels)
	}
	if info.InputSampleRate != 16000 {
		t.Fatalf("input sample rate = %d, want 16000", info.InputSampleRate)
	}
	if info.OutputSampleRate != 48000 {
		t.Fatalf("output sample rate = %d, want 48000", info.OutputSampleRate)
	}
	// The decoded sample count (excluding pre-skip) must round-trip to the
	// source length at 16 kHz.
	samples := len(decoded) / 2
	if samples < 16000 {
		t.Fatalf("decoded samples = %d, want >= 16000", samples)
	}

	// The first real sample must survive the round trip with a sane amplitude
	// (a loose range check, since Opus is lossy).
	got := int16(binary.LittleEndian.Uint16(decoded[2*info.PreSkip : 2*info.PreSkip+2]))
	if math.Abs(float64(got)) < 1000 {
		t.Fatalf("decoded first sample too quiet: %d", got)
	}
}

func TestFloat32ToInt16(t *testing.T) {
	cases := []struct {
		in   float32
		want int16
	}{
		{0, 0},
		{1, 0x7fff},
		{-1, -0x8000},
		{0.5, 0x3fff},
		{-0.5, -0x4000},
		{2, 0x7fff},
		{-2, -0x8000},
		{float32(math.NaN()), 0},
	}
	for _, c := range cases {
		if got := float32ToInt16([]float32{c.in})[0]; got != c.want {
			t.Errorf("float32ToInt16(%v) = %d, want %d", c.in, got, c.want)
		}
	}
}
