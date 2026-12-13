package stream

import (
	"encoding/json"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

type batchTestSink struct {
	mu     sync.Mutex
	types  []string
	values []any
	signal chan struct{}
}

func (sink *batchTestSink) Emit(kind string, value any) {
	sink.mu.Lock()
	defer sink.mu.Unlock()
	sink.types = append(sink.types, kind)
	sink.values = append(sink.values, value)
	if sink.signal != nil {
		select {
		case sink.signal <- struct{}{}:
		default:
		}
	}
}

func TestBatchedStreamPreservesOrderAndFlushesAtTerminalBoundaries(t *testing.T) {
	sink := &batchTestSink{}
	emitter := NewBatcher(sink)
	emitter.Emit(EventTypeDelta, DeltaEvent{Delta: "first", RequestID: "r"})
	emitter.Emit(EventTypeDelta, DeltaEvent{Delta: " next", RequestID: "r"})
	emitter.Emit(EventTypeDelta, DeltaEvent{Delta: "😀", RequestID: "r"})
	emitter.Emit(EventTypeReasoningDelta, DeltaEvent{Delta: "thinking", RequestID: "r"})
	emitter.Emit("receipt", "receipt")
	emitter.Close()
	emitter.Close()
	if strings.Join(sink.types, ",") != strings.Join([]string{EventTypeDelta, EventTypeDelta, EventTypeReasoningDelta, "receipt"}, ",") {
		t.Fatalf("incorrect event order: %v", sink.types)
	}
	if sink.values[1].(DeltaEvent).Delta != " next😀" {
		t.Fatal("merged text differs")
	}
}

func TestBatchedStreamEmitsFirstTextImmediatelyAndFlushesPausedSource(t *testing.T) {
	sink := &batchTestSink{signal: make(chan struct{}, 8)}
	emitter := NewBatcher(sink)
	defer emitter.Close()
	emitter.Emit(EventTypeDelta, DeltaEvent{Delta: "a", RequestID: "r"})
	select {
	case <-sink.signal:
	default:
		t.Fatal("first token was delayed")
	}
	emitter.Emit(EventTypeDelta, DeltaEvent{Delta: "b", RequestID: "r"})
	select {
	case <-sink.signal:
	case <-time.After(time.Second):
		t.Fatal("paused source did not flush")
	}
}

type blockedBatchSink struct {
	started chan struct{}
	release chan struct{}
	calls   int
}

func (sink *blockedBatchSink) Emit(_ string, _ any) {
	sink.calls++
	if sink.calls == 2 {
		close(sink.started)
		<-sink.release
	}
}

func TestBatchedStreamAppliesBackpressureWhenWriterBlocks(t *testing.T) {
	sink := &blockedBatchSink{started: make(chan struct{}), release: make(chan struct{})}
	emitter := NewBatcher(sink)
	emitter.Emit(EventTypeDelta, DeltaEvent{Delta: "first", RequestID: "r"})
	done := make(chan struct{})
	go func() {
		for i := 0; i < 10_000; i++ {
			emitter.Emit(EventTypeDelta, DeltaEvent{Delta: strings.Repeat("x", 128), RequestID: "r"})
		}
		emitter.Close()
		close(done)
	}()
	<-sink.started
	select {
	case <-done:
		t.Fatal("producer bypassed blocked writer")
	default:
	}
	close(sink.release)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("producer did not recover")
	}
}

type encodedBatchSink struct {
	encoder *json.Encoder
	bytes   int
	events  int
}

func (sink *encodedBatchSink) Emit(kind string, payload any) {
	if err := sink.encoder.Encode(struct {
		Type    string
		Payload any
	}{kind, payload}); err != nil {
		panic(err)
	}
	sink.bytes += len(payload.(DeltaEvent).Delta)
	sink.events++
}

func BenchmarkStreamEmitterMillionChunks(b *testing.B) {
	const chunks = 1_500_000
	text := strings.Repeat("generated chunk ", 8)
	for _, name := range []string{"direct", "batched", "typed"} {
		batched := name != "direct"

		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(chunks * len(text)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sink := &encodedBatchSink{encoder: json.NewEncoder(io.Discard)}
				var emitter EventEmitter = sink
				var buffered *Batcher
				if batched {
					buffered = NewBatcher(sink)
					emitter = buffered
				}
				for j := 0; j < chunks; j++ {
					d := DeltaEvent{Delta: text, RequestID: "bench"}
					if name == "typed" {
						buffered.EmitDelta(EventTypeDelta, d)
					} else {
						emitter.Emit(EventTypeDelta, d)
					}
				}
				if buffered != nil {
					buffered.Close()
				}
				if sink.bytes != chunks*len(text) {
					b.Fatal("byte mismatch")
				}
				b.ReportMetric(float64(sink.events), "events/run")
			}
		})
	}
}
