# mcp-server-go

A lightweight [Model Context Protocol (MCP)](https://modelcontextprotocol.io) server written in Go.
Exposes local tools (shell, file I/O, HTTP) to MCP-compatible AI clients such as Claude Desktop, Cursor, and Zed AI.

## Project layout

```
mcp-server-go/
├── main.go              # Entrypoint — wires logger, server, transport
├── protocol/
│   └── types.go         # JSON-RPC 2.0 + MCP type definitions
├── server/
│   ├── server.go        # Request dispatcher (initialize / tools/list / tools/call)
│   └── transport.go     # Stdio transport (newline-delimited JSON)
├── tools/
│   ├── registry.go      # Tool interface + registry
│   ├── shell.go         # run_shell tool
│   ├── file.go          # read_file / write_file tools
│   └── http.go          # http_get tool
└── spec/                # Project specifications and design docs
```

## Build & run

```bash
# Build
go build -o mcp-server-go .

# Run (reads JSON-RPC from stdin)
./mcp-server-go

# Debug mode (verbose logging to stderr)
MCP_DEBUG=1 ./mcp-server-go
```

## Testing

```bash
# Run all tests
go test ./...

# With coverage
go test ./... -cover

# Verbose
go test ./... -v
```

## Adding a new tool

1. Create `tools/<name>.go` implementing the `Tool` interface:

```go
type Tool interface {
    Definition() protocol.ToolDefinition
    Execute(args map[string]any) (string, error)
}
```

2. Register it in `tools/registry.go` inside `NewRegistry()`:

```go
r.Register(NewMyTool())
```

3. Add tests in `tools/<name>_test.go`.

That's it — no changes needed in `server/` or `main.go`.

## Environment variables

| Variable    | Default | Description                      |
|-------------|---------|----------------------------------|
| `MCP_DEBUG` | `""`    | Set to `"1"` for debug logging   |

## Connecting to Claude Desktop

Add to `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "local": {
      "command": "/path/to/mcp-server-go"
    }
  }
}
```

## MCP Protocol version

`2024-11-05` — see `spec/mcp-protocol.md` for details.
