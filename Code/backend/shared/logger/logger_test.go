package logger

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	tests := map[string]slog.Level{
		"debug":       slog.LevelDebug,
		"DEBUG":       slog.LevelDebug,
		" info ":      slog.LevelInfo,
		"warn":        slog.LevelWarn,
		"warning":     slog.LevelWarn,
		"error":       slog.LevelError,
		"":            slog.LevelInfo,
		"not-a-level": slog.LevelInfo,
	}
	for input, want := range tests {
		if got := ParseLevel(input); got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestNewAppliesLevel(t *testing.T) {
	var buf bytes.Buffer
	log := New("info", &buf)

	log.Debug("hidden debug message")
	if buf.Len() != 0 {
		t.Fatalf("debug record should be filtered at info level, got %q", buf.String())
	}

	log.Info("visible message", "key", "value")
	out := buf.String()
	if !strings.Contains(out, "msg=\"visible message\"") {
		t.Errorf("log output missing message: %q", out)
	}
	if !strings.Contains(out, "key=value") {
		t.Errorf("log output missing attribute: %q", out)
	}
}

func TestNewAtDebugLevel(t *testing.T) {
	var buf bytes.Buffer
	New("debug", &buf).Debug("verbose")
	if !strings.Contains(buf.String(), "msg=verbose") {
		t.Errorf("debug record should be written, got %q", buf.String())
	}
}

func TestWithComponent(t *testing.T) {
	var buf bytes.Buffer
	log := WithComponent(New("info", &buf), "peer")
	log.Info("started")

	if out := buf.String(); !strings.Contains(out, "component=peer") {
		t.Errorf("log output missing component tag: %q", out)
	}
}
