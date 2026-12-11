package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFileDefaultsAndEnvironmentOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	contents := "provider_id = 'openai'\nmodel_id = 'model-from-file'\nlog_level = 'debug'\n"
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}

	env := map[string]string{
		"CHAT_TUI_MODEL_ID": "model-from-env",
		"CHAT_TUI_DATA_DIR": filepath.Join(t.TempDir(), "data"),
	}
	cfg, err := LoadFile(path, func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProviderID != "openai" || cfg.ModelID != "model-from-env" || cfg.LogLevel != "debug" {
		t.Fatalf("unexpected config values: %+v", cfg)
	}
	if cfg.DataDir != env["CHAT_TUI_DATA_DIR"] {
		t.Fatalf("data directory = %q, want %q", cfg.DataDir, env["CHAT_TUI_DATA_DIR"])
	}
	if cfg.DatabasePath != filepath.Join(cfg.DataDir, "chat-tui.sqlite") {
		t.Fatalf("database path = %q", cfg.DatabasePath)
	}
}

func TestLoadFileMissingConfigUsesDefaults(t *testing.T) {
	cfg, err := LoadFile(filepath.Join(t.TempDir(), "missing.toml"), func(string) (string, bool) {
		return "", false
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProviderID != "openai" || cfg.DataDir == "" || cfg.DatabasePath == "" {
		t.Fatalf("missing config did not use defaults: %+v", cfg)
	}
}

func TestLoadFileRejectsMalformedTOML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("model_id = ["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path, func(string) (string, bool) { return "", false }); err == nil {
		t.Fatal("expected malformed TOML error")
	}
}

func TestConfigRejectsCredentialKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("api_key = 'should-not-be-here'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path, func(string) (string, bool) { return "", false }); err == nil {
		t.Fatal("expected unknown credential field to be rejected")
	}
}
