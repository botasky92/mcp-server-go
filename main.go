package main

import (
	"log/slog"
	"os"

	"github.com/botasky92/mcp-server-go/server"
)

func main() {
	level := slog.LevelInfo
	if os.Getenv("MCP_DEBUG") == "1" {
		level = slog.LevelDebug
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	srv := server.New(logger)
	transport := server.NewStdioTransport(srv, logger)

	if err := transport.Run(); err != nil {
		logger.Error("server error", "err", err)
		os.Exit(1)
	}
}
