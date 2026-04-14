package server

import (
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/botasky92/mcp-server-go/protocol"
)

func newTestServer() *Server {
	return New(slog.New(slog.NewTextHandler(os.Stderr, nil)))
}

func TestHandle_Initialize(t *testing.T) {
	srv := newTestServer()
	req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","clientInfo":{"name":"test","version":"1.0"},"capabilities":{}}}`
	resp := srv.Handle([]byte(req))

	var r protocol.Response
	if err := json.Unmarshal(resp, &r); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}
	if r.Error != nil {
		t.Fatalf("unexpected error: %v", r.Error)
	}
}

func TestHandle_ToolsList(t *testing.T) {
	srv := newTestServer()
	req := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	resp := srv.Handle([]byte(req))

	var r protocol.Response
	if err := json.Unmarshal(resp, &r); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}
	if r.Error != nil {
		t.Fatalf("unexpected error: %v", r.Error)
	}
}

func TestHandle_UnknownMethod(t *testing.T) {
	srv := newTestServer()
	req := `{"jsonrpc":"2.0","id":3,"method":"no/such/method"}`
	resp := srv.Handle([]byte(req))

	var r protocol.Response
	if err := json.Unmarshal(resp, &r); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}
	if r.Error == nil {
		t.Fatal("expected error for unknown method")
	}
	if r.Error.Code != protocol.ErrMethodNotFound {
		t.Errorf("expected code %d, got %d", protocol.ErrMethodNotFound, r.Error.Code)
	}
}

func TestHandle_InvalidJSON(t *testing.T) {
	srv := newTestServer()
	resp := srv.Handle([]byte(`{not valid json`))

	var r protocol.Response
	if err := json.Unmarshal(resp, &r); err != nil {
		t.Fatalf("invalid response JSON: %v", err)
	}
	if r.Error == nil || r.Error.Code != protocol.ErrParseError {
		t.Errorf("expected parse error, got %+v", r.Error)
	}
}
