// Package logger defines a context-aware structured logging interface.
// Implementations should extract trace/request metadata from ctx automatically.
//
//go:generate mockgen -source=$GOFILE -destination=./mock/$GOFILE -package=mock
package logger

import (
	"context"
	"strings"
)

// Level controls the minimum severity an implementation will emit.
type Level int

const (
	LevelDebug Level = -4
	LevelInfo  Level = 0
	LevelWarn  Level = 4
	LevelError Level = 8
)

// ParseLevel maps a level name (case-insensitive: DEBUG/INFO/WARN/ERROR) to a
// Level, returning def for an empty or unrecognised value. Use it to read a
// level from an env var with a sensible fallback.
func ParseLevel(s string, def Level) Level {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBUG":
		return LevelDebug
	case "INFO":
		return LevelInfo
	case "WARN", "WARNING":
		return LevelWarn
	case "ERROR":
		return LevelError
	default:
		return def
	}
}

// Logger is a structured, levelled logger. Implementations are expected to
// extract trace/request metadata from ctx (e.g. request-id, trace-id) and
// attach them to every log entry automatically.
//
// data is a variadic key–value list: pass pairs of (key string, value any).
// Odd-length lists are implementation-defined (typically a synthetic "!BADKEY" entry).
type Logger interface {
	Debug(ctx context.Context, msg string, data ...any)
	Info(ctx context.Context, msg string, data ...any)
	Warn(ctx context.Context, msg string, data ...any)
	Error(ctx context.Context, msg string, err error)
	Fatal(ctx context.Context, msg string, err error)
	// Sync flushes any buffered log entries (e.g. the async file buffer).
	// Call it before the process exits; it is a no-op for unbuffered loggers.
	Sync() error
}

type noopLogger struct{}

// Noop returns a Logger that silently discards every entry. Use in tests.
func Noop() Logger { return noopLogger{} }

func (noopLogger) Debug(_ context.Context, _ string, _ ...any) {}
func (noopLogger) Info(_ context.Context, _ string, _ ...any)  {}
func (noopLogger) Warn(_ context.Context, _ string, _ ...any)  {}
func (noopLogger) Error(_ context.Context, _ string, _ error)  {}
func (noopLogger) Fatal(_ context.Context, _ string, _ error)  {}
func (noopLogger) Sync() error                                 { return nil }
