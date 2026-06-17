package logger

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestColorHandler_writesColouredLevelAndAttrs(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newColorHandler(&buf, slog.LevelInfo))

	log.Info("hello", "k", "v")

	out := buf.String()
	if !strings.Contains(out, ansiGreen) || !strings.Contains(out, ansiReset) {
		t.Fatalf("want INFO coloured green, got %q", out)
	}
	if !strings.Contains(out, "hello") || !strings.Contains(out, "k=v") {
		t.Fatalf("want message and attr in output, got %q", out)
	}
}

func TestColorHandler_quotesValuesWithSpaces(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newColorHandler(&buf, slog.LevelInfo))

	log.Info("msg", "name", "a b")

	if !strings.Contains(buf.String(), `name="a b"`) {
		t.Fatalf("want spaced value quoted, got %q", buf.String())
	}
}

func TestColorHandler_prefixesGroupedKeys(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newColorHandler(&buf, slog.LevelInfo)).WithGroup("req").With("id", "7")

	log.Info("msg", "code", "200")

	out := buf.String()
	if !strings.Contains(out, "req.id=7") || !strings.Contains(out, "req.code=200") {
		t.Fatalf("want group-prefixed keys, got %q", out)
	}
}

func TestColorHandler_rendersByteSlicesAsText(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newColorHandler(&buf, slog.LevelInfo))

	log.Info("rpc", "input", json.RawMessage(`{"limit":20}`), "raw", []byte("hi"))

	out := buf.String()
	if !strings.Contains(out, `input={"limit":20}`) {
		t.Fatalf("want json.RawMessage printed as text, got %q", out)
	}
	if !strings.Contains(out, "raw=hi") {
		t.Fatalf("want []byte printed as text, got %q", out)
	}
}

func TestColorHandler_gatesBelowLevel(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(newColorHandler(&buf, slog.LevelWarn))

	log.Info("info-entry")   // below WARN
	log.Debug("debug-entry") // below WARN

	if buf.Len() != 0 {
		t.Fatalf("want nothing below WARN, got %q", buf.String())
	}
}
