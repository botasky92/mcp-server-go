package server

import (
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/botasky92/mcp-server-go/protocol"
	"github.com/botasky92/mcp-server-go/tools"
)

const (
	serverName    = "mcp-server-go"
	serverVersion = "0.1.0"
	mcpVersion    = "2024-11-05"
)

// Server handles MCP JSON-RPC requests.
type Server struct {
	registry *tools.Registry
	logger   *slog.Logger
}

func New(logger *slog.Logger) *Server {
	return &Server{
		registry: tools.NewRegistry(),
		logger:   logger,
	}
}

// Handle processes a raw JSON-RPC message and returns the response bytes.
// Returns nil for notifications (no id).
func (s *Server) Handle(data []byte) []byte {
	var req protocol.Request
	if err := json.Unmarshal(data, &req); err != nil {
		return s.encodeError(nil, protocol.ErrParseError, "parse error")
	}

	s.logger.Debug("incoming request", "method", req.Method, "id", req.ID)

	// Notifications have no id — no response needed.
	if req.ID == nil && req.Method == "notifications/initialized" {
		return nil
	}

	result, rpcErr := s.dispatch(req)
	if rpcErr != nil {
		return s.encodeError(req.ID, rpcErr.Code, rpcErr.Message)
	}
	return s.encodeResult(req.ID, result)
}

func (s *Server) dispatch(req protocol.Request) (any, *protocol.Error) {
	switch req.Method {
	case "initialize":
		return s.handleInitialize(req)
	case "tools/list":
		return s.handleToolsList()
	case "tools/call":
		return s.handleToolsCall(req)
	default:
		return nil, &protocol.Error{Code: protocol.ErrMethodNotFound, Message: fmt.Sprintf("method not found: %s", req.Method)}
	}
}

func (s *Server) handleInitialize(req protocol.Request) (any, *protocol.Error) {
	// We accept any client; params are informational only.
	return protocol.InitializeResult{
		ProtocolVersion: mcpVersion,
		ServerInfo:      protocol.ServerInfo{Name: serverName, Version: serverVersion},
		Capabilities: map[string]any{
			"tools": map[string]any{},
		},
	}, nil
}

func (s *Server) handleToolsList() (any, *protocol.Error) {
	return protocol.ToolsListResult{Tools: s.registry.List()}, nil
}

func (s *Server) handleToolsCall(req protocol.Request) (any, *protocol.Error) {
	raw, err := json.Marshal(req.Params)
	if err != nil {
		return nil, &protocol.Error{Code: protocol.ErrInvalidParams, Message: "invalid params"}
	}

	var p protocol.ToolCallParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, &protocol.Error{Code: protocol.ErrInvalidParams, Message: err.Error()}
	}

	result := s.registry.Call(p.Name, p.Arguments)
	return result, nil
}

func (s *Server) encodeResult(id any, result any) []byte {
	resp := protocol.Response{JSONRPC: "2.0", ID: id, Result: result}
	b, _ := json.Marshal(resp)
	return b
}

func (s *Server) encodeError(id any, code int, msg string) []byte {
	resp := protocol.Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &protocol.Error{Code: code, Message: msg},
	}
	b, _ := json.Marshal(resp)
	return b
}
