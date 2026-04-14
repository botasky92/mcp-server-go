package tools

import (
	"fmt"

	"github.com/botasky92/mcp-server-go/protocol"
)

// Tool is the interface every tool must implement.
type Tool interface {
	Definition() protocol.ToolDefinition
	Execute(args map[string]any) (string, error)
}

// Registry holds all registered tools.
type Registry struct {
	tools map[string]Tool
}

func NewRegistry() *Registry {
	r := &Registry{tools: make(map[string]Tool)}
	r.Register(NewShellTool())
	r.Register(NewFileTool())
	r.Register(NewHTTPTool())
	return r
}

func (r *Registry) Register(t Tool) {
	r.tools[t.Definition().Name] = t
}

func (r *Registry) List() []protocol.ToolDefinition {
	defs := make([]protocol.ToolDefinition, 0, len(r.tools))
	for _, t := range r.tools {
		defs = append(defs, t.Definition())
	}
	return defs
}

func (r *Registry) Call(name string, args map[string]any) protocol.ToolCallResult {
	t, ok := r.tools[name]
	if !ok {
		return errResult(fmt.Sprintf("tool not found: %s", name))
	}
	out, err := t.Execute(args)
	if err != nil {
		return errResult(err.Error())
	}
	return protocol.ToolCallResult{
		Content: []protocol.ContentBlock{{Type: "text", Text: out}},
	}
}

func errResult(msg string) protocol.ToolCallResult {
	return protocol.ToolCallResult{
		IsError: true,
		Content: []protocol.ContentBlock{{Type: "text", Text: msg}},
	}
}
