package logger

import (
	"bytes"
	"sync"
	"testing"
)

// syncBuffer is a concurrency-safe io.Writer for asserting async output.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestAsyncWriter_flushesAllWrites(t *testing.T) {
	var dst syncBuffer
	a := newAsyncWriter(&dst)

	for range 100 {
		if _, err := a.Write([]byte("x")); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	if err := a.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	if got := len(dst.String()); got != 100 {
		t.Fatalf("got %d bytes, want 100", got)
	}
}

func TestAsyncWriter_closeDrainsAndClosesUnderlying(t *testing.T) {
	closed := false
	a := newAsyncWriter(writerCloser{w: &syncBuffer{}, onClose: func() { closed = true }})

	if _, err := a.Write([]byte("data")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := a.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	if !closed {
		t.Fatal("want underlying writer closed")
	}
}

type writerCloser struct {
	w       *syncBuffer
	onClose func()
}

func (c writerCloser) Write(p []byte) (int, error) { return c.w.Write(p) }
func (c writerCloser) Close() error                { c.onClose(); return nil }
