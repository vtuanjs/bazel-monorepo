package logger

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestNew_writesFileWhenPersistEnabled(t *testing.T) {
	dir := t.TempDir()

	log := New(LevelInfo, true, dir)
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

	log := New(LevelInfo, false, dir)
	log.Info(context.Background(), "hello")

	if _, err := os.Stat(filepath.Join(dir, defaultLogFile)); !os.IsNotExist(err) {
		t.Fatalf("want no log file when persistence disabled, stat err = %v", err)
	}
}

func TestNew_defaultDirWhenEmpty(t *testing.T) {
	// Run from a temp cwd so the default "logs" dir lands somewhere disposable.
	dir := t.TempDir()
	t.Chdir(dir)

	log := New(LevelInfo, true, "")
	log.Info(context.Background(), "hello")
	if err := log.Sync(); err != nil {
		t.Fatalf("sync: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, defaultLogDir, defaultLogFile)); err != nil {
		t.Fatalf("want default-dir log file, stat err = %v", err)
	}
}
