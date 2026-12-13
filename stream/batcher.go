package stream

import (
	"sync"
	"time"
)

const EventTypeDelta = "model.transport.delta"
const EventTypeReasoningDelta = "model.transport.reasoning_delta"

type DeltaEvent struct {
	Delta     string `json:"delta"`
	RequestID string `json:"requestId"`
}
type EventEmitter interface {
	Emit(eventType string, payload any)
}

const streamBatchBytes = 32 * 1024
const streamBatchInterval = 16 * time.Millisecond

// Coalesce adjacent text events before JSON-RPC serialization. A blocked writer
// holds the mutex: the producer cannot build an unbounded queue behind it.
type Batcher struct {
	mu         sync.Mutex
	next       EventEmitter
	kind       string
	requestID  string
	text       []byte
	timer      *time.Timer
	generation uint64
	started    bool
	closed     bool
}

func NewBatcher(next EventEmitter) *Batcher {
	return &Batcher{next: next}
}

func (emitter *Batcher) Emit(kind string, payload any) {
	if delta, ok := payload.(DeltaEvent); ok && (kind == EventTypeDelta || kind == EventTypeReasoningDelta) {
		emitter.EmitDelta(kind, delta)
		return
	}
	emitter.mu.Lock()
	defer emitter.mu.Unlock()
	emitter.flushLocked()
	// Non-text events may contain late corrections after Close.
	emitter.next.Emit(kind, payload)
}

// EmitDelta avoids boxing each incoming fragment before batching.
func (emitter *Batcher) EmitDelta(kind string, delta DeltaEvent) {
	emitter.mu.Lock()
	defer emitter.mu.Unlock()
	if emitter.closed {
		return
	}
	if !emitter.started || len(delta.Delta) >= streamBatchBytes {
		emitter.flushLocked()
		emitter.started = true
		emitter.next.Emit(kind, delta)
		return
	}
	if kind != emitter.kind || delta.RequestID != emitter.requestID || len(emitter.text)+len(delta.Delta) > streamBatchBytes {
		emitter.flushLocked()
	}
	emitter.kind, emitter.requestID = kind, delta.RequestID
	if emitter.text == nil {
		emitter.text = make([]byte, 0, streamBatchBytes)
	}
	emitter.text = append(emitter.text, delta.Delta...)
	if len(emitter.text) >= streamBatchBytes {
		emitter.flushLocked()
		return
	}
	if emitter.timer == nil && len(emitter.text) > 0 {
		generation := emitter.generation
		emitter.timer = time.AfterFunc(streamBatchInterval, func() {
			emitter.mu.Lock()
			defer emitter.mu.Unlock()
			if !emitter.closed && generation == emitter.generation {
				emitter.flushLocked()
			}
		})
	}
}

func (emitter *Batcher) flushLocked() {
	emitter.generation++
	if emitter.timer != nil {
		emitter.timer.Stop()
		emitter.timer = nil
	}
	if len(emitter.text) == 0 {
		return
	}
	// The sink may retain the event after Emit returns; transfer an owned string.
	value := DeltaEvent{Delta: string(emitter.text), RequestID: emitter.requestID}
	emitter.text = emitter.text[:0]
	emitter.next.Emit(emitter.kind, value)
}

func (emitter *Batcher) Close() {
	emitter.mu.Lock()
	defer emitter.mu.Unlock()
	emitter.flushLocked()
	emitter.closed = true
}
