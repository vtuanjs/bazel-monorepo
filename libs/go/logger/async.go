package logger

import "io"

// asyncFileBuffer bounds how many log entries can queue before Write blocks.
// A full buffer applies backpressure (Write blocks) rather than dropping logs.
const asyncFileBuffer = 4096

// asyncMsg is either a log payload (data set) or a flush request (flush set).
type asyncMsg struct {
	data  []byte
	flush chan struct{}
}

// asyncWriter wraps an io.Writer with a background goroutine so callers don't
// block on the underlying (disk) write. Messages are processed FIFO, so a flush
// request observes all writes enqueued before it. Sync flushes; Close flushes,
// stops the goroutine, and closes the underlying writer if it is an io.Closer.
type asyncWriter struct {
	ch   chan asyncMsg
	done chan struct{}
	w    io.Writer
}

func newAsyncWriter(w io.Writer) *asyncWriter {
	a := &asyncWriter{
		ch:   make(chan asyncMsg, asyncFileBuffer),
		done: make(chan struct{}),
		w:    w,
	}
	go a.run()
	return a
}

func (a *asyncWriter) run() {
	defer close(a.done)
	for msg := range a.ch {
		if msg.flush != nil {
			close(msg.flush)
			continue
		}
		_, _ = a.w.Write(msg.data)
	}
}

// Write enqueues a copy of p (slog reuses its backing buffer after Write
// returns) and reports success immediately; the actual write happens async.
func (a *asyncWriter) Write(p []byte) (int, error) {
	b := make([]byte, len(p))
	copy(b, p)
	a.ch <- asyncMsg{data: b}
	return len(p), nil
}

// Sync blocks until every entry enqueued before this call has been written.
func (a *asyncWriter) Sync() error {
	flushed := make(chan struct{})
	a.ch <- asyncMsg{flush: flushed}
	<-flushed
	return nil
}

// Close drains pending entries, stops the goroutine, and closes the underlying
// writer if it supports it.
func (a *asyncWriter) Close() error {
	close(a.ch)
	<-a.done
	if c, ok := a.w.(io.Closer); ok {
		return c.Close()
	}
	return nil
}
