package services_test

import (
	"errors"
	"testing"
	"time"

	"mcp-server-go/config"
	apperrors "mcp-server-go/internal/errors"
	"mcp-server-go/internal/service"
)

type fixedClock struct {
	t time.Time
}

func (f fixedClock) Now() time.Time { return f.t }

func TestGreetService_BuildGreeting(t *testing.T) {
	t.Parallel()

	svc := service.NewGreetService()

	if got := svc.BuildGreeting("Alice"); got != "Hello, Alice!" {
		t.Fatalf("unexpected greeting: %q", got)
	}

	if got := svc.BuildGreeting(""); got != "Hello, world!" {
		t.Fatalf("unexpected default greeting: %q", got)
	}
}

func TestHealthService_Status(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		ServerName:  "test-server",
		Version:     "1.2.3",
		Environment: "test",
	}
	clock := fixedClock{t: time.Date(2026, 3, 22, 12, 0, 0, 0, time.UTC)}

	svc := service.NewHealthServiceWithClock(cfg, clock)
	status := svc.Status()

	if status.Status != "ok" {
		t.Fatalf("unexpected status: %q", status.Status)
	}
	if status.ServerName != cfg.ServerName {
		t.Fatalf("unexpected server name: %q", status.ServerName)
	}
	if status.Version != cfg.Version {
		t.Fatalf("unexpected version: %q", status.Version)
	}
	if status.TimestampUTC != "2026-03-22T12:00:00Z" {
		t.Fatalf("unexpected timestamp: %q", status.TimestampUTC)
	}
}

func TestCalculatorService_Compute_Valid(t *testing.T) {
	t.Parallel()

	svc := service.NewCalculatorService()

	tests := []struct {
		name string
		a, b float64
		op   string
		want float64
	}{
		{name: "add", a: 2, b: 3, op: "add", want: 5},
		{name: "subtract", a: 8, b: 3, op: "subtract", want: 5},
		{name: "multiply", a: 4, b: 3, op: "multiply", want: 12},
		{name: "divide", a: 10, b: 2, op: "divide", want: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Compute(tt.a, tt.b, tt.op)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("Compute(%v,%v,%q) = %v, want %v", tt.a, tt.b, tt.op, got, tt.want)
			}
		})
	}
}

func TestCalculatorService_Compute_Invalid(t *testing.T) {
	t.Parallel()

	svc := service.NewCalculatorService()

	_, err := svc.Compute(10, 0, "divide")
	if err == nil {
		t.Fatal("expected division by zero error")
	}
	assertAppErrorCode(t, err, apperrors.CodeDivisionByZero)

	_, err = svc.Compute(10, 5, "power")
	if err == nil {
		t.Fatal("expected invalid operation error")
	}
	assertAppErrorCode(t, err, apperrors.CodeInvalidInput)
}

func assertAppErrorCode(t *testing.T, err error, wantCode apperrors.Code) {
	t.Helper()
	var appErr *apperrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T (%v)", err, err)
	}
	if appErr.Code != wantCode {
		t.Fatalf("unexpected error code: got %s, want %s", appErr.Code, wantCode)
	}
}
