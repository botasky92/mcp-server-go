package tools

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/botasky92/mcp-server-go/protocol"
)

const maxFileSize = 1 << 20 // 1 MB

type FileTool struct{}

func NewFileTool() *FileTool { return &FileTool{} }

func (f *FileTool) Definition() protocol.ToolDefinition {
	return protocol.ToolDefinition{
		Name:        "read_file",
		Description: "Read a file from the local filesystem. Max size: 1MB.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"path"},
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Absolute or relative path to the file",
				},
			},
		},
	}
}

func (f *FileTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path must be a non-empty string")
	}

	clean := filepath.Clean(path)

	info, err := os.Stat(clean)
	if err != nil {
		return "", fmt.Errorf("cannot stat file: %w", err)
	}
	if info.Size() > maxFileSize {
		return "", fmt.Errorf("file too large: %d bytes (max %d)", info.Size(), maxFileSize)
	}

	data, err := os.ReadFile(clean)
	if err != nil {
		return "", fmt.Errorf("cannot read file: %w", err)
	}
	return string(data), nil
}

// WriteFileTool writes content to a file.
type WriteFileTool struct{}

func NewWriteFileTool() *WriteFileTool { return &WriteFileTool{} }

func (w *WriteFileTool) Definition() protocol.ToolDefinition {
	return protocol.ToolDefinition{
		Name:        "write_file",
		Description: "Write text content to a file, creating parent directories as needed.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"path", "content"},
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "Destination file path",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "Text content to write",
				},
			},
		},
	}
}

func (w *WriteFileTool) Execute(args map[string]any) (string, error) {
	path, ok := args["path"].(string)
	if !ok || path == "" {
		return "", fmt.Errorf("path must be a non-empty string")
	}
	content, ok := args["content"].(string)
	if !ok {
		return "", fmt.Errorf("content must be a string")
	}

	clean := filepath.Clean(path)
	if err := os.MkdirAll(filepath.Dir(clean), 0o755); err != nil {
		return "", fmt.Errorf("cannot create directories: %w", err)
	}
	if err := os.WriteFile(clean, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("cannot write file: %w", err)
	}
	return fmt.Sprintf("written %d bytes to %s", len(content), clean), nil
}
