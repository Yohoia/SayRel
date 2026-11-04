package providers

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// MessageType distinguishes text and binary WebSocket sends, mirroring the
// string-vs-Buffer distinction in the original Send.
type MessageType int

const (
	TextMessage MessageType = iota + 1
	BinaryMessage
)

// Send writes one message; sessions return any write error so runSession can
// fail the connection.
type Send func(typ MessageType, data []byte) error

// SessionUpdate mirrors the object returned by RealtimeProtocol.receive.
type SessionUpdate struct {
	Ready   bool
	Done    bool
	Partial *string
}

// SessionResult mirrors RealtimeProtocol.result.
type SessionResult struct {
	Text             string
	DetectedLanguage string
	ProviderPolish   bool
}

// RealtimeProtocol mirrors the session state machine in realtime.ts.
type RealtimeProtocol interface {
	Begin(send Send) error
	Receive(message []byte) (SessionUpdate, error)
	Audio(chunk []byte, last bool, send Send) error
	Finish(send Send) error
	Result() (SessionResult, error)
}

var reRealtimePath = regexp.MustCompile(`/(?:api-ws/v1/(?:inference|realtime)|api/v1(?:/services/aigc/multimodal-generation/generation)?)/?$`)

func malformedError() *ProviderError {
	return providerError("The realtime transcription provider returned an invalid protocol message")
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("sayrel-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func safeCode(code any) string {
	if code == nil {
		return "unknown"
	}
	s := fmt.Sprint(code)
	s = regexp.MustCompile(`[^\w.-]`).ReplaceAllString(s, "")
	if len(s) > 60 {
		s = s[:60]
	}
	return s
}

func serviceFailure(code any) *ProviderError {
	return providerError("Realtime transcription failed (" + safeCode(code) + "). Check credentials, model, and service permissions.")
}

func sendEvent(send Send, typ string, data map[string]any) error {
	m := map[string]any{"event_id": newUUID(), "type": typ}
	for k, v := range data {
		m[k] = v
	}
	b, _ := json.Marshal(m)
	return send(TextMessage, b)
}

// wsEvent mirrors eventSchema from realtime.ts.
type wsEvent struct {
	Type       string  `json:"type"`
	ItemID     *string `json:"item_id"`
	Transcript *string `json:"transcript"`
	Delta      *string `json:"delta"`
	Text       *string `json:"text"`
	Language   *string `json:"language"`
	Languages  []struct {
		Code string `json:"code"`
	} `json:"languages"`
	Error *struct {
		Code any `json:"code"`
	} `json:"error"`
}

func parseWSEvent(message []byte) (wsEvent, error) {
	var event wsEvent
	if err := json.Unmarshal(message, &event); err != nil {
		return event, malformedError()
	}
	if event.Type == "" {
		return event, malformedError()
	}
	return event, nil
}

func (e wsEvent) errorCode() any {
	if e.Error != nil {
		return e.Error.Code
	}
	return nil
}

func (e wsEvent) itemID() string {
	if e.ItemID != nil {
		return *e.ItemID
	}
	return "recording"
}

func (e wsEvent) language() string {
	if e.Language != nil {
		return *e.Language
	}
	if len(e.Languages) > 0 {
		return e.Languages[0].Code
	}
	return ""
}

// qwenSession mirrors qwenSession for the OpenAI Realtime and Qwen realtime
// protocols (openai=false for Qwen).
type qwenSession struct {
	openai         bool
	model          string
	req            TranscriptionRequest
	transcriptKeys []string
	transcriptVals map[string]string
	partialKeys    []string
	partialVals    map[string]string
	language       string
}

func newQwenSession(model string, req TranscriptionRequest, openai bool) *qwenSession {
	return &qwenSession{
		openai:         openai,
		model:          model,
		req:            req,
		transcriptVals: map[string]string{},
		partialVals:    map[string]string{},
	}
}

func (q *qwenSession) Begin(send Send) error {
	prompt := transcriptionPrompt(q.req.Dictionary, q.req.Languages)
	transcription := map[string]any{}
	if q.openai {
		transcription["model"] = q.model
		if prompt != "" && q.model != "gpt-realtime-whisper" {
			transcription["prompt"] = prompt
		}
		if q.req.Language != nil {
			if q.model == "gpt-live-transcribe" || q.model == "gpt-transcribe" {
				transcription["languages"] = []string{*q.req.Language}
			} else {
				transcription["language"] = *q.req.Language
			}
		}
	} else if q.req.Language != nil {
		transcription["language"] = *q.req.Language
	}
	var session map[string]any
	if q.openai {
		session = map[string]any{
			"type": "transcription",
			"audio": map[string]any{
				"input": map[string]any{
					"format":         map[string]any{"type": "audio/pcm", "rate": 24000},
					"transcription":  transcription,
					"turn_detection": nil,
				},
			},
		}
	} else {
		session = map[string]any{
			"input_audio_format":        "pcm",
			"sample_rate":               16000,
			"input_audio_transcription": transcription,
			"turn_detection":            nil,
		}
	}
	return sendEvent(send, "session.update", map[string]any{"session": session})
}

func (q *qwenSession) setTranscript(id, text string) {
	if _, ok := q.transcriptVals[id]; !ok {
		q.transcriptKeys = append(q.transcriptKeys, id)
	}
	q.transcriptVals[id] = text
}

func (q *qwenSession) setPartial(id, text string) {
	if _, ok := q.partialVals[id]; !ok {
		q.partialKeys = append(q.partialKeys, id)
	}
	q.partialVals[id] = text
}

func (q *qwenSession) deletePartial(id string) {
	if _, ok := q.partialVals[id]; !ok {
		return
	}
	delete(q.partialVals, id)
	for i, key := range q.partialKeys {
		if key == id {
			q.partialKeys = append(q.partialKeys[:i], q.partialKeys[i+1:]...)
			break
		}
	}
}

func (q *qwenSession) joinTranscripts() string {
	var b strings.Builder
	for _, key := range q.transcriptKeys {
		b.WriteString(q.transcriptVals[key])
	}
	return b.String()
}

func (q *qwenSession) joinAll() string {
	var b strings.Builder
	for _, key := range q.transcriptKeys {
		b.WriteString(q.transcriptVals[key])
	}
	for _, key := range q.partialKeys {
		b.WriteString(q.partialVals[key])
	}
	return b.String()
}

func (q *qwenSession) Receive(message []byte) (SessionUpdate, error) {
	event, err := parseWSEvent(message)
	if err != nil {
		return SessionUpdate{}, err
	}
	if event.Type == "error" || strings.HasSuffix(event.Type, ".failed") {
		return SessionUpdate{}, serviceFailure(event.errorCode())
	}
	if event.Type == "session.updated" || event.Type == "transcription_session.updated" {
		return SessionUpdate{Ready: true}, nil
	}
	if event.Type == "conversation.item.input_audio_transcription.delta" || event.Type == "conversation.item.input_audio_transcription.text" {
		id := event.itemID()
		text := ""
		if event.Text != nil {
			text = *event.Text
		} else {
			delta := ""
			if event.Delta != nil {
				delta = *event.Delta
			}
			text = q.partialVals[id] + delta
		}
		q.setPartial(id, text)
		joined := q.joinAll()
		return SessionUpdate{Partial: &joined}, nil
	}
	if event.Type == "conversation.item.input_audio_transcription.completed" {
		if event.Transcript == nil {
			return SessionUpdate{}, malformedError()
		}
		id := event.itemID()
		q.setTranscript(id, *event.Transcript)
		q.deletePartial(id)
		if lang := event.language(); lang != "" {
			q.language = lang
		}
		joined := q.joinTranscripts()
		return SessionUpdate{Done: q.openai, Partial: &joined}, nil
	}
	return SessionUpdate{Done: !q.openai && event.Type == "session.finished"}, nil
}

func (q *qwenSession) Audio(chunk []byte, last bool, send Send) error {
	return sendEvent(send, "input_audio_buffer.append", map[string]any{"audio": base64.StdEncoding.EncodeToString(chunk)})
}

func (q *qwenSession) Finish(send Send) error {
	if err := sendEvent(send, "input_audio_buffer.commit", map[string]any{}); err != nil {
		return err
	}
	if !q.openai {
		return sendEvent(send, "session.finish", map[string]any{})
	}
	return nil
}

func (q *qwenSession) Result() (SessionResult, error) {
	return SessionResult{Text: q.joinTranscripts(), DetectedLanguage: q.language}, nil
}

// taskEvent mirrors taskEventSchema from realtime.ts.
type taskEvent struct {
	Header struct {
		Event     string `json:"event"`
		TaskID    string `json:"task_id"`
		ErrorCode any    `json:"error_code"`
	} `json:"header"`
	Payload *struct {
		Output *struct {
			Sentence *taskSentence `json:"sentence"`
		} `json:"output"`
	} `json:"payload"`
}

type taskSentence struct {
	SentenceID  int     `json:"sentence_id"`
	Text        *string `json:"text"`
	SentenceEnd *bool   `json:"sentence_end"`
	Heartbeat   *bool   `json:"heartbeat"`
}

// dashscopeTaskSession mirrors dashscopeTaskSession for the Qwen task,
// message and streaming routes.
type dashscopeTaskSession struct {
	taskID         string
	model          string
	req            TranscriptionRequest
	rate           int
	route          string
	providerPolish bool
	sentenceKeys   []int
	sentenceVals   map[int]string
	draftKeys      []int
	draftVals      map[int]string
}

func newDashscopeTaskSession(model string, req TranscriptionRequest, rate int) *dashscopeTaskSession {
	route := QwenAsrRoute(model)
	return &dashscopeTaskSession{
		taskID:         newUUID(),
		model:          model,
		req:            req,
		rate:           rate,
		route:          route,
		providerPolish: route == "message" && req.ProviderPolish,
		sentenceVals:   map[int]string{},
		draftVals:      map[int]string{},
	}
}

func (d *dashscopeTaskSession) Begin(send Send) error {
	parameters := map[string]any{"format": "pcm", "sample_rate": d.rate}
	if d.req.Language != nil {
		parameters["language_hints"] = []string{*d.req.Language}
	}
	if d.route == "message" {
		parameters["intermediate_result_enabled"] = true
		parameters["disfluency_removal_enabled"] = d.providerPolish
	}
	if (d.route == "message" || d.route == "streaming") && len(d.req.Dictionary) > 0 {
		vocab := map[string]int{}
		for _, word := range d.req.Dictionary {
			vocab[word] = 5
		}
		parameters["vocabulary"] = vocab
	}
	body := map[string]any{
		"header": map[string]any{"action": "run-task", "task_id": d.taskID, "streaming": "duplex"},
		"payload": map[string]any{
			"task_group": "audio",
			"task":       "asr",
			"function":   "recognition",
			"model":      d.model,
			"parameters": parameters,
			"input":      map[string]any{},
		},
	}
	b, _ := json.Marshal(body)
	return send(TextMessage, b)
}

func (d *dashscopeTaskSession) Receive(message []byte) (SessionUpdate, error) {
	var event taskEvent
	if err := json.Unmarshal(message, &event); err != nil {
		return SessionUpdate{}, malformedError()
	}
	if event.Header.TaskID != "" && event.Header.TaskID != d.taskID {
		return SessionUpdate{}, malformedError()
	}
	if event.Header.Event == "task-failed" || event.Header.ErrorCode != nil {
		return SessionUpdate{}, serviceFailure(event.Header.ErrorCode)
	}
	var sentence *taskSentence
	if event.Header.Event == "result-generated" && event.Payload != nil && event.Payload.Output != nil {
		sentence = event.Payload.Output.Sentence
	}
	update := SessionUpdate{Ready: event.Header.Event == "task-started", Done: event.Header.Event == "task-finished"}
	if sentence == nil {
		return update, nil
	}
	if sentence.Heartbeat != nil && *sentence.Heartbeat {
		return update, nil
	}
	if sentence.Text == nil || sentence.SentenceEnd == nil {
		return SessionUpdate{}, malformedError()
	}
	if *sentence.SentenceEnd {
		d.setSentence(sentence.SentenceID, *sentence.Text)
		d.deleteDraft(sentence.SentenceID)
	} else if _, ok := d.sentenceVals[sentence.SentenceID]; !ok {
		d.setDraft(sentence.SentenceID, *sentence.Text)
	}
	joined := d.joinAll()
	update.Partial = &joined
	return update, nil
}

func (d *dashscopeTaskSession) setSentence(id int, text string) {
	if _, ok := d.sentenceVals[id]; !ok {
		d.sentenceKeys = append(d.sentenceKeys, id)
	}
	d.sentenceVals[id] = text
}

func (d *dashscopeTaskSession) setDraft(id int, text string) {
	if _, ok := d.draftVals[id]; !ok {
		d.draftKeys = append(d.draftKeys, id)
	}
	d.draftVals[id] = text
}

func (d *dashscopeTaskSession) deleteDraft(id int) {
	if _, ok := d.draftVals[id]; !ok {
		return
	}
	delete(d.draftVals, id)
	for i, key := range d.draftKeys {
		if key == id {
			d.draftKeys = append(d.draftKeys[:i], d.draftKeys[i+1:]...)
			break
		}
	}
}

func (d *dashscopeTaskSession) joinAll() string {
	ids := append([]int(nil), d.sentenceKeys...)
	ids = append(ids, d.draftKeys...)
	sortInts(ids)
	var b strings.Builder
	for _, id := range ids {
		if text, ok := d.sentenceVals[id]; ok {
			b.WriteString(text)
		} else if text, ok := d.draftVals[id]; ok {
			b.WriteString(text)
		}
	}
	return b.String()
}

func sortInts(v []int) {
	for i := 1; i < len(v); i++ {
		for j := i; j > 0 && v[j] < v[j-1]; j-- {
			v[j], v[j-1] = v[j-1], v[j]
		}
	}
}

func (d *dashscopeTaskSession) Audio(chunk []byte, last bool, send Send) error {
	return send(BinaryMessage, chunk)
}

func (d *dashscopeTaskSession) Finish(send Send) error {
	body := map[string]any{
		"header":  map[string]any{"action": "finish-task", "task_id": d.taskID, "streaming": "duplex"},
		"payload": map[string]any{"input": map[string]any{}},
	}
	b, _ := json.Marshal(body)
	return send(TextMessage, b)
}

func (d *dashscopeTaskSession) Result() (SessionResult, error) {
	for _, id := range d.draftKeys {
		if strings.TrimSpace(d.draftVals[id]) != "" {
			return SessionResult{}, providerError("The provider ended without a final sentence; the complete recording can be retried.")
		}
	}
	ids := append([]int(nil), d.sentenceKeys...)
	sortInts(ids)
	var b strings.Builder
	for _, id := range ids {
		b.WriteString(d.sentenceVals[id])
	}
	return SessionResult{Text: b.String(), ProviderPolish: d.providerPolish}, nil
}

// realtimeRun drives one WebSocket transcription session.
type realtimeRun struct {
	conn        *websocket.Conn
	session     RealtimeProtocol
	audio       []byte
	sampleRate  int
	readyOnOpen bool
	ctx         context.Context
	cancel      context.CancelFunc

	mu        sync.Mutex
	settled   bool
	started   bool
	sealed    bool
	ready     bool
	connectT  *time.Timer
	deadlineT *time.Timer

	outCh chan realtimeOutcome
}

type realtimeOutcome struct {
	text             string
	detectedLanguage string
	providerPolish   bool
	err              error
}

func (r *realtimeRun) finish(out realtimeOutcome) {
	r.mu.Lock()
	if r.settled {
		r.mu.Unlock()
		return
	}
	r.settled = true
	r.mu.Unlock()
	if r.connectT != nil {
		r.connectT.Stop()
	}
	if r.deadlineT != nil {
		r.deadlineT.Stop()
	}
	r.cancel()
	_ = r.conn.Close(websocket.StatusNormalClosure, "")
	select {
	case r.outCh <- out:
	default:
	}
}

func (r *realtimeRun) fail(err error) {
	r.finish(realtimeOutcome{err: err})
}

func (r *realtimeRun) isSettled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.settled
}

func (r *realtimeRun) send(typ MessageType, data []byte) error {
	if r.isSettled() {
		return providerError("The realtime transcription connection was closed")
	}
	var wtyp websocket.MessageType
	if typ == TextMessage {
		wtyp = websocket.MessageText
	} else {
		wtyp = websocket.MessageBinary
	}
	return r.conn.Write(r.ctx, wtyp, data)
}

func (r *realtimeRun) markReady() {
	r.mu.Lock()
	if r.ready || r.settled {
		r.mu.Unlock()
		return
	}
	r.ready = true
	r.mu.Unlock()
	if r.connectT != nil {
		r.connectT.Stop()
	}
	go r.stream()
}

func (r *realtimeRun) stream() {
	r.mu.Lock()
	if r.started || r.settled {
		r.mu.Unlock()
		return
	}
	r.started = true
	r.mu.Unlock()

	bytesPerChunk := r.sampleRate / 5 * 2
	start := time.Now()
	for offset := 0; offset < len(r.audio); offset += bytesPerChunk {
		elapsed := time.Duration(float64(offset)/float64(r.sampleRate*2)*1000) * time.Millisecond
		wait := start.Add(elapsed).Sub(time.Now())
		if wait > 0 {
			select {
			case <-time.After(wait):
			case <-r.ctx.Done():
				return
			}
		}
		if r.isSettled() {
			return
		}
		end := offset + bytesPerChunk
		if end > len(r.audio) {
			end = len(r.audio)
		}
		chunk := r.audio[offset:end]
		last := offset+len(chunk) >= len(r.audio)
		if last {
			r.mu.Lock()
			r.sealed = true
			r.mu.Unlock()
		}
		if err := r.session.Audio(chunk, last, r.send); err != nil {
			r.fail(err)
			return
		}
	}
	if err := r.session.Finish(r.send); err != nil {
		r.fail(err)
	}
}

func (r *realtimeRun) readLoop() {
	for {
		_, data, err := r.conn.Read(r.ctx)
		if err != nil {
			if r.isSettled() {
				return
			}
			r.fail(providerError("The realtime service disconnected before the final result. Please try again."))
			return
		}
		update, err := r.session.Receive(data)
		if err != nil {
			r.fail(err)
			return
		}
		if update.Done {
			r.mu.Lock()
			sealed := r.sealed
			r.mu.Unlock()
			if !sealed {
				r.fail(providerError("The provider ended transcription before audio upload finished. Please try again."))
				return
			}
			res, err := r.session.Result()
			if err != nil {
				r.fail(err)
				return
			}
			r.finish(realtimeOutcome{text: res.Text, detectedLanguage: res.DetectedLanguage, providerPolish: res.ProviderPolish})
			return
		}
		if update.Ready {
			r.markReady()
		}
	}
}

// runSession mirrors runSession: stream the full recording over WebSocket and
// return the final transcript.
func runSession(ctx context.Context, url string, headers map[string]string, session RealtimeProtocol, audio []byte, sampleRate int, readyOnOpen bool) (string, string, bool, error) {
	if ctx.Err() != nil {
		return "", "", false, providerError("Request cancelled")
	}
	hdr := http.Header{}
	for k, v := range headers {
		hdr.Set(k, v)
	}
	conn, _, err := websocket.Dial(ctx, url, &websocket.DialOptions{HTTPHeader: hdr})
	if err != nil {
		if ctx.Err() != nil {
			return "", "", false, providerError("Request cancelled")
		}
		return "", "", false, providerError("Could not connect to the realtime service. Check the URL, credentials, and network.")
	}

	runCtx, cancel := context.WithCancel(ctx)
	r := &realtimeRun{
		conn:        conn,
		session:     session,
		audio:       audio,
		sampleRate:  sampleRate,
		readyOnOpen: readyOnOpen,
		ctx:         runCtx,
		cancel:      cancel,
		outCh:       make(chan realtimeOutcome, 1),
	}
	deadlineMs := math.Ceil(float64(len(audio)) / float64(sampleRate*2) * 1000)
	r.deadlineT = time.AfterFunc(45*time.Second+time.Duration(deadlineMs)*time.Millisecond, func() {
		r.fail(providerError("Realtime transcription timed out. Check the URL and network."))
	})
	r.connectT = time.AfterFunc(15*time.Second, func() {
		r.fail(providerError("The realtime connection or configuration was not confirmed. Check the URL, credentials, and protocol."))
	})

	go func() {
		<-runCtx.Done()
		r.fail(providerError("Request cancelled"))
	}()

	if err := session.Begin(r.send); err != nil {
		r.fail(err)
	} else if readyOnOpen {
		r.markReady()
	}
	go r.readLoop()

	out := <-r.outCh
	return out.text, out.detectedLanguage, out.providerPolish, out.err
}

// qwenRealtimeConfig mirrors the qwen-asr branch of realtimeConfiguration.
func qwenRealtimeConfig(p Profile, model string, req TranscriptionRequest) (string, map[string]string, RealtimeProtocol, int, error) {
	route := QwenAsrRoute(model)
	fun := route == "task" || route == "message" || route == "streaming"
	sampleRate := 16000
	if fun && strings.Contains(model, "8k") {
		sampleRate = 8000
	}
	u, err := websocketURL(p.Endpoint, "/api-ws/v1/realtime")
	if err != nil {
		return "", nil, nil, 0, err
	}
	target := "/api-ws/v1/realtime"
	if fun {
		target = "/api-ws/v1/inference"
	}
	u.Path = reRealtimePath.ReplaceAllString(u.Path, target)
	q := u.Query()
	if fun {
		q.Del("model")
	} else {
		m := model
		if m == "qwen3-asr-flash" {
			m = "qwen3-asr-flash-realtime"
		}
		q.Set("model", m)
	}
	u.RawQuery = q.Encode()

	headers := map[string]string{}
	if b := bearer(p.APIKey); b != "" {
		headers["Authorization"] = b
	}
	var session RealtimeProtocol
	if fun {
		session = newDashscopeTaskSession(model, req, sampleRate)
	} else {
		session = newQwenSession(model, req, false)
	}
	return u.String(), headers, session, sampleRate, nil
}

// runRealtime mirrors transcribeRealtime's realtime branch for qwen-asr.
func runRealtime(ctx context.Context, p Profile, model string, req TranscriptionRequest) (TranscriptionResult, error) {
	url, headers, session, sampleRate, readyOnOpen, err := realtimeConfiguration(p, model, req)
	if err != nil {
		return TranscriptionResult{}, err
	}
	audio, err := audioSamples(req.PCM, req.SampleRate, sampleRate)
	if err != nil {
		return TranscriptionResult{}, err
	}
	text, detectedLanguage, providerPolish, err := runSession(ctx, url, headers, session, audio, sampleRate, readyOnOpen)
	if err != nil {
		return TranscriptionResult{}, err
	}
	return TranscriptionResult{Text: text, DetectedLanguage: detectedLanguage, Provider: p.ID, ProviderPolish: providerPolish}, nil
}

// SupportsLiveTranscription mirrors supportsLiveTranscription for the
// protocols implemented in this build (qwen-asr only).
func SupportsLiveTranscription(p Profile, model string) bool {
	if p.Protocol == "openai-realtime" || p.Protocol == "soniox" {
		return true
	}
	if p.Protocol == "elevenlabs" {
		return strings.Contains(model, "realtime")
	}
	if p.Protocol == "volcengine-asr" {
		return model == "bigmodel" || model == "bigmodel_nostream" || model == "bigmodel_async"
	}
	if p.Protocol != "qwen-asr" {
		return false
	}
	route := QwenAsrRoute(model)
	return strings.Contains(model, "realtime") || route == "message" || route == "streaming"
}

// StartLiveTranscription mirrors startLiveTranscription for qwen-asr: open a
// streaming session that emits partials during recording.
func StartLiveTranscription(ctx context.Context, p Profile, model string, req TranscriptionRequest, inputRate int, onPartial func(string), onReady func()) (*LiveSession, error) {
	if !SupportsLiveTranscription(p, model) {
		return nil, providerError("This model requires batch transcription")
	}
	if ctx.Err() != nil {
		return nil, providerError("Request cancelled")
	}
	url, headers, session, sampleRate, readyOnOpen, err := realtimeConfiguration(p, model, req)
	if err != nil {
		return nil, err
	}
	return openRealtimeTransport(ctx, url, headers, session, sampleRate, inputRate, readyOnOpen, p.ID, onPartial, onReady), nil
}
