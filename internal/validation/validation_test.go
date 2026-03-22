package validation

import (
	"errors"
	"testing"

	apperrors "mcp-server-go/internal/errors"
)

func TestRequiredString(t *testing.T) {
	value, err := RequiredString("name", "  Alice  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "Alice" {
		t.Fatalf("expected trimmed value 'Alice', got %q", value)
	}

	_, err = RequiredString("name", "   ")
	if err == nil {
		t.Fatal("expected missing parameter error")
	}
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperrors.CodeMissingParameter {
		t.Fatalf("expected missing parameter app error, got %v", err)
	}
}

func TestNumberInRange(t *testing.T) {
	if _, err := NumberInRange("a", 5, 0, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err := NumberInRange("a", 20, 0, 10)
	if err == nil {
		t.Fatal("expected range validation error")
	}
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != apperrors.CodeInvalidInput {
		t.Fatalf("expected invalid input app error, got %v", err)
	}
}

func TestEnumString(t *testing.T) {
	value, err := EnumString("operation", "  ADD  ", "add", "subtract")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if value != "add" {
		t.Fatalf("expected normalized 'add', got %q", value)
	}

	_, err = EnumString("operation", "", "add", "subtract")
	if err == nil {
		t.Fatal("expected missing parameter error")
	}

	_, err = EnumString("operation", "multiply", "add", "subtract")
	if err == nil {
		t.Fatal("expected invalid enum value error")
	}
}
