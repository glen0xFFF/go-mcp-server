package app

import (
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/config"
	"mcp-server-go/logging"
	"mcp-server-go/prompts"
	"mcp-server-go/resources"
	"mcp-server-go/tools"
)

type App struct {
	Config              config.Config
	Logger              *logging.Logger
	Server              *mcp.Server
	RegisteredTools     []string
	RegisteredResources []string
	RegisteredPrompts   []string
}

func New(cfg config.Config, logger *logging.Logger) (*App, error) {
	if logger == nil {
		return nil, fmt.Errorf("logger is required")
	}

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    cfg.ServerName,
			Version: cfg.Version,
		},
		&mcp.ServerOptions{
			Instructions: fmt.Sprintf("%s MCP server (%s)", cfg.ServerName, cfg.Environment),
			Logger:       logger.Slog(),
		},
	)

	application := &App{
		Config: cfg,
		Logger: logger,
		Server: server,
	}

	application.RegisteredTools = tools.RegisterMCP(server, cfg, logger)
	application.RegisteredResources = resources.RegisterMCP(server, cfg, logger)
	application.RegisteredPrompts = prompts.RegisterMCP(server, cfg, logger)

	return application, nil
}
