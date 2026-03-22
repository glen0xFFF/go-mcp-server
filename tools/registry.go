package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"mcp-server-go/config"
	"mcp-server-go/internal/service"
	"mcp-server-go/logging"
	"mcp-server-go/tools/calculator"
	"mcp-server-go/tools/echo"
	"mcp-server-go/tools/greet"
	"mcp-server-go/tools/health_check"
	"mcp-server-go/tools/server_time"
)

// RegisterMCP registers all server tools in one place.
//
// To add a new tool later:
// 1) create tools/<tool_name>/tool.go with RegisterMCP(...)
// 2) import that package here
// 3) append its registration call below
func RegisterMCP(server *mcp.Server, cfg config.Config, logger *logging.Logger) []string {
	greetService := service.NewGreetService()
	healthService := service.NewHealthService(cfg)
	calculatorService := service.NewCalculatorService()
	echoService := service.NewEchoService()
	timeService := service.NewTimeService()

	registered := []string{
		greet.RegisterMCP(server, greetService),
		health_check.RegisterMCP(server, healthService),
		calculator.RegisterMCP(server, calculatorService),
		echo.RegisterMCP(server, echoService),
		server_time.RegisterMCP(server, timeService),
	}

	logger.Debug("tools registered", "count", len(registered), "names", registered)
	return registered
}
