package tools

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/botasky92/mcp-server-go/protocol"
)

const shellTimeout = 30 * time.Second

type ShellTool struct{}

func NewShellTool() *ShellTool { return &ShellTool{} }

func (s *ShellTool) Definition() protocol.ToolDefinition {
	return protocol.ToolDefinition{
		Name:        "run_shell",
		Description: "Execute a shell command and return stdout/stderr. Timeout: 30s.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"command"},
			"properties": map[string]any{
				"command": map[string]any{
					"type":        "string",
					"description": "Shell command to execute",
				},
			},
		},
	}
}

func (s *ShellTool) Execute(args map[string]any) (string, error) {
	cmd, ok := args["command"].(string)
	if !ok || strings.TrimSpace(cmd) == "" {
		return "", fmt.Errorf("command must be a non-empty string")
	}

	ctx, cancel := timeoutContext(shellTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "sh", "-c", cmd).CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("command failed: %w\n%s", err, out)
	}
	return string(out), nil
}
