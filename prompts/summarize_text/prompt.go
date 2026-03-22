package summarize_text

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func RegisterMCP(server *mcp.Server) string {
	prompt := &mcp.Prompt{
		Name:        "summarize_text",
		Description: "Generate a reusable prompt for summarizing text clearly.",
		Arguments: []*mcp.PromptArgument{
			{Name: "text", Description: "Input text to summarize", Required: true},
		},
	}

	server.AddPrompt(prompt, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		text := req.Params.Arguments["text"]
		if text == "" {
			text = "(no text provided)"
		}

		return &mcp.GetPromptResult{
			Description: "Prompt template for clear summarization",
			Messages: []*mcp.PromptMessage{
				{
					Role: "user",
					Content: &mcp.TextContent{
						Text: "Summarize the following text clearly and concisely:\n\n" + text,
					},
				},
			},
		}, nil
	})

	return prompt.Name
}
