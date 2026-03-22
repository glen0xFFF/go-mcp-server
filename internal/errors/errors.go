package apperrors

import (
	"context"
	stderrs "errors"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Code string

const (
	CodeInvalidInput     Code = "INVALID_INPUT"
	CodeMissingParameter Code = "MISSING_PARAMETER"
	CodeDivisionByZero   Code = "DIVISION_BY_ZERO"
	CodeInternal         Code = "INTERNAL_ERROR"
)

type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code Code, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func InvalidInput(message string) error {
	return New(CodeInvalidInput, message, nil)
}

func MissingParameter(param string) error {
	return New(CodeMissingParameter, fmt.Sprintf("missing required parameter: %s", param), nil)
}

func DivisionByZero() error {
	return New(CodeDivisionByZero, "division by zero", nil)
}

func Internal(err error) error {
	return New(CodeInternal, "unexpected server error", err)
}

func Normalize(err error) error {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if stderrs.As(err, &appErr) {
		return appErr
	}
	return Internal(err)
}

func GuardTool[In, Out any](handler mcp.ToolHandlerFor[In, Out]) mcp.ToolHandlerFor[In, Out] {
	return func(ctx context.Context, req *mcp.CallToolRequest, input In) (result *mcp.CallToolResult, output Out, err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = Internal(fmt.Errorf("panic: %v", recovered))
				return
			}
			err = Normalize(err)
		}()

		return handler(ctx, req, input)
	}
}
