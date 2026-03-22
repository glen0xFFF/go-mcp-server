package calculator

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	apperrors "mcp-server-go/internal/errors"
	"mcp-server-go/internal/service"
	"mcp-server-go/internal/validation"
)

type Input struct {
	A         float64 `json:"a" jsonschema:"first number"`
	B         float64 `json:"b" jsonschema:"second number"`
	Operation string  `json:"operation" jsonschema:"one of: add, subtract, multiply, divide"`
}

type Output struct {
	Result float64 `json:"result"`
}

func RegisterMCP(server *mcp.Server, svc service.CalculatorService) string {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "calculator",
		Description: "Performs add/subtract/multiply/divide.",
	}, apperrors.GuardTool(func(_ context.Context, _ *mcp.CallToolRequest, input Input) (*mcp.CallToolResult, Output, error) {
		a, b, op, err := validateInput(input)
		if err != nil {
			return nil, Output{}, err
		}

		result, err := svc.Compute(a, b, op)
		if err != nil {
			return nil, Output{}, err
		}

		return nil, Output{Result: result}, nil
	}))

	return "calculator"
}

func validateInput(input Input) (a, b float64, operation string, err error) {
	a, err = validation.NumberInRange("a", input.A, -1e12, 1e12)
	if err != nil {
		return 0, 0, "", err
	}

	b, err = validation.NumberInRange("b", input.B, -1e12, 1e12)
	if err != nil {
		return 0, 0, "", err
	}

	operation, err = validation.EnumString("operation", input.Operation, "add", "subtract", "multiply", "divide")
	if err != nil {
		return 0, 0, "", err
	}

	return a, b, operation, nil
}
