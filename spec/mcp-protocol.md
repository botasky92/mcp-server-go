# MCP Protocol Reference

Protocol version: **2024-11-05**
Transport: **stdio** (newline-delimited JSON over stdin/stdout)

## Message format

All messages follow [JSON-RPC 2.0](https://www.jsonrpc.org/specification).

### Request

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": { ... }
}
```

### Response (success)

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": { ... }
}
```

### Response (error)

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "error": { "code": -32601, "message": "method not found: foo" }
}
```

### Notification (no response expected)

```json
{
  "jsonrpc": "2.0",
  "method": "notifications/initialized"
}
```

## Lifecycle

```
Client                          Server
  │                               │
  ├── initialize ───────────────► │
  │ ◄─── InitializeResult ────────┤
  │                               │
  ├── notifications/initialized ─►│  (no response)
  │                               │
  ├── tools/list ────────────────►│
  │ ◄─── ToolsListResult ─────────┤
  │                               │
  ├── tools/call ────────────────►│
  │ ◄─── ToolCallResult ──────────┤
  │                               │
 ...                             ...
```

## Methods implemented

### `initialize`

**Params:**
```json
{
  "protocolVersion": "2024-11-05",
  "clientInfo": { "name": "Claude", "version": "1.0" },
  "capabilities": {}
}
```

**Result:**
```json
{
  "protocolVersion": "2024-11-05",
  "serverInfo": { "name": "mcp-server-go", "version": "0.1.0" },
  "capabilities": { "tools": {} }
}
```

### `tools/list`

**Params:** none

**Result:**
```json
{
  "tools": [
    {
      "name": "run_shell",
      "description": "...",
      "inputSchema": { "type": "object", "required": ["command"], ... }
    }
  ]
}
```

### `tools/call`

**Params:**
```json
{
  "name": "run_shell",
  "arguments": { "command": "ls -la" }
}
```

**Result:**
```json
{
  "content": [{ "type": "text", "text": "total 48\n..." }],
  "isError": false
}
```

On tool failure, `isError` is `true` and `content[0].text` contains the error message.

## Error codes

| Code    | Constant          | Meaning                    |
|---------|-------------------|----------------------------|
| -32700  | ErrParseError     | Invalid JSON               |
| -32600  | ErrInvalidRequest | Malformed request object   |
| -32601  | ErrMethodNotFound | Unknown method             |
| -32602  | ErrInvalidParams  | Bad or missing parameters  |
| -32603  | ErrInternal       | Internal server error      |

## Tools reference

### `run_shell`

| Field   | Type   | Required | Description             |
|---------|--------|----------|-------------------------|
| command | string | ✅       | Shell command to execute |

Timeout: 30 seconds. Combines stdout + stderr.

### `read_file`

| Field | Type   | Required | Description              |
|-------|--------|----------|--------------------------|
| path  | string | ✅       | Absolute or relative path |

Max file size: 1 MB.

### `write_file`

| Field   | Type   | Required | Description            |
|---------|--------|----------|------------------------|
| path    | string | ✅       | Destination file path   |
| content | string | ✅       | Text content to write   |

Creates parent directories automatically.

### `http_get`

| Field | Type   | Required | Description    |
|-------|--------|----------|----------------|
| url   | string | ✅       | URL to fetch    |

Timeout: 15 seconds. Max response body: 512 KB.
