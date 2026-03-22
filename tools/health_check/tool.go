package health_check

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	apperrors "mcp-server-go/internal/errors"
	"mcp-server-go/internal/service"
)

type Input struct{}

type Output struct {
	Status       string `json:"status"`
	TimestampUTC string `json:"timestamp_utc"`
	ServerName   string `json:"server_name"`
	Version      string `json:"version"`
}

func RegisterMCP(server *mcp.Server, svc service.HealthService) string {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "health_check",
		Description: "Returns server health metadata.",
	}, apperrors.GuardTool(func(_ context.Context, _ *mcp.CallToolRequest, _ Input) (*mcp.CallToolResult, Output, error) {
		status := svc.Status()
		return nil, Output{
			Status:       status.Status,
			TimestampUTC: status.TimestampUTC,
			ServerName:   status.ServerName,
			Version:      status.Version,
		}, nil
	}))

	return "health_check"
}
