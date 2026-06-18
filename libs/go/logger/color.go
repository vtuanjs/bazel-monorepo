package logger

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ANSI colour codes for the level label. Everything else is printed uncoloured
// so the line stays readable when copied out of a terminal.
const (
	ansiReset = "\033[0m"
	ansiGray  = "\033[90m"
	ansiGreen = "\033[32m"
	ansiYello = "\033[33m"
	ansiRed   = "\033[31m"
)

func levelColor(l slog.Level) string {
	switch {
	case l < slog.LevelInfo:
		return ansiGray
	case l < slog.LevelWarn:
		return ansiGreen
	case l < slog.LevelError:
		return ansiYello
	default:
		return ansiRed
	}
}

// colorHandler is a human-readable, ANSI-coloured slog.Handler for interactive
// terminals: "<time> <LEVEL> <message> key=value …". It is intentionally simple
// — for machine-parsed output use the JSON handler instead. Concurrent writes
// are serialised through mu so lines don't interleave.
type colorHandler struct {
	mu    *sync.Mutex
	w     io.Writer
	level slog.Leveler
	// group is the dotted prefix applied to attribute keys (from WithGroup);
	// attrs are the pre-bound attributes accumulated via WithAttrs.
	group string
	attrs []slog.Attr
}

func newColorHandler(w io.Writer, level slog.Leveler) *colorHandler {
	return &colorHandler{mu: &sync.Mutex{}, w: w, level: level}
}

func (h *colorHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *colorHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(ansiGray)
	b.WriteString(r.Time.Format(time.RFC3339))
	b.WriteString(ansiReset)
	b.WriteByte(' ')
	b.WriteString(levelColor(r.Level))
	b.WriteString(r.Level.String())
	b.WriteString(ansiReset)
	b.WriteByte(' ')
	b.WriteString(r.Message)

	for _, a := range h.attrs {
		h.appendAttr(&b, h.group, a)
	}
	r.Attrs(func(a slog.Attr) bool {
		h.appendAttr(&b, h.group, a)
		return true
	})
	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

// appendAttr writes " key=value", prefixing nested-group attrs with "group.".
func (h *colorHandler) appendAttr(b *strings.Builder, group string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		prefix := group
		if a.Key != "" {
			prefix = joinKey(group, a.Key)
		}
		for _, ga := range a.Value.Group() {
			h.appendAttr(b, prefix, ga)
		}
		return
	}
	b.WriteByte(' ')
	b.WriteString(joinKey(group, a.Key))
	b.WriteByte('=')
	// Byte slices (e.g. json.RawMessage payloads) are their own text — print it
	// verbatim instead of Go's "[123 34 …]" default or base64. Everything else
	// goes through quoteIfNeeded.
	if s, ok := byteSliceString(a.Value); ok {
		b.WriteString(s)
		return
	}
	b.WriteString(quoteIfNeeded(a.Value.String()))
}

// byteSliceString returns the string form of a byte-slice value (raw []byte or
// json.RawMessage), and false for everything else. A type switch keeps it off
// the reflection path on the logging hot loop.
func byteSliceString(v slog.Value) (string, bool) {
	if v.Kind() != slog.KindAny {
		return "", false
	}
	switch b := v.Any().(type) {
	case json.RawMessage:
		return string(b), true
	case []byte:
		return string(b), true
	default:
		return "", false
	}
}

func joinKey(group, key string) string {
	if group == "" {
		return key
	}
	return group + "." + key
}

// quoteIfNeeded quotes values containing spaces or '=' so the key=value framing
// stays unambiguous; other values are written as-is.
func quoteIfNeeded(s string) string {
	if strings.ContainsAny(s, " =\"") {
		return strconv.Quote(s)
	}
	return s
}

func (h *colorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	nh := h.clone()
	for _, a := range attrs {
		// Bind group prefix at capture time so it survives later WithGroup calls.
		a.Key = joinKey(h.group, a.Key)
		nh.attrs = append(nh.attrs, a)
	}
	return nh
}

func (h *colorHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	nh := h.clone()
	nh.group = joinKey(h.group, name)
	return nh
}

func (h *colorHandler) clone() *colorHandler {
	return &colorHandler{
		mu:    h.mu,
		w:     h.w,
		level: h.level,
		group: h.group,
		attrs: append([]slog.Attr(nil), h.attrs...),
	}
}
