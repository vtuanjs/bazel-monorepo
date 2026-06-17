package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	defaultLogDir      = "logs"
	defaultLogFile     = "app.log"
	defaultMaxSizeMB   = 100
	defaultMaxBackups  = 7
	defaultMaxAgeDays  = 30
	defaultCompressOld = true
)

type slogLogger struct {
	l *slog.Logger
	// sync flushes the async file buffer; nil when there is no file writer.
	sync func() error
}

// New returns a Logger backed by slog writing JSON to stdout. When persist is
// true it additionally writes to a size-rotated file under dir (default "logs"
// when empty), so logs survive process restarts. The caller injects persist/dir
// (e.g. from LOG_PERSISTENCE / LOG_DIR env vars).
//
// File setup never fails the caller: if the directory can't be created it logs
// a warning (through this same logger) and falls back to stdout-only.
func New(level Level, persist bool, dir string) Logger {
	opts := &slog.HandlerOptions{Level: slog.Level(level)}
	newLogger := func(w io.Writer) *slogLogger {
		return &slogLogger{l: slog.New(slog.NewJSONHandler(w, opts))}
	}

	stdoutLogger := newLogger(os.Stdout)
	if !persist {
		return stdoutLogger
	}

	if dir == "" {
		dir = defaultLogDir
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		stdoutLogger.Warn(context.Background(),
			"logger: cannot create log dir, falling back to stdout", "dir", dir, "error", err)
		return stdoutLogger
	}

	rotating := &lumberjack.Logger{
		Filename:   filepath.Join(dir, defaultLogFile),
		MaxSize:    defaultMaxSizeMB,
		MaxBackups: defaultMaxBackups,
		MaxAge:     defaultMaxAgeDays,
		Compress:   defaultCompressOld,
	}
	// Buffer file writes off the hot path; stdout stays synchronous so output
	// is still immediate. Sync flushes the buffer on shutdown / Fatal.
	asyncFile := newAsyncWriter(rotating)
	l := newLogger(io.MultiWriter(os.Stdout, asyncFile))
	l.sync = asyncFile.Sync
	return l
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
	_ = s.Sync()
	os.Exit(1)
}

// Sync flushes any buffered (async) file writes. It is a no-op when file
// persistence is disabled.
func (s *slogLogger) Sync() error {
	if s.sync == nil {
		return nil
	}
	return s.sync()
}
