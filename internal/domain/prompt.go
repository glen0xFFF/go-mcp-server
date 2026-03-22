package domain

import "context"

type PromptBuilder func(ctx context.Context, input map[string]any) (string, error)

type Prompt struct {
	Name        string
	Description string
	Build       PromptBuilder
}
