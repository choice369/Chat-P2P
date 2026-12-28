package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		EnvConfig,
		EnvListenPort,
		EnvDiscoveryPort,
		EnvDataDir,
		EnvLogLevel,
		EnvBootstrapPeers,
		EnvAutoAcceptFiles,
	} {
		t.Setenv(key, "")
	}
}

func writeConfigFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}
	return path
}

func TestDefault(t *testing.T) {
	clearConfigEnv(t)
	cfg := Default()

	if cfg.ListenPort != DefaultListenPort {
		t.Errorf("ListenPort = %d, want %d", cfg.ListenPort, DefaultListenPort)
	}
	if cfg.DiscoveryPort != DefaultDiscoveryPort {
		t.Errorf("DiscoveryPort = %d, want %d", cfg.DiscoveryPort, DefaultDiscoveryPort)
	}
	if cfg.LogLevel != DefaultLogLevel {
		t.Errorf("LogLevel = %q, want %q", cfg.LogLevel, DefaultLogLevel)
	}
	if cfg.DataDir == "" || !strings.HasSuffix(cfg.DataDir, AppDirName) {
		t.Errorf("DataDir = %q, want suffix %q", cfg.DataDir, AppDirName)
	}
	if cfg.AutoAcceptFiles {
		t.Error("AutoAcceptFiles should default to false")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should be valid: %v", err)
	}
}

func TestLoadFile(t *testing.T) {
	clearConfigEnv(t)
	dataDir := filepath.Join(t.TempDir(), "data")
	path := writeConfigFile(t, fmt.Sprintf(`{
		"listenPort": 9100,
		"discoveryPort": 9199,
		"dataDir": %q,
		"logLevel": " DEBUG ",
		"bootstrapPeers": [" 10.0.0.2:9000 ", "", "peer.local:9001"],
		"autoAcceptFiles": true
	}`, dataDir))

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenPort != 9100 {
		t.Errorf("ListenPort = %d, want 9100", cfg.ListenPort)
	}
	if cfg.DiscoveryPort != 9199 {
		t.Errorf("DiscoveryPort = %d, want 9199", cfg.DiscoveryPort)
	}
	if cfg.DataDir != dataDir {
		t.Errorf("DataDir = %q, want %q", cfg.DataDir, dataDir)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", cfg.LogLevel)
	}
	if len(cfg.BootstrapPeers) != 2 || cfg.BootstrapPeers[0] != "10.0.0.2:9000" || cfg.BootstrapPeers[1] != "peer.local:9001" {
		t.Errorf("BootstrapPeers = %#v", cfg.BootstrapPeers)
	}
	if !cfg.AutoAcceptFiles {
		t.Error("AutoAcceptFiles = false, want true")
	}
}

func TestPartialFileKeepsDefaults(t *testing.T) {
	clearConfigEnv(t)
	path := writeConfigFile(t, `{"logLevel": "warn"}`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.LogLevel != "warn" {
		t.Errorf("LogLevel = %q, want warn", cfg.LogLevel)
	}
	if cfg.ListenPort != DefaultListenPort {
		t.Errorf("ListenPort = %d, want default %d", cfg.ListenPort, DefaultListenPort)
	}
	if cfg.DiscoveryPort != DefaultDiscoveryPort {
		t.Errorf("DiscoveryPort = %d, want default %d", cfg.DiscoveryPort, DefaultDiscoveryPort)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	clearConfigEnv(t)
	path := writeConfigFile(t, `{"listenPort": 9100, "logLevel": "warn", "bootstrapPeers": ["10.0.0.2:9000"]}`)
	t.Setenv(EnvConfig, path)
	t.Setenv(EnvListenPort, "9200")
	t.Setenv(EnvDiscoveryPort, "9299")
	t.Setenv(EnvDataDir, filepath.Join(t.TempDir(), "env-data"))
	t.Setenv(EnvLogLevel, "ERROR")
	t.Setenv(EnvBootstrapPeers, " 10.0.0.3:9000 , ,10.0.0.4:9000 ")
	t.Setenv(EnvAutoAcceptFiles, "true")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenPort != 9200 {
		t.Errorf("ListenPort = %d, want 9200", cfg.ListenPort)
	}
	if cfg.DiscoveryPort != 9299 {
		t.Errorf("DiscoveryPort = %d, want 9299", cfg.DiscoveryPort)
	}
	if cfg.LogLevel != "error" {
		t.Errorf("LogLevel = %q, want error", cfg.LogLevel)
	}
	if len(cfg.BootstrapPeers) != 2 || cfg.BootstrapPeers[0] != "10.0.0.3:9000" || cfg.BootstrapPeers[1] != "10.0.0.4:9000" {
		t.Errorf("BootstrapPeers = %#v", cfg.BootstrapPeers)
	}
	if !cfg.AutoAcceptFiles {
		t.Error("AutoAcceptFiles = false, want true")
	}
}

func TestLoadExplicitPathMissing(t *testing.T) {
	clearConfigEnv(t)
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("Load() should fail when an explicit config path does not exist")
	}
}

func TestLoadEnvConfigPathMissing(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv(EnvConfig, filepath.Join(t.TempDir(), "missing.json"))
	if _, err := Load(""); err == nil {
		t.Fatal("Load() should fail when CHAT_P2P_CONFIG points to a missing file")
	}
}

func TestLoadInvalidFileContent(t *testing.T) {
	clearConfigEnv(t)
	cases := map[string]string{
		"invalid json": `{"listenPort": `,
		"empty file":   "   \n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			path := writeConfigFile(t, content)
			if _, err := Load(path); err == nil {
				t.Fatal("Load() should fail")
			}
		})
	}
}

func TestLoadInvalidEnvValues(t *testing.T) {
	t.Run("listen port", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv(EnvListenPort, "abc")
		if _, err := Load(""); err == nil {
			t.Fatal("Load() should fail for non-numeric port")
		}
	})
	t.Run("discovery port", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv(EnvDiscoveryPort, "70000")
		if _, err := Load(""); err == nil {
			t.Fatal("Load() should fail for out-of-range port")
		}
	})
	t.Run("auto accept files", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv(EnvAutoAcceptFiles, "maybe")
		if _, err := Load(""); err == nil {
			t.Fatal("Load() should fail for invalid boolean")
		}
	})
}

func TestValidate(t *testing.T) {
	valid := func() *Config {
		return &Config{
			ListenPort:      9000,
			DiscoveryPort:   9999,
			DataDir:         "/tmp/chat-p2p",
			LogLevel:        "info",
			BootstrapPeers:  []string{"10.0.0.2:9000", "peer.local:9001", "[::1]:9002"},
			AutoAcceptFiles: false,
		}
	}
	if err := valid().Validate(); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{"listen port zero", func(c *Config) { c.ListenPort = 0 }},
		{"listen port too high", func(c *Config) { c.ListenPort = 65536 }},
		{"discovery port negative", func(c *Config) { c.DiscoveryPort = -1 }},
		{"empty data dir", func(c *Config) { c.DataDir = "  " }},
		{"unknown log level", func(c *Config) { c.LogLevel = "trace" }},
		{"peer without port", func(c *Config) { c.BootstrapPeers = []string{"10.0.0.2"} }},
		{"peer empty host", func(c *Config) { c.BootstrapPeers = []string{":9000"} }},
		{"peer bad port", func(c *Config) { c.BootstrapPeers = []string{"10.0.0.2:abc"} }},
		{"peer port out of range", func(c *Config) { c.BootstrapPeers = []string{"10.0.0.2:70000"} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := valid()
			tt.mutate(cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("Validate() should fail")
			}
		})
	}
}
