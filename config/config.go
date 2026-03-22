package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	EnvServerName      = "MCP_SERVER_NAME"
	EnvVersion         = "MCP_SERVER_VERSION"
	EnvEnvironment     = "MCP_ENV"
	EnvLogLevel        = "MCP_LOG_LEVEL"
	EnvPort            = "MCP_PORT"
	EnvFilePath        = "MCP_ENV_FILE"
	EnvShutdownTimeout = "MCP_SHUTDOWN_TIMEOUT"
)

const (
	DefaultServerName      = "go-mcp-server"
	DefaultVersion         = "0.1.0"
	DefaultEnvironment     = "development"
	DefaultLogLevel        = "info"
	DefaultPort            = 8080
	DefaultEnvFilePath     = ".env"
	DefaultShutdownTimeout = 10 * time.Second
)

type Config struct {
	ServerName      string
	Version         string
	Environment     string
	LogLevel        string
	Port            int
	ShutdownTimeout time.Duration
}

func Defaults() Config {
	return Config{
		ServerName:      DefaultServerName,
		Version:         DefaultVersion,
		Environment:     DefaultEnvironment,
		LogLevel:        DefaultLogLevel,
		Port:            DefaultPort,
		ShutdownTimeout: DefaultShutdownTimeout,
	}
}

func Load() (Config, error) {
	_ = loadDotEnvFile(getEnv(EnvFilePath, DefaultEnvFilePath))

	defaults := Defaults()
	cfg := Config{
		ServerName:      getEnv(EnvServerName, defaults.ServerName),
		Version:         getEnv(EnvVersion, defaults.Version),
		Environment:     strings.ToLower(getEnv(EnvEnvironment, defaults.Environment)),
		LogLevel:        strings.ToLower(getEnv(EnvLogLevel, defaults.LogLevel)),
		Port:            defaults.Port,
		ShutdownTimeout: defaults.ShutdownTimeout,
	}

	if portRaw := getEnv(EnvPort, strconv.Itoa(defaults.Port)); portRaw != "" {
		port, err := strconv.Atoi(portRaw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid %s value %q: %w", EnvPort, portRaw, err)
		}
		cfg.Port = port
	}

	if timeoutRaw := getEnv(EnvShutdownTimeout, defaults.ShutdownTimeout.String()); timeoutRaw != "" {
		timeout, err := time.ParseDuration(timeoutRaw)
		if err != nil {
			return Config{}, fmt.Errorf("invalid %s value %q: %w", EnvShutdownTimeout, timeoutRaw, err)
		}
		cfg.ShutdownTimeout = timeout
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.ServerName) == "" {
		return fmt.Errorf("%s must not be empty", EnvServerName)
	}
	if strings.TrimSpace(c.Version) == "" {
		return fmt.Errorf("%s must not be empty", EnvVersion)
	}
	if !isAllowed(c.Environment, "development", "staging", "production", "test") {
		return fmt.Errorf("%s must be one of: development, staging, production, test", EnvEnvironment)
	}
	if !isAllowed(c.LogLevel, "debug", "info", "warn", "error") {
		return fmt.Errorf("%s must be one of: debug, info, warn, error", EnvLogLevel)
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("%s must be between 1 and 65535", EnvPort)
	}
	if c.ShutdownTimeout <= 0 {
		return fmt.Errorf("%s must be greater than 0", EnvShutdownTimeout)
	}
	return nil
}

func isAllowed(value string, allowed ...string) bool {
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}
