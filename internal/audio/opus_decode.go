package audio

import (
	"context"
	"encoding/binary"
	"io"

	"github.com/tphakala/go-opus/oggopus"
)

// OpusDecoder adapts the existing history codec to mygo/audio's streaming
// decoder interface. The codec handles pre-skip, end trimming and seeking.
type OpusDecoder struct {
	decoder *oggopus.Decoder
	buffer  []byte
}

func NewOpusDecoder(r io.ReadSeeker) (*OpusDecoder, error) {
	d, err := oggopus.NewDecoder(r)
	if err != nil {
		return nil, err
	}
	return &OpusDecoder{decoder: d}, nil
}
func (d *OpusDecoder) SampleRate() int { return int(d.decoder.Info().OutputSampleRate) }
func (d *OpusDecoder) Channels() int   { return d.decoder.Info().Channels }
func (d *OpusDecoder) Len() int64 {
	n, err := d.decoder.Length()
	if err != nil {
		return -1
	}
	return n
}
func (d *OpusDecoder) SetPosition(frame int64) error {
	_, err := d.decoder.SeekToSample(frame)
	return err
}
func (d *OpusDecoder) Read(samples []float32) (int, error) {
	size := len(samples) / d.Channels() * d.Channels() * 2
	if size == 0 {
		return 0, io.ErrShortBuffer
	}
	if cap(d.buffer) < size {
		d.buffer = make([]byte, size)
	}
	n, err := d.decoder.Read(d.buffer[:size])
	for i := 0; i < n/2; i++ {
		samples[i] = float32(int16(binary.LittleEndian.Uint16(d.buffer[2*i:]))) / 32768
	}
	return n / 2, err
}

// DecodeOpusMono preserves the decoder's 48 kHz rate. Existing provider
// adapters perform their original resampling for the selected ASR protocol.
func DecodeOpusMono(ctx context.Context, r io.ReadSeeker) ([]float32, int, error) {
	d, err := NewOpusDecoder(r)
	if err != nil {
		return nil, 0, err
	}
	var pcm []float32
	buf := make([]float32, 4096*d.Channels())
	for {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		n, err := d.Read(buf)
		for i := 0; i < n; i += d.Channels() {
			var mono float32
			for ch := 0; ch < d.Channels(); ch++ {
				mono += buf[i+ch]
			}
			pcm = append(pcm, mono/float32(d.Channels()))
		}
		if err == io.EOF {
			return pcm, d.SampleRate(), nil
		}
		if err != nil {
			return nil, 0, err
		}
	}
}
