package tools

import (
	"strings"
	"testing"
)

func TestShellTool_Execute(t *testing.T) {
	tool := NewShellTool()

	t.Run("simple command", func(t *testing.T) {
		out, err := tool.Execute(map[string]any{"command": "echo hello"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "hello") {
			t.Errorf("expected 'hello' in output, got %q", out)
		}
	})

	t.Run("empty command returns error", func(t *testing.T) {
		_, err := tool.Execute(map[string]any{"command": ""})
		if err == nil {
			t.Fatal("expected error for empty command")
		}
	})

	t.Run("missing command key returns error", func(t *testing.T) {
		_, err := tool.Execute(map[string]any{})
		if err == nil {
			t.Fatal("expected error for missing command key")
		}
	})
}
