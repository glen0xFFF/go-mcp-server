package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	"mcp-server-go/config"
	"mcp-server-go/internal/app"
	"mcp-server-go/logging"
	"mcp-server-go/transport/stdio"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fallbackLogger := logging.New(config.DefaultLogLevel)
		fallbackLogger.Error("failed to load configuration", "error", err.Error())
		os.Exit(1)
	}

	logger := logging.New(cfg.LogLevel).With(
		"service", cfg.ServerName,
		"version", cfg.Version,
		"environment", cfg.Environment,
	)
	logger.Info("config loaded", "port", cfg.Port, "shutdown_timeout", cfg.ShutdownTimeout.String())

	application, err := app.New(cfg, logger)
	if err != nil {
		logger.Error("failed to initialize MCP server", "error", err.Error())
		os.Exit(1)
	}

	logger.Info(
		"MCP server initialized",
		"tools_count", len(application.RegisteredTools),
		"resources_count", len(application.RegisteredResources),
		"prompts_count", len(application.RegisteredPrompts),
	)
	logRegistrations(application, logger)

	transport := stdio.New(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- transport.Start(ctx, application)
	}()

	select {
	case runErr := <-errCh:
		handleRunResult(logger, runErr)
	case <-ctx.Done():
		logger.Warn("shutdown signal received", "signal", "interrupt/term")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()

		select {
		case runErr := <-errCh:
			handleRunResult(logger, runErr)
		case <-shutdownCtx.Done():
			logger.Error("forced shutdown after timeout", "timeout", cfg.ShutdownTimeout.String())
			os.Exit(1)
		}
	}
}

func handleRunResult(logger *logging.Logger, err error) {
	if err == nil || errors.Is(err, context.Canceled) {
		logger.Info("server stopped")
		return
	}
	logger.Error("server stopped with error", "error", err.Error())
	os.Exit(1)
}

func logRegistrations(application *app.App, logger *logging.Logger) {
	for _, name := range application.RegisteredTools {
		logger.Info("tool registered", "name", name)
	}

	for _, uri := range application.RegisteredResources {
		logger.Info("resource registered", "uri", uri)
	}

	for _, name := range application.RegisteredPrompts {
		logger.Info("prompt registered", "name", name)
	}
}
