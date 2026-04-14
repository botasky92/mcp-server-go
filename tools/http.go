package tools

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/botasky92/mcp-server-go/protocol"
)

const httpTimeout = 15 * time.Second
const maxBodySize = 512 * 1024 // 512 KB

type HTTPTool struct {
	client *http.Client
}

func NewHTTPTool() *HTTPTool {
	return &HTTPTool{
		client: &http.Client{Timeout: httpTimeout},
	}
}

func (h *HTTPTool) Definition() protocol.ToolDefinition {
	return protocol.ToolDefinition{
		Name:        "http_get",
		Description: "Perform an HTTP GET request and return the response body. Max body: 512KB.",
		InputSchema: map[string]any{
			"type":     "object",
			"required": []string{"url"},
			"properties": map[string]any{
				"url": map[string]any{
					"type":        "string",
					"description": "The URL to fetch",
				},
			},
		},
	}
}

func (h *HTTPTool) Execute(args map[string]any) (string, error) {
	url, ok := args["url"].(string)
	if !ok || url == "" {
		return "", fmt.Errorf("url must be a non-empty string")
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %w", err)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return "", fmt.Errorf("reading body failed: %w", err)
	}

	return fmt.Sprintf("HTTP %d\n\n%s", resp.StatusCode, string(body)), nil
}

// timeoutContext is a shared helper used by tools that need a timeout context.
func timeoutContext(d time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), d)
}
