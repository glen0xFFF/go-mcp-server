package greet

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	apperrors "mcp-server-go/internal/errors"
	"mcp-server-go/internal/service"
)

type Input struct {
	Name string `json:"name" jsonschema:"name to greet"`
}

type Output struct {
	Message string `json:"message" jsonschema:"greeting message"`
}

func RegisterMCP(server *mcp.Server, svc service.GreetService) string {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "greet",
		Description: "Greets a user by name.",
	}, apperrors.GuardTool(func(_ context.Context, _ *mcp.CallToolRequest, input Input) (*mcp.CallToolResult, Output, error) {
		return nil, Output{Message: svc.BuildGreeting(input.Name)}, nil
	}))

	return "greet"
}
