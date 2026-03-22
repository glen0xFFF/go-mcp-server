package tools_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/config"
	"mcp-server-go/internal/app"
	"mcp-server-go/logging"
)

func TestGreetTool_ValidAndInvalid(t *testing.T) {
	t.Parallel()

	session := newClientSession(t)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "greet",
		Arguments: map[string]any{"name": "Alice"},
	})
	if err != nil {
		t.Fatalf("CallTool(greet) unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool(greet) returned tool error: %s", contentText(res))
	}
	if got := stringField(res.StructuredContent, "message"); got != "Hello, Alice!" {
		t.Fatalf("unexpected greeting message: %q", got)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "greet",
		Arguments: map[string]any{"name": 123},
	})
	if !toolFailed(res, err) {
		t.Fatal("expected invalid greet input to fail")
	}
}

func TestHealthCheckTool_ValidAndInvalid(t *testing.T) {
	t.Parallel()

	session := newClientSession(t)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "health_check",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("CallTool(health_check) unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool(health_check) returned tool error: %s", contentText(res))
	}
	if got := stringField(res.StructuredContent, "status"); got != "ok" {
		t.Fatalf("unexpected status: %q", got)
	}
	if got := stringField(res.StructuredContent, "server_name"); got == "" {
		t.Fatal("expected server_name in health_check response")
	}
	if got := stringField(res.StructuredContent, "version"); got == "" {
		t.Fatal("expected version in health_check response")
	}
	if got := stringField(res.StructuredContent, "timestamp_utc"); got == "" {
		t.Fatal("expected timestamp_utc in health_check response")
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "health_check",
		Arguments: "not-an-object",
	})
	if !toolFailed(res, err) {
		t.Fatal("expected invalid health_check input to fail")
	}
}

func TestCalculatorTool_ValidAndInvalid(t *testing.T) {
	t.Parallel()

	session := newClientSession(t)

	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "calculator",
		Arguments: map[string]any{
			"a":         10,
			"b":         2,
			"operation": "divide",
		},
	})
	if err != nil {
		t.Fatalf("CallTool(calculator) unexpected error: %v", err)
	}
	if res.IsError {
		t.Fatalf("CallTool(calculator) returned tool error: %s", contentText(res))
	}
	if got := numberField(res.StructuredContent, "result"); got != 5 {
		t.Fatalf("unexpected calculator result: %v", got)
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "calculator",
		Arguments: map[string]any{
			"a":         10,
			"b":         0,
			"operation": "divide",
		},
	})
	if err != nil {
		t.Fatalf("CallTool(calculator divide by zero) unexpected RPC error: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected divide-by-zero tool error")
	}
	if !containsAny(contentText(res), "DIVISION_BY_ZERO", "division by zero") {
		t.Fatalf("expected divide-by-zero message, got: %s", contentText(res))
	}

	res, err = session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "calculator",
		Arguments: map[string]any{
			"a":         1,
			"b":         2,
			"operation": "power",
		},
	})
	if err != nil {
		t.Fatalf("CallTool(calculator invalid operation) unexpected RPC error: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected invalid-operation tool error")
	}
	if !containsAny(contentText(res), "INVALID_INPUT", "one of") {
		t.Fatalf("expected invalid input message, got: %s", contentText(res))
	}
}

func newClientSession(t *testing.T) *mcp.ClientSession {
	t.Helper()

	cfg := config.Defaults()
	cfg.ServerName = "test-mcp"
	cfg.Version = "test-version"
	logger := logging.New("error")

	application, err := app.New(cfg, logger)
	if err != nil {
		t.Fatalf("app.New failed: %v", err)
	}

	t1, t2 := mcp.NewInMemoryTransports()
	if _, err := application.Server.Connect(context.Background(), t1, nil); err != nil {
		t.Fatalf("server connect failed: %v", err)
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0.0.1"}, nil)
	session, err := client.Connect(context.Background(), t2, nil)
	if err != nil {
		t.Fatalf("client connect failed: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })

	return session
}

func toolFailed(res *mcp.CallToolResult, err error) bool {
	if err != nil {
		return true
	}
	return res != nil && res.IsError
}

func contentText(res *mcp.CallToolResult) string {
	if res == nil || len(res.Content) == 0 {
		return ""
	}
	if tc, ok := res.Content[0].(*mcp.TextContent); ok {
		return tc.Text
	}
	return fmt.Sprintf("%T", res.Content[0])
}

func stringField(v any, key string) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

func numberField(v any, key string) float64 {
	m, ok := v.(map[string]any)
	if !ok {
		return 0
	}
	n, _ := m[key].(float64)
	return n
}

func containsAny(haystack string, needles ...string) bool {
	for _, needle := range needles {
		if needle != "" && strings.Contains(haystack, needle) {
			return true
		}
	}
	return false
}
