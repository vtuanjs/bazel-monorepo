package logger

import (
	"context"
	"log/slog"
	"os"
)

type slogLogger struct {
	l *slog.Logger
}

// New returns a Logger backed by slog writing JSON to stdout.
func New(level Level) Logger {
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.Level(level)})
	return &slogLogger{l: slog.New(h)}
}

// NewWithHandler returns a Logger backed by a custom slog.Handler.
// Use this to inject a handler in tests or for custom output formats.
func NewWithHandler(h slog.Handler) Logger {
	return &slogLogger{l: slog.New(h)}
}

func (s *slogLogger) Debug(ctx context.Context, msg string, data ...any) {
	s.l.DebugContext(ctx, msg, data...)
}

func (s *slogLogger) Info(ctx context.Context, msg string, data ...any) {
	s.l.InfoContext(ctx, msg, data...)
}

func (s *slogLogger) Warn(ctx context.Context, msg string, data ...any) {
	s.l.WarnContext(ctx, msg, data...)
}

func (s *slogLogger) Error(ctx context.Context, msg string, err error) {
	s.l.ErrorContext(ctx, msg, slog.Any("error", err))
}

func (s *slogLogger) Fatal(ctx context.Context, msg string, err error) {
	s.l.ErrorContext(ctx, msg, slog.Any("error", err))
	os.Exit(1)
}
