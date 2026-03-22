package server_info

import (
	"context"
	"encoding/json"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/config"
)

func RegisterMCP(server *mcp.Server, cfg config.Config) string {
	resource := &mcp.Resource{
		Name:        "server_info",
		URI:         "server://info",
		MIMEType:    "application/json",
		Description: "Server metadata and capabilities.",
	}

	server.AddResource(resource, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		payload, err := json.Marshal(map[string]any{
			"name":         cfg.ServerName,
			"version":      cfg.Version,
			"environment":  cfg.Environment,
			"capabilities": []string{"tools", "resources", "prompts"},
		})
		if err != nil {
			return nil, err
		}

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: "application/json",
					Text:     string(payload),
				},
			},
		}, nil
	})

	return resource.URI
}
