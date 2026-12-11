package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const applicationName = "chat-tui"

// Config contains non-secret application settings. Credentials deliberately do
// not belong in this structure or in TOML configuration.
type Config struct {
	ProviderID   string `toml:"provider_id"`
	ModelID      string `toml:"model_id"`
	DataDir      string `toml:"data_dir"`
	DatabasePath string `toml:"database_path"`
	LogLevel     string `toml:"log_level"`
}

// Default returns settings that work without a configuration file.
func Default() (Config, error) {
	dataDir, err := DefaultDataDir()
	if err != nil {
		return Config{}, err
	}

	return Config{
		ProviderID:   "openai",
		DataDir:      dataDir,
		DatabasePath: filepath.Join(dataDir, "chat-tui.sqlite"),
		LogLevel:     "info",
	}, nil
}

// Load reads optional TOML configuration and applies environment overrides.
func Load() (Config, error) {
	path := strings.TrimSpace(os.Getenv("CHAT_TUI_CONFIG"))
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return Config{}, err
		}
	}
	return LoadFile(path, os.LookupEnv)
}

// LoadFile loads settings from path. A missing file is treated as an empty
// configuration; lookupEnv is injectable to keep environment handling testable.
func LoadFile(path string, lookupEnv func(string) (string, bool)) (Config, error) {
	cfg, err := Default()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	cfg.DatabasePath = ""
	if err == nil {
		decoder := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields()
		if err := decoder.Decode(&cfg); err != nil {
			return Config{}, fmt.Errorf("parse config %q: %w", path, err)
		}
	}

	applyOverride := func(key string, target *string) {
		if value, ok := lookupEnv(key); ok && strings.TrimSpace(value) != "" {
			*target = strings.TrimSpace(value)
		}
	}
	applyOverride("CHAT_TUI_PROVIDER_ID", &cfg.ProviderID)
	applyOverride("CHAT_TUI_MODEL_ID", &cfg.ModelID)
	applyOverride("CHAT_TUI_DATA_DIR", &cfg.DataDir)
	applyOverride("CHAT_TUI_DATABASE_PATH", &cfg.DatabasePath)
	applyOverride("CHAT_TUI_LOG_LEVEL", &cfg.LogLevel)

	if cfg.DataDir == "" {
		return Config{}, errors.New("data_dir must not be empty")
	}
	if cfg.DatabasePath == "" {
		cfg.DatabasePath = filepath.Join(cfg.DataDir, "chat-tui.sqlite")
	}
	return cfg, nil
}

// DefaultConfigPath returns the platform configuration file path.
func DefaultConfigPath() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(root, applicationName, "config.toml"), nil
}

// DefaultDataDir follows macOS Application Support and Linux XDG data
// directory conventions.
func DefaultDataDir() (string, error) {
	if runtime.GOOS == "linux" {
		if root := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); root != "" {
			return filepath.Join(root, applicationName), nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("resolve user home directory: %w", err)
		}
		return filepath.Join(home, ".local", "share", applicationName), nil
	}

	root, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve application support directory: %w", err)
	}
	return filepath.Join(root, applicationName), nil
}

// EnsureDataDir creates the application's data directory with owner-only
// permissions on filesystems that honor POSIX modes.
func (c Config) EnsureDataDir() error {
	if err := os.MkdirAll(c.DataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory %q: %w", c.DataDir, err)
	}
	return nil
}
