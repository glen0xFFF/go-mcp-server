package echo

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	apperrors "mcp-server-go/internal/errors"
	"mcp-server-go/internal/service"
	"mcp-server-go/internal/validation"
)

type Input struct {
	Text string `json:"text" jsonschema:"text to echo"`
}

type Output struct {
	Text   string `json:"text"`
	Length int    `json:"length"`
}

func RegisterMCP(server *mcp.Server, svc service.EchoService) string {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "echo",
		Description: "Echoes input text and returns length.",
	}, apperrors.GuardTool(func(_ context.Context, _ *mcp.CallToolRequest, input Input) (*mcp.CallToolResult, Output, error) {
		text, err := validation.RequiredString("text", input.Text)
		if err != nil {
			return nil, Output{}, err
		}
		value := svc.Echo(text)
		return nil, Output{Text: value, Length: len([]rune(value))}, nil
	}))

	return "echo"
}
