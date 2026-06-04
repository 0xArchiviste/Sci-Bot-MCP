package server

import (
	"context"
	"encoding/json"
	"fmt"

	mcpv1 "github.com/0xArchiviste/Sci-Bot-MCP/internal/gen/mcp/v1"
	"github.com/0xArchiviste/Sci-Bot-MCP/internal/mcptools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
)

type GRPCBackend struct {
	registry *mcptools.Registry
}

func NewGRPCBackend(registry *mcptools.Registry) *GRPCBackend {
	return &GRPCBackend{registry: registry}
}

func (b *GRPCBackend) Initialize(context.Context, *mcpv1.InitializeRequest) (*mcpv1.InitializeResponse, error) {
	caps, _ := structpb.NewStruct(map[string]any{
		"tools": map[string]any{"listChanged": false},
	})
	return &mcpv1.InitializeResponse{
		ProtocolVersion: "2025-06-18",
		Capabilities:    &mcpv1.CapabilitySet{Values: caps},
		ServerInfo:      &mcpv1.ServerInfo{Name: "sci-bot-mcp", Title: "Sci-Bot MCP Server", Version: "0.1.0"},
		Instructions:    "Use tool calls to send and retrieve Sci-Bot conversations.",
	}, nil
}

func (b *GRPCBackend) ListTools(context.Context, *mcpv1.ListToolsRequest) (*mcpv1.ListToolsResponse, error) {
	tools := b.registry.Tools()
	out := make([]*mcpv1.Tool, 0, len(tools))
	for _, t := range tools {
		schema, err := structpb.NewStruct(t.InputSchema)
		if err != nil {
			return nil, fmt.Errorf("schema for %s: %w", t.Name, err)
		}
		out = append(out, &mcpv1.Tool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: schema,
		})
	}
	return &mcpv1.ListToolsResponse{Tools: out}, nil
}

func (b *GRPCBackend) CallTool(ctx context.Context, req *mcpv1.CallToolRequest, send func(*mcpv1.CallToolEvent) error) error {
	var selected *mcptools.ToolSpec
	for _, t := range b.registry.Tools() {
		if t.Name == req.GetName() {
			tool := t
			selected = &tool
			break
		}
	}
	if selected == nil {
		return send(&mcpv1.CallToolEvent{
			Kind: &mcpv1.CallToolEvent_Error{
				Error: &mcpv1.JsonRpcError{
					Code:    -32601,
					Message: "unknown tool",
				},
			},
		})
	}

	var rawArgs json.RawMessage
	if req.Arguments != nil {
		m := req.Arguments.AsMap()
		buf, err := json.Marshal(m)
		if err != nil {
			return err
		}
		rawArgs = buf
	}

	result, err := selected.Handler(ctx, rawArgs)
	if err != nil {
		return send(&mcpv1.CallToolEvent{
			Kind: &mcpv1.CallToolEvent_Error{
				Error: &mcpv1.JsonRpcError{
					Code:    -32000,
					Message: err.Error(),
				},
			},
		})
	}

	resultMap, err := toMap(result)
	if err != nil {
		return err
	}
	structured, err := structpb.NewStruct(resultMap)
	if err != nil {
		return err
	}
	pretty, _ := json.MarshalIndent(resultMap, "", "  ")
	return send(&mcpv1.CallToolEvent{
		Kind: &mcpv1.CallToolEvent_Result{
			Result: &mcpv1.CallToolResult{
				StructuredContent: structured,
				Content: []*mcpv1.Content{
					{
						Kind: &mcpv1.Content_Text{
							Text: &mcpv1.TextContent{
								Text:     string(pretty),
								MimeType: "application/json",
							},
						},
					},
				},
			},
		},
	})
}

func (b *GRPCBackend) ListResources(context.Context, *mcpv1.ListResourcesRequest) (*mcpv1.ListResourcesResponse, error) {
	return &mcpv1.ListResourcesResponse{}, nil
}

func (b *GRPCBackend) ReadResource(context.Context, *mcpv1.ReadResourceRequest) (*mcpv1.ReadResourceResponse, error) {
	return nil, status.Error(codes.NotFound, "no resources exposed")
}

func (b *GRPCBackend) SubscribeResource(context.Context, *mcpv1.SubscribeResourceRequest, func(*mcpv1.ResourceEvent) error) error {
	return status.Error(codes.Unimplemented, "resource subscriptions are not implemented")
}

func (b *GRPCBackend) ListPrompts(context.Context, *mcpv1.ListPromptsRequest) (*mcpv1.ListPromptsResponse, error) {
	return &mcpv1.ListPromptsResponse{}, nil
}

func (b *GRPCBackend) GetPrompt(context.Context, *mcpv1.GetPromptRequest) (*mcpv1.GetPromptResponse, error) {
	return nil, status.Error(codes.NotFound, "no prompts exposed")
}

func (b *GRPCBackend) Complete(context.Context, *mcpv1.CompleteRequest) (*mcpv1.CompleteResponse, error) {
	return &mcpv1.CompleteResponse{
		Values:  []string{},
		Total:   0,
		HasMore: false,
	}, nil
}

func toMap(v any) (map[string]any, error) {
	if v == nil {
		return map[string]any{}, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}
