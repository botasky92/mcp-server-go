package tools

import (
	"testing"
)

func TestRegistry_List(t *testing.T) {
	r := NewRegistry()
	defs := r.List()
	if len(defs) == 0 {
		t.Fatal("expected at least one tool registered")
	}
	names := make(map[string]bool)
	for _, d := range defs {
		names[d.Name] = true
	}
	for _, want := range []string{"run_shell", "read_file", "http_get"} {
		if !names[want] {
			t.Errorf("expected tool %q to be registered", want)
		}
	}
}

func TestRegistry_Call_UnknownTool(t *testing.T) {
	r := NewRegistry()
	result := r.Call("does_not_exist", nil)
	if !result.IsError {
		t.Fatal("expected error result for unknown tool")
	}
}
