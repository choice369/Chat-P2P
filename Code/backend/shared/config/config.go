// Package config loads and validates the application configuration.
//
// Precedence (lowest to highest): built-in defaults, JSON config file,
// environment variables. The config file path can be passed explicitly, set
// with CHAT_P2P_CONFIG, or defaults to <DefaultDataDir()>/config.json.
package config

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// AppDirName is the application folder name inside the user config directory.
	AppDirName = "chat-p2p"

	DefaultListenPort    = 9000
	DefaultDiscoveryPort = 9999
	DefaultLogLevel      = "info"
)

// Environment variables recognized by Load.
const (
	EnvConfig          = "CHAT_P2P_CONFIG"
	EnvListenPort      = "CHAT_P2P_LISTEN_PORT"
	EnvDiscoveryPort   = "CHAT_P2P_DISCOVERY_PORT"
	EnvDataDir         = "CHAT_P2P_DATA_DIR"
	EnvLogLevel        = "CHAT_P2P_LOG_LEVEL"
	EnvBootstrapPeers  = "CHAT_P2P_BOOTSTRAP_PEERS"
	EnvAutoAcceptFiles = "CHAT_P2P_AUTO_ACCEPT_FILES"
)

// Config holds the runtime settings shared by all backend components.
type Config struct {
	ListenPort      int      `json:"listenPort"`
	DiscoveryPort   int      `json:"discoveryPort"`
	DataDir         string   `json:"dataDir"`
	LogLevel        string   `json:"logLevel"`
	BootstrapPeers  []string `json:"bootstrapPeers"`
	AutoAcceptFiles bool     `json:"autoAcceptFiles"`
}

// DefaultDataDir returns the default directory used to store application data.
func DefaultDataDir() string {
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil || home == "" {
			return AppDirName
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, AppDirName)
}

// Default returns a Config populated with built-in defaults.
func Default() *Config {
	return &Config{
		ListenPort:      DefaultListenPort,
		DiscoveryPort:   DefaultDiscoveryPort,
		DataDir:         DefaultDataDir(),
		LogLevel:        DefaultLogLevel,
		BootstrapPeers:  []string{},
		AutoAcceptFiles: false,
	}
}

// Load builds a Config from defaults, an optional JSON file and environment
// overrides, then validates it.
//
// When path is empty, CHAT_P2P_CONFIG is used if set; otherwise
// <DefaultDataDir()>/config.json is loaded when it exists.
func Load(path string) (*Config, error) {
	cfg := Default()

	configPath := strings.TrimSpace(path)
	explicit := configPath != ""
	if !explicit {
		configPath = strings.TrimSpace(os.Getenv(EnvConfig))
		explicit = configPath != ""
	}
	if !explicit {
		configPath = filepath.Join(DefaultDataDir(), "config.json")
	}

	if err := applyFile(cfg, configPath, explicit); err != nil {
		return nil, err
	}
	if err := applyEnv(cfg); err != nil {
		return nil, err
	}

	cfg.normalize()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func applyFile(cfg *Config, path string, explicit bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if stderrors.Is(err, os.ErrNotExist) && !explicit {
			return nil
		}
		return fmt.Errorf("config: read %s: %w", path, err)
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		return fmt.Errorf("config: %s is empty", path)
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("config: parse %s: %w", path, err)
	}
	return nil
}

func applyEnv(cfg *Config) error {
	if v := strings.TrimSpace(os.Getenv(EnvListenPort)); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("config: %s=%q is not a valid port: %w", EnvListenPort, v, err)
		}
		cfg.ListenPort = port
	}
	if v := strings.TrimSpace(os.Getenv(EnvDiscoveryPort)); v != "" {
		port, err := strconv.Atoi(v)
		if err != nil {
			return fmt.Errorf("config: %s=%q is not a valid port: %w", EnvDiscoveryPort, v, err)
		}
		cfg.DiscoveryPort = port
	}
	if v := strings.TrimSpace(os.Getenv(EnvDataDir)); v != "" {
		cfg.DataDir = v
	}
	if v := strings.TrimSpace(os.Getenv(EnvLogLevel)); v != "" {
		cfg.LogLevel = v
	}
	if v := strings.TrimSpace(os.Getenv(EnvBootstrapPeers)); v != "" {
		peers := make([]string, 0)
		for _, item := range strings.Split(v, ",") {
			if item = strings.TrimSpace(item); item != "" {
				peers = append(peers, item)
			}
		}
		cfg.BootstrapPeers = peers
	}
	if v := strings.TrimSpace(os.Getenv(EnvAutoAcceptFiles)); v != "" {
		enabled, err := strconv.ParseBool(v)
		if err != nil {
			return fmt.Errorf("config: %s=%q is not a valid boolean: %w", EnvAutoAcceptFiles, v, err)
		}
		cfg.AutoAcceptFiles = enabled
	}
	return nil
}

func (c *Config) normalize() {
	c.LogLevel = strings.ToLower(strings.TrimSpace(c.LogLevel))
	c.DataDir = strings.TrimSpace(c.DataDir)
	peers := make([]string, 0, len(c.BootstrapPeers))
	for _, peer := range c.BootstrapPeers {
		if peer = strings.TrimSpace(peer); peer != "" {
			peers = append(peers, peer)
		}
	}
	c.BootstrapPeers = peers
}

// Validate checks that all configuration values are within accepted bounds.
func (c *Config) Validate() error {
	if !validPort(c.ListenPort) {
		return fmt.Errorf("config: listenPort %d must be between 1 and 65535", c.ListenPort)
	}
	if !validPort(c.DiscoveryPort) {
		return fmt.Errorf("config: discoveryPort %d must be between 1 and 65535", c.DiscoveryPort)
	}
	if strings.TrimSpace(c.DataDir) == "" {
		return fmt.Errorf("config: dataDir must not be empty")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("config: logLevel %q must be one of debug, info, warn, error", c.LogLevel)
	}
	for _, peer := range c.BootstrapPeers {
		if err := validatePeerAddress(peer); err != nil {
			return fmt.Errorf("config: bootstrapPeers: %w", err)
		}
	}
	return nil
}

func validPort(port int) bool {
	return port >= 1 && port <= 65535
}

func validatePeerAddress(address string) error {
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return fmt.Errorf("invalid address %q (want host:port)", address)
	}
	if strings.TrimSpace(host) == "" {
		return fmt.Errorf("invalid address %q (missing host)", address)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || !validPort(port) {
		return fmt.Errorf("invalid address %q (invalid port)", address)
	}
	return nil
}
