package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileTool_Execute(t *testing.T) {
	tool := NewFileTool()

	t.Run("read existing file", func(t *testing.T) {
		tmp := t.TempDir()
		p := filepath.Join(tmp, "test.txt")
		if err := os.WriteFile(p, []byte("hello file"), 0o644); err != nil {
			t.Fatal(err)
		}
		out, err := tool.Execute(map[string]any{"path": p})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if out != "hello file" {
			t.Errorf("expected 'hello file', got %q", out)
		}
	})

	t.Run("missing file returns error", func(t *testing.T) {
		_, err := tool.Execute(map[string]any{"path": "/tmp/does_not_exist_xyz.txt"})
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})

	t.Run("empty path returns error", func(t *testing.T) {
		_, err := tool.Execute(map[string]any{"path": ""})
		if err == nil {
			t.Fatal("expected error for empty path")
		}
	})
}

func TestWriteFileTool_Execute(t *testing.T) {
	tool := NewWriteFileTool()

	t.Run("write and read back", func(t *testing.T) {
		tmp := t.TempDir()
		p := filepath.Join(tmp, "sub", "out.txt")
		_, err := tool.Execute(map[string]any{"path": p, "content": "written content"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("cannot read back: %v", err)
		}
		if string(data) != "written content" {
			t.Errorf("unexpected content: %q", data)
		}
	})
}
