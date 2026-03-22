package domain

import "context"

type ToolHandler func(ctx context.Context, input map[string]any) (map[string]any, error)

type Tool struct {
	Name        string
	Description string
	Handler     ToolHandler
}
