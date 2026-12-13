package textpos

import (
	"bytes"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	text := []byte("中😀\n" + string(bytes.Repeat([]byte("x"), 513)))
	index := New(text)
	for i := range string(text) {
		if n, e := index.Offset(index.Position(i)); e != nil || n != i {
			t.Fatal(i, n, e)
		}
	}
	if _, err := index.Offset(Position{1, 3}); err == nil {
		t.Fatal("accepted half surrogate")
	}
	if got := index.Position(len(text)); got != (Position{2, 514}) {
		t.Fatal(got)
	}
}
func BenchmarkPositionLookup(b *testing.B) {
	text := bytes.Repeat([]byte("中文😀 a line\n"), 100000)
	index := New(text)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := index.Offset(index.Position(i % len(text))); err != nil {
			b.Fatal(err)
		}
	}
}
