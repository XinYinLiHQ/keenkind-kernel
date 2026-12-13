package rpc

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func BenchmarkRPCWrite(b *testing.B) {
	for _, size := range []int{128, 32768, 1048576} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			c := NewCodec(strings.NewReader(""), io.Discard)
			text := strings.Repeat("a", size)
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				c.Emit("chunk", text)
			}
		})
	}
}

func TestConcurrentFrames(t *testing.T) {
	var out bytes.Buffer
	c := NewCodec(strings.NewReader(""), &out)
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) { defer wg.Done(); c.Respond(id, "中文\n😀") }(i)
	}
	wg.Wait()
	seen := map[float64]bool{}
	for _, line := range bytes.Split(bytes.TrimSpace(out.Bytes()), []byte("\n")) {
		var r Response
		if json.Unmarshal(line, &r) != nil || r.Result != "中文\n😀" {
			t.Fatal("invalid frame")
		}
		seen[r.ID.(float64)] = true
	}
	if len(seen) != 100 {
		t.Fatal(len(seen))
	}
}
