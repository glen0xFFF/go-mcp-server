package stdio

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/internal/app"
	"mcp-server-go/logging"
)

type Transport struct {
	logger *logging.Logger
}

func New(logger *logging.Logger) *Transport {
	return &Transport{logger: logger}
}

func (t *Transport) Start(ctx context.Context, application *app.App) error {
	t.logger.Info(
		"starting MCP server over stdio",
		"server", application.Config.ServerName,
		"version", application.Config.Version,
	)

	err := application.Server.Run(ctx, &mcp.StdioTransport{})
	t.logger.Info("shutting down MCP server")
	return err
}
