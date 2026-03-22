package server_time

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	apperrors "mcp-server-go/internal/errors"
	"mcp-server-go/internal/service"
)

type Input struct{}

type Output struct {
	UTC  string `json:"utc"`
	Unix int64  `json:"unix"`
}

func RegisterMCP(server *mcp.Server, svc service.TimeService) string {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "server_time",
		Description: "Returns current server UTC time and unix timestamp.",
	}, apperrors.GuardTool(func(_ context.Context, _ *mcp.CallToolRequest, _ Input) (*mcp.CallToolResult, Output, error) {
		info := svc.CurrentUTC()
		return nil, Output{UTC: info.UTC, Unix: info.Unix}, nil
	}))

	return "server_time"
}
