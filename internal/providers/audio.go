package providers

import (
	"encoding/binary"
	"math"
)

// pcm16 mirrors pcm16: converts float32 samples in [-1,1] to int16 LE.
func pcm16(pcm []float32) []byte {
	out := make([]byte, len(pcm)*2)
	for i, s := range pcm {
		s = float32(math.Max(-1, math.Min(1, float64(s))))
		var v int
		if s < 0 {
			v = int(math.Round(float64(s) * 32768))
		} else {
			v = int(math.Round(float64(s) * 32767))
		}
		binary.LittleEndian.PutUint16(out[i*2:], uint16(int16(v)))
	}
	return out
}

// wavAudio mirrors wavAudio: a 16-bit mono PCM WAV file.
func wavAudio(pcm []float32, sampleRate int) []byte {
	data := pcm16(pcm)
	header := make([]byte, 44)
	copy(header[0:4], "RIFF")
	binary.LittleEndian.PutUint32(header[4:], uint32(36+len(data)))
	copy(header[8:12], "WAVE")
	copy(header[12:16], "fmt ")
	binary.LittleEndian.PutUint32(header[16:], 16)
	binary.LittleEndian.PutUint16(header[20:], 1)
	binary.LittleEndian.PutUint16(header[22:], 1)
	binary.LittleEndian.PutUint32(header[24:], uint32(sampleRate))
	binary.LittleEndian.PutUint32(header[28:], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(header[32:], 2)
	binary.LittleEndian.PutUint16(header[34:], 16)
	copy(header[36:40], "data")
	binary.LittleEndian.PutUint32(header[40:], uint32(len(data)))
	return append(header, data...)
}
