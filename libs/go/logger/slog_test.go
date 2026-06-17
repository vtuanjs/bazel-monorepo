package logger

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNew_writesFileWhenPersistEnabled(t *testing.T) {
	dir := t.TempDir()

	log := New(Options{PrintLevel: LevelInfo, FileLevel: LevelInfo, Persist: true, Dir: dir})
	log.Info(context.Background(), "hello", "k", "v")
	// File writes are async; flush before asserting.
	if err := log.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, defaultLogFile))
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("want log file to contain the entry")
	}
}

func TestNew_noFileWhenPersistDisabled(t *testing.T) {
	dir := t.TempDir()

	log := New(Options{PrintLevel: LevelInfo, FileLevel: LevelInfo, Persist: false, Dir: dir})
	log.Info(context.Background(), "hello")

	if _, err := os.Stat(filepath.Join(dir, defaultLogFile)); !os.IsNotExist(err) {
		t.Fatalf("want no log file when persistence disabled, stat err = %v", err)
	}
}

func TestNew_defaultDirWhenEmpty(t *testing.T) {
	// Run from a temp cwd so the default "logs" dir lands somewhere disposable.
	dir := t.TempDir()
	t.Chdir(dir)

	log := New(Options{PrintLevel: LevelInfo, FileLevel: LevelInfo, Persist: true, Dir: ""})
	log.Info(context.Background(), "hello")
	if err := log.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, defaultLogDir, defaultLogFile)); err != nil {
		t.Fatalf("want default-dir log file, stat err = %v", err)
	}
}

func TestNew_independentPrintAndFileLevels(t *testing.T) {
	dir := t.TempDir()

	// Print at WARN, save at INFO: an INFO entry must reach the file but not stdout.
	log := New(Options{PrintLevel: LevelWarn, FileLevel: LevelInfo, Persist: true, Dir: dir})
	log.Info(context.Background(), "info-entry")
	log.Warn(context.Background(), "warn-entry")
	if err := log.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, defaultLogFile))
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), "info-entry") {
		t.Fatal("want INFO entry in file (FileLevel=INFO)")
	}
	if !strings.Contains(string(data), "warn-entry") {
		t.Fatal("want WARN entry in file")
	}
}

func TestParseLevel(t *testing.T) {
	cases := map[string]Level{
		"debug":   LevelDebug,
		"INFO":    LevelInfo,
		" warn ":  LevelWarn,
		"WARNING": LevelWarn,
		"error":   LevelError,
	}
	for in, want := range cases {
		if got := ParseLevel(in, LevelInfo); got != want {
			t.Errorf("ParseLevel(%q) = %d, want %d", in, got, want)
		}
	}
	if got := ParseLevel("nonsense", LevelError); got != LevelError {
		t.Errorf("ParseLevel(unknown) = %d, want default LevelError(%d)", got, LevelError)
	}
}
