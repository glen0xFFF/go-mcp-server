package service

import (
	"strings"

	apperrors "mcp-server-go/internal/errors"
)

type CalculatorService struct{}

func NewCalculatorService() CalculatorService {
	return CalculatorService{}
}

func (s CalculatorService) Compute(a, b float64, operation string) (float64, error) {
	switch strings.ToLower(strings.TrimSpace(operation)) {
	case "add":
		return a + b, nil
	case "subtract":
		return a - b, nil
	case "multiply":
		return a * b, nil
	case "divide":
		if b == 0 {
			return 0, apperrors.DivisionByZero()
		}
		return a / b, nil
	default:
		return 0, apperrors.InvalidInput("unsupported operation")
	}
}
