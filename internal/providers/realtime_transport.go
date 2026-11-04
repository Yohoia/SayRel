package providers

import (
	"context"
	"encoding/binary"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// StreamingPcm16 mirrors StreamingPcm16 from realtimeTransport.ts: it
// resamples recorder chunks to the session rate and carries fractional sample
// positions across chunks, including the final sample on Finish.
type StreamingPcm16 struct {
	inputRate    int
	outputRate   int
	pending      []float32
	sourceOffset int
	totalInput   int
	emitted      int
}

// NewStreamingPcm16 returns an encoder converting inputRate audio to
// outputRate 16-bit LE PCM.
func NewStreamingPcm16(inputRate, outputRate int) *StreamingPcm16 {
	return &StreamingPcm16{inputRate: inputRate, outputRate: outputRate}
}

// Encode consumes chunk and returns the next resampled int16 LE bytes. final
// flushes any remaining fractional sample so no audio is lost at the end.
func (s *StreamingPcm16) Encode(chunk []float32, final bool) ([]byte, error) {
	for _, sample := range chunk {
		if math.IsNaN(float64(sample)) || math.IsInf(float64(sample), 0) {
			return nil, providerError("The recording contains invalid audio samples")
		}
	}
	input := make([]float32, len(s.pending)+len(chunk))
	copy(input, s.pending)
	copy(input[len(s.pending):], chunk)
	s.totalInput += len(chunk)

	ratio := float64(s.inputRate) / float64(s.outputRate)
	var targetCount int
	if final {
		targetCount = int(math.Round(float64(s.totalInput) / ratio))
	} else if ratio >= 1 {
		targetCount = int(math.Floor(float64(s.totalInput) / ratio))
	} else {
		targetCount = int(math.Max(0, math.Ceil((float64(s.totalInput)-1)/ratio)))
	}

	var out []int
	for s.emitted < targetCount {
		position := float64(s.emitted)*ratio - float64(s.sourceOffset)
		var sample float64
		if ratio > 1 {
			end := math.Min(position+ratio, float64(len(input)))
			sum := 0.0
			for index := int(math.Floor(position)); index < int(math.Ceil(end)); index++ {
				sum += float64(input[index]) * (math.Min(float64(index+1), end) - math.Max(float64(index), position))
			}
			sample = sum / (end - position)
		} else {
			left := int(math.Floor(position))
			right := left + 1
			if right >= len(input) {
				right = len(input) - 1
			}
			sample = float64(input[left]) + (float64(input[right])-float64(input[left]))*(position-float64(left))
		}
		value := math.Max(-1, math.Min(1, sample))
		var v int
		if value < 0 {
			v = int(math.Round(value * 32768))
		} else {
			v = int(math.Round(value * 32767))
		}
		out = append(out, v)
		s.emitted++
	}

	consumed := int(math.Floor(float64(s.emitted)*ratio) - float64(s.sourceOffset))
	if consumed < 0 {
		consumed = 0
	}
	if consumed > len(input) {
		consumed = len(input)
	}
	s.pending = append([]float32(nil), input[consumed:]...)
	s.sourceOffset += consumed

	buf := make([]byte, len(out)*2)
	for i, v := range out {
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(int16(v)))
	}
	return buf, nil
}

// LiveOutcome is the final result of a live transcription session.
type LiveOutcome struct {
	Result TranscriptionResult
	Err    error
}

// LiveSession mirrors LiveTranscriptionSession: PCM is pushed during
// recording and the final transcript is delivered on Result.
type LiveSession struct {
	outCh    chan LiveOutcome
	partials chan string

	conn       *websocket.Conn
	encoder    *StreamingPcm16
	session    RealtimeProtocol
	sampleRate int
	provider   string
	ctx        context.Context
	cancel     context.CancelFunc
	onPartial  func(string)
	onReady    func()

	mu          sync.Mutex
	settled     bool
	ready       bool
	ended       bool
	sealed      bool
	pumping     bool
	queuedBytes int
	queue       [][]byte
	connectT    *time.Timer
	sessionT    *time.Timer
	finalT      *time.Timer
}

// Result returns the channel that delivers the final transcription outcome.
func (l *LiveSession) Result() <-chan LiveOutcome { return l.outCh }

// Partials returns the channel that delivers live partial transcripts, or nil
// when none are available. The channel closes when the session settles.
func (l *LiveSession) Partials() <-chan string { return l.partials }

// PushPCM mirrors pushPcm: encode and queue the chunk for streaming.
func (l *LiveSession) PushPCM(chunk []float32) {
	l.mu.Lock()
	if l.settled || l.ended {
		l.mu.Unlock()
		return
	}
	l.mu.Unlock()
	encoded, err := l.encoder.Encode(chunk, false)
	if err != nil {
		l.fail(err)
		return
	}
	l.enqueue(encoded)
}

// Finish mirrors finish: flush the encoder tail, seal, and await the final
// result on the Result channel.
func (l *LiveSession) Finish() {
	l.mu.Lock()
	if l.settled || l.ended {
		l.mu.Unlock()
		return
	}
	l.ended = true
	l.mu.Unlock()
	l.finalT = time.AfterFunc(45*time.Second, func() {
		l.fail(providerError("Realtime transcription timed out waiting for the final result."))
	})
	encoded, err := l.encoder.Encode(nil, true)
	if err != nil {
		l.fail(err)
		return
	}
	l.enqueue(encoded)
	l.pump()
}

// Abort mirrors abort: cancel the session.
func (l *LiveSession) Abort() {
	l.fail(providerError("Request cancelled"))
}

func (l *LiveSession) deliver(out LiveOutcome) {
	l.mu.Lock()
	if l.settled {
		l.mu.Unlock()
		return
	}
	l.settled = true
	close(l.partials)
	l.mu.Unlock()
	if l.connectT != nil {
		l.connectT.Stop()
	}
	if l.sessionT != nil {
		l.sessionT.Stop()
	}
	if l.finalT != nil {
		l.finalT.Stop()
	}
	l.cancel()
	if l.conn != nil {
		_ = l.conn.Close(websocket.StatusNormalClosure, "")
	}
	select {
	case l.outCh <- out:
	default:
	}
}

func (l *LiveSession) fail(err error) {
	l.deliver(LiveOutcome{Err: err})
}

func (l *LiveSession) isSettled() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.settled
}

// emitPartial forwards a partial transcript unless the session has already
// settled. It holds l.mu while sending so deliver's close cannot race a send.
func (l *LiveSession) emitPartial(text string) {
	l.mu.Lock()
	if l.settled {
		l.mu.Unlock()
		return
	}
	select {
	case l.partials <- text:
	default:
	}
	l.mu.Unlock()
}

func (l *LiveSession) send(typ MessageType, data []byte) error {
	if l.isSettled() {
		return providerError("The realtime transcription connection was closed")
	}
	var wtyp websocket.MessageType
	if typ == TextMessage {
		wtyp = websocket.MessageText
	} else {
		wtyp = websocket.MessageBinary
	}
	return l.conn.Write(l.ctx, wtyp, data)
}

func (l *LiveSession) markReady() {
	l.mu.Lock()
	if l.ready || l.settled {
		l.mu.Unlock()
		return
	}
	l.ready = true
	l.mu.Unlock()
	if l.connectT != nil {
		l.connectT.Stop()
	}
	if l.onReady != nil {
		l.onReady()
	}
	l.pump()
}

func (l *LiveSession) enqueue(buffer []byte) {
	bytesPerChunk := l.sampleRate / 5 * 2
	l.mu.Lock()
	for offset := 0; offset < len(buffer); offset += bytesPerChunk {
		end := offset + bytesPerChunk
		if end > len(buffer) {
			end = len(buffer)
		}
		l.queue = append(l.queue, buffer[offset:end])
	}
	l.queuedBytes += len(buffer)
	over := l.queuedBytes > l.sampleRate*2*15
	l.mu.Unlock()
	if over {
		l.fail(providerError("The realtime connection fell behind audio capture."))
		return
	}
	l.pump()
}

func (l *LiveSession) pump() {
	l.mu.Lock()
	if l.pumping || !l.ready || l.settled {
		l.mu.Unlock()
		return
	}
	l.pumping = true
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		l.pumping = false
		l.mu.Unlock()
	}()
	for {
		l.mu.Lock()
		if l.settled {
			l.mu.Unlock()
			return
		}
		if len(l.queue) == 0 {
			ended := l.ended
			sealed := l.sealed
			l.mu.Unlock()
			if ended && !sealed {
				l.mu.Lock()
				l.sealed = true
				l.mu.Unlock()
				finish := l.session.Finish
				if session, ok := l.session.(interface{ FinishLive(Send) error }); ok {
					finish = session.FinishLive
				}
				if err := finish(l.send); err != nil {
					l.fail(err)
				}
			}
			return
		}
		chunk := l.queue[0]
		l.queue = l.queue[1:]
		l.queuedBytes -= len(chunk)
		l.mu.Unlock()
		if err := l.session.Audio(chunk, false, l.send); err != nil {
			l.fail(err)
			return
		}
	}
}

func (l *LiveSession) readLoop() {
	for {
		_, data, err := l.conn.Read(l.ctx)
		if err != nil {
			if l.isSettled() {
				return
			}
			l.fail(providerError("The realtime connection closed before returning a final transcript."))
			return
		}
		update, err := l.session.Receive(data)
		if err != nil {
			l.fail(err)
			return
		}
		if update.Done {
			l.mu.Lock()
			sealed := l.sealed
			l.mu.Unlock()
			if !sealed {
				l.fail(providerError("The provider ended transcription before recording finished"))
				return
			}
			res, err := l.session.Result()
			if err != nil {
				l.fail(err)
				return
			}
			l.deliver(LiveOutcome{Result: TranscriptionResult{Text: res.Text, DetectedLanguage: res.DetectedLanguage, Provider: l.provider, ProviderPolish: res.ProviderPolish}})
			return
		}
		if update.Partial != nil {
			l.emitPartial(*update.Partial)
			if l.onPartial != nil {
				l.onPartial(*update.Partial)
			}
		}
		if update.Ready {
			l.markReady()
		}
	}
}

// openRealtimeTransport mirrors openRealtimeTransport: stream pushed PCM over
// a WebSocket using the given session, delivering the result asynchronously.
func openRealtimeTransport(ctx context.Context, url string, headers map[string]string, session RealtimeProtocol, sampleRate int, inputRate int, readyOnOpen bool, provider string, onPartial func(string), onReady func()) *LiveSession {
	hdr := http.Header{}
	for k, v := range headers {
		hdr.Set(k, v)
	}
	runCtx, cancel := context.WithCancel(ctx)
	l := &LiveSession{
		outCh:      make(chan LiveOutcome, 1),
		partials:   make(chan string, 64),
		encoder:    NewStreamingPcm16(inputRate, sampleRate),
		session:    session,
		sampleRate: sampleRate,
		provider:   provider,
		ctx:        runCtx,
		cancel:     cancel,
		onPartial:  onPartial,
		onReady:    onReady,
	}
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: hdr})
	if err != nil {
		l.fail(providerError("Could not connect to the realtime service. Check the URL, credentials, and network."))
		return l
	}
	l.conn = conn
	l.sessionT = time.AfterFunc(360*time.Second, func() {
		l.fail(providerError("Realtime transcription timed out."))
	})
	l.connectT = time.AfterFunc(15*time.Second, func() {
		l.fail(providerError("The realtime connection or configuration was not confirmed."))
	})
	go func() {
		<-runCtx.Done()
		l.fail(providerError("Request cancelled"))
	}()
	if err := session.Begin(l.send); err != nil {
		l.fail(err)
	} else if readyOnOpen {
		l.markReady()
	}
	go l.readLoop()
	return l
}
