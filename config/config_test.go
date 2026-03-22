package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_UsesDefaultsWhenEnvMissing(t *testing.T) {
	t.Setenv(EnvServerName, "")
	t.Setenv(EnvVersion, "")
	t.Setenv(EnvEnvironment, "")
	t.Setenv(EnvLogLevel, "")
	t.Setenv(EnvPort, "")
	t.Setenv(EnvShutdownTimeout, "")
	t.Setenv(EnvFilePath, "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	defaults := Defaults()

	if cfg != defaults {
		t.Fatalf("expected defaults %+v, got %+v", defaults, cfg)
	}
}

func TestLoad_UsesEnvironmentValues(t *testing.T) {
	t.Setenv(EnvServerName, "acme-mcp")
	t.Setenv(EnvVersion, "1.2.3")
	t.Setenv(EnvEnvironment, "production")
	t.Setenv(EnvLogLevel, "debug")
	t.Setenv(EnvPort, "9000")
	t.Setenv(EnvShutdownTimeout, "15s")
	t.Setenv(EnvFilePath, "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.ServerName != "acme-mcp" {
		t.Fatalf("unexpected server name: %s", cfg.ServerName)
	}
	if cfg.Version != "1.2.3" {
		t.Fatalf("unexpected version: %s", cfg.Version)
	}
	if cfg.Environment != "production" {
		t.Fatalf("unexpected environment: %s", cfg.Environment)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("unexpected log level: %s", cfg.LogLevel)
	}
	if cfg.Port != 9000 {
		t.Fatalf("unexpected port: %d", cfg.Port)
	}
	if cfg.ShutdownTimeout.String() != "15s" {
		t.Fatalf("unexpected timeout: %s", cfg.ShutdownTimeout)
	}
}

func TestLoad_EnvFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "MCP_SERVER_NAME=from_env_file\nMCP_PORT=7777\nMCP_LOG_LEVEL=warn\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write env file: %v", err)
	}

	t.Setenv(EnvFilePath, path)
	t.Setenv(EnvServerName, "")
	t.Setenv(EnvPort, "")
	t.Setenv(EnvLogLevel, "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.ServerName != "from_env_file" {
		t.Fatalf("expected env-file server name, got %q", cfg.ServerName)
	}
	if cfg.Port != 7777 {
		t.Fatalf("expected env-file port, got %d", cfg.Port)
	}
	if cfg.LogLevel != "warn" {
		t.Fatalf("expected env-file log level, got %q", cfg.LogLevel)
	}
}
