# Tools Design

## Tool interface

Every tool in this server implements a single Go interface:

```go
type Tool interface {
    Definition() protocol.ToolDefinition  // metadata for the MCP client
    Execute(args map[string]any) (string, error)
}
```

The return value of `Execute` is always a plain string — the registry wraps it into
a `ContentBlock{type: "text"}` automatically. This keeps individual tools simple and
easy to unit test without knowing anything about the MCP protocol.

## Bundled tools

| Tool         | File          | What it does                            |
|--------------|---------------|-----------------------------------------|
| `run_shell`  | shell.go      | Runs any shell command, 30s timeout     |
| `read_file`  | file.go       | Reads a local file (max 1MB)            |
| `write_file` | file.go       | Writes text to a file, mkdir -p         |
| `http_get`   | http.go       | HTTP GET, returns status + body (512KB) |

## Design decisions

### Why `map[string]any` for args?

MCP tool arguments arrive as raw JSON objects. Using `map[string]any` avoids defining
a separate struct per tool for the tiny argument sets these tools need.
For tools with complex input, a typed struct with `json.Unmarshal` is preferred.

### Why return `(string, error)`?

- Keeps tools trivially testable: no protocol types in test code
- The registry handles the MCP envelope
- `error` maps naturally to `isError: true` in the response

### Timeouts

Each tool that calls an external resource owns its timeout:
- `run_shell`: 30s via `exec.CommandContext`
- `http_get`: 15s via `http.Client.Timeout`

This prevents a single slow call from blocking the server indefinitely.

## Adding a new tool — checklist

- [ ] Create `tools/<name>.go`
- [ ] Implement `Tool` interface
- [ ] Register in `NewRegistry()` in `registry.go`
- [ ] Write tests in `tools/<name>_test.go`
- [ ] Document in this file and in `spec/mcp-protocol.md`
