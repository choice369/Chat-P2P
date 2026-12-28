package bootstrap

import (
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/choice369/Chat-P2P/backend/shared/config"
	apperrors "github.com/choice369/Chat-P2P/backend/shared/errors"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		config.EnvConfig,
		config.EnvListenPort,
		config.EnvDiscoveryPort,
		config.EnvDataDir,
		config.EnvLogLevel,
		config.EnvBootstrapPeers,
		config.EnvAutoAcceptFiles,
	} {
		t.Setenv(key, "")
	}
}

func TestNew(t *testing.T) {
	clearEnv(t)
	t.Setenv(config.EnvLogLevel, "debug")

	deps, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if deps.Config == nil || deps.Logger == nil || deps.Events == nil {
		t.Fatalf("New() returned incomplete dependencies: %#v", deps)
	}
	if deps.Config.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", deps.Config.LogLevel)
	}
}

func TestNewInvalidConfig(t *testing.T) {
	clearEnv(t)
	t.Setenv(config.EnvLogLevel, "trace")

	_, err := New()
	if err == nil {
		t.Fatal("New() should fail for invalid configuration")
	}
	if !apperrors.Is(err, apperrors.CodeInvalidInput) {
		t.Fatalf("error code = %q, want %q", apperrors.CodeOf(err), apperrors.CodeInvalidInput)
	}
}

func TestRunValidatesInput(t *testing.T) {
	assets := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}

	t.Run("nil app", func(t *testing.T) {
		err := Run(nil, RunOptions{Assets: fs.FS(assets)})
		if !apperrors.Is(err, apperrors.CodeInvalidInput) {
			t.Fatalf("err = %v, want INVALID_INPUT", err)
		}
	})

	t.Run("nil assets", func(t *testing.T) {
		err := Run(struct{}{}, RunOptions{})
		if !apperrors.Is(err, apperrors.CodeInvalidInput) {
			t.Fatalf("err = %v, want INVALID_INPUT", err)
		}
	})
}
