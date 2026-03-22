package resources

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/config"
	"mcp-server-go/logging"
	"mcp-server-go/resources/server_info"
)

// RegisterMCP registers all server resources in one place.
//
// To add a new resource later:
// 1) create resources/<resource_name>/resource.go with RegisterMCP(...)
// 2) import that package here
// 3) append its registration call below
func RegisterMCP(server *mcp.Server, cfg config.Config, logger *logging.Logger) []string {
	registered := []string{
		server_info.RegisterMCP(server, cfg),
	}

	logger.Debug("resources registered", "count", len(registered), "uris", registered)
	return registered
}
