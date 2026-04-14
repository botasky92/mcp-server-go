# Project Overview

## What is mcp-server-go?

`mcp-server-go` is a Go implementation of a **Model Context Protocol (MCP) server**.
It allows AI assistants (Claude, Cursor, Zed AI) to invoke local tools on your machine
through a well-defined JSON-RPC protocol over stdio.

## Why Go?

| Reason | Detail |
|--------|--------|
| Single binary | No runtime dependency, easy to distribute |
| Fast startup | Critical for MCP stdio transport |
| Strong typing | Protocol types are explicit and safe |
| Good concurrency | Ready for future SSE/HTTP transport |
| Great stdlib | `net/http`, `os/exec`, `log/slog` cover most needs |

## Goals

- **Minimal**: No external dependencies beyond the Go stdlib
- **Extensible**: Adding a new tool requires only one file + one line in the registry
- **Correct**: Full JSON-RPC 2.0 compliance, proper error codes
- **Testable**: Each tool and the server dispatcher are independently testable

## Non-goals

- Implementing every MCP feature (resources, prompts) — tools only for now
- Production-grade sandboxing — this is a local dev tool
- Multi-user or networked deployment

## Architecture

```
stdin
  │
  ▼
StdioTransport          reads newline-delimited JSON lines
  │
  ▼
Server.Handle()         unmarshals request, dispatches by method
  │
  ├── initialize        → returns server info + capabilities
  ├── tools/list        → returns all registered tool definitions
  └── tools/call        → Registry.Call(name, args)
                              │
                              └── Tool.Execute(args) → string | error
                                        │
                                        ▼
                                  ContentBlock{type: "text", text: ...}
  │
  ▼
stdout                  writes JSON response line
```

## Roadmap

| Phase | Feature |
|-------|---------|
| v0.1 | Stdio transport, run_shell, read_file, write_file, http_get |
| v0.2 | HTTP/SSE transport (for remote clients) |
| v0.3 | Tool configuration via config file (enable/disable, timeout overrides) |
| v0.4 | Resources support (expose local files as MCP resources) |
| v0.5 | Prompts support |
