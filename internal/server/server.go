package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/0xArchiviste/Sci-Bot-MCP/internal/mcptools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func NewMCPServer(registry *mcptools.Registry) (*mcp.Server, error) {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "sci-bot-mcp",
		Title:   "Sci-Bot MCP Server",
		Version: "0.1.0",
	}, nil)

	for _, tool := range registry.Tools() {
		schema, err := json.Marshal(tool.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("marshal schema for %s: %w", tool.Name, err)
		}
		spec := tool
		server.AddTool(&mcp.Tool{
			Name:        spec.Name,
			Description: spec.Description,
			InputSchema: schema,
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			payload, err := spec.Handler(ctx, req.Params.Arguments)
			if err != nil {
				return nil, err
			}
			raw, err := json.MarshalIndent(payload, "", "  ")
			if err != nil {
				return nil, err
			}
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: string(raw),
					},
				},
			}, nil
		})
	}
	return server, nil
}

func RunStdio(ctx context.Context, server *mcp.Server) error {
	return server.Run(ctx, &mcp.StdioTransport{})
}

func NewHTTPHandler(server *mcp.Server) http.Handler {
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return server
	}, &mcp.StreamableHTTPOptions{
		JSONResponse: true,
	})
}
