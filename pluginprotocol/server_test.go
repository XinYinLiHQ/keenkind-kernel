package pluginprotocol

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"
)

type testPlugin struct {
	Implementation
	stopped chan error
}

func (p testPlugin) Call(ctx context.Context, _ ToolCallRequest, _ ProgressReporter) (ToolCallResult, error) {
	<-ctx.Done()
	p.stopped <- context.Cause(ctx)
	return ToolCallResult{}, ctx.Err()
}
func TestImmediateCancellation(t *testing.T) {
	p := testPlugin{stopped: make(chan error, 1)}
	input := `{"jsonrpc":"2.0","id":1,"method":"tool.call","params":{"toolCallId":"abc"}}
{"jsonrpc":"2.0","id":2,"method":"tool.cancel","params":{"toolCallId":"abc","reason":"stop"}}`
	if err := Serve(strings.NewReader(input), io.Discard, p); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-p.stopped:
		if err.Error() != "stop" {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel lost")
	}
}
func BenchmarkPluginDispatch(b *testing.B) {
	input := strings.Repeat(`{"jsonrpc":"2.0","id":1,"method":"tool.cancel","params":{"toolCallId":"abc"}}`+"\n", 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := Serve(strings.NewReader(input), io.Discard, testPlugin{}); err != nil {
			b.Fatal(err)
		}
	}
}
