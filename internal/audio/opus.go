// Package audio encodes captured PCM into the same Ogg/Opus history format
// SayRel writes for saved recordings. The container and codec work is
// delegated to go-opus's oggopus package rather than reimplementing the Ogg
// page writer in the original opusWorker.ts.
package audio

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/tphakala/go-opus/oggopus"
)

// EncodeOpus encodes interleaved float32 PCM as an Ogg/Opus stream using the
// original AUDIO constants: mono, 32000 bps VBR, complexity 9. The frame
// duration stays at the Opus 20 ms default (320 samples at 16 kHz), matching
// opusWorker.ts's frameSize = sampleRate / 50.
func EncodeOpus(pcm []float32, sampleRate, channels, bitrate int) ([]byte, error) {
	pcm16 := float32ToInt16(pcm)
	buf := make([]byte, len(pcm16)*2)
	for i, v := range pcm16 {
		binary.LittleEndian.PutUint16(buf[2*i:2*i+2], uint16(v))
	}

	var out bytes.Buffer
	cfg := oggopus.Config{
		SampleRate: sampleRate,
		Channels:   channels,
		Bitrate:    bitrate,
		Complexity: 9,
		Vendor:     "Sayrel",
	}
	if err := oggopus.EncodeInterleaved(&out, cfg, buf); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// float32ToInt16 mirrors opusWorker.ts pcmToInt16: clamp to [-1, 1], then map
// negative values to 0x8000 and non-negative values to 0x7fff.
func float32ToInt16(pcm []float32) []int16 {
	out := make([]int16, len(pcm))
	for i, s := range pcm {
		if s > 1 {
			s = 1
		} else if s < -1 {
			s = -1
		} else if math.IsNaN(float64(s)) {
			s = 0
		}
		if s < 0 {
			out[i] = int16(s * 0x8000)
		} else {
			out[i] = int16(s * 0x7fff)
		}
	}
	return out
}
