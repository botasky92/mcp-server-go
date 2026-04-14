package server

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"os"
)

// StdioTransport reads newline-delimited JSON from stdin and writes responses to stdout.
// This is the standard MCP transport for local tool servers.
type StdioTransport struct {
	server *Server
	logger *slog.Logger
}

func NewStdioTransport(srv *Server, logger *slog.Logger) *StdioTransport {
	return &StdioTransport{server: srv, logger: logger}
}

// Run blocks until stdin is closed or an unrecoverable error occurs.
func (t *StdioTransport) Run() error {
	reader := bufio.NewReader(os.Stdin)
	t.logger.Info("MCP server started", "transport", "stdio")

	for {
		line, err := reader.ReadBytes('\n')
		if err == io.EOF {
			t.logger.Info("stdin closed, shutting down")
			return nil
		}
		if err != nil {
			return fmt.Errorf("read error: %w", err)
		}

		if len(line) == 0 || string(line) == "\n" {
			continue
		}

		resp := t.server.Handle(line)
		if resp == nil {
			continue // notification, no reply
		}

		if _, err := fmt.Fprintf(os.Stdout, "%s\n", resp); err != nil {
			return fmt.Errorf("write error: %w", err)
		}
	}
}
