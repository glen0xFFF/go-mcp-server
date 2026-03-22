package prompts

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/config"
	"mcp-server-go/logging"
	"mcp-server-go/prompts/summarize_text"
)

// RegisterMCP registers all server prompts in one place.
//
// To add a new prompt later:
// 1) create prompts/<prompt_name>/prompt.go with RegisterMCP(...)
// 2) import that package here
// 3) append its registration call below
func RegisterMCP(server *mcp.Server, _ config.Config, logger *logging.Logger) []string {
	registered := []string{
		summarize_text.RegisterMCP(server),
	}

	logger.Debug("prompts registered", "count", len(registered), "names", registered)
	return registered
}
