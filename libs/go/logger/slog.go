package logger

import (
	"context"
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

// Options configures New. PrintLevel gates stdout; FileLevel gates the rotating
// file (only when Persist is true) — so the console and the file can use
// independent thresholds (e.g. print WARN, save INFO).
type Options struct {
	PrintLevel Level
	FileLevel  Level
	// Persist, when true, also writes to a size-rotated file under Dir.
	Persist bool
	// Dir is the log directory (default "logs" when empty); used only when Persist.
	Dir string
	// Color, when true, prints human-readable ANSI-coloured stdout instead of
	// JSON — but only when stdout is an interactive terminal (so captured output
	// in Docker/k8s never gets escape codes). The rotating file stays JSON.
	Color bool
}

// New returns a Logger backed by slog writing JSON to stdout at opts.PrintLevel.
// When opts.Persist is true it additionally writes to a size-rotated file under
// opts.Dir at opts.FileLevel, so the file can capture more (or less) than the
// console. The caller injects these (e.g. from LOG_* env vars).
//
// File setup never fails the caller: if the directory can't be created it logs
// a warning (through this same logger) and falls back to stdout-only.
func New(opts Options) Logger {
	stdoutHandler := newStdoutHandler(opts)
	stdoutLogger := &slogLogger{l: slog.New(stdoutHandler)}
	if !opts.Persist {
		return stdoutLogger
	}

	dir := opts.Dir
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
	fileHandler := slog.NewJSONHandler(asyncFile, &slog.HandlerOptions{Level: slog.Level(opts.FileLevel)})
	// Fan out to both handlers so each entry is gated independently by its own
	// level before being written to that destination.
	return &slogLogger{
		l:    slog.New(fanoutHandler{handlers: []slog.Handler{stdoutHandler, fileHandler}}),
		sync: asyncFile.Sync,
	}
}

// newStdoutHandler builds the stdout handler: a coloured text handler when
// opts.Color is set and stdout is a terminal, otherwise the JSON handler.
func newStdoutHandler(opts Options) slog.Handler {
	level := slog.Level(opts.PrintLevel)
	if opts.Color && isTerminal(os.Stdout) {
		return newColorHandler(os.Stdout, level)
	}
	return slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
}

// isTerminal reports whether f is an interactive character device (a TTY).
// Uses the file mode so no external dependency is needed.
func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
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
