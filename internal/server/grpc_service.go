package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	mcpv1 "github.com/0xArchiviste/Sci-Bot-MCP/internal/gen/mcp/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type MCPGRPCService struct {
	mcpv1.UnimplementedMCPServer
	mcpv1.UnimplementedAuthDiscoveryServer

	backend *GRPCBackend
}

func NewMCPGRPCService(backend *GRPCBackend) *MCPGRPCService {
	return &MCPGRPCService{backend: backend}
}

func (s *MCPGRPCService) Initialize(ctx context.Context, req *mcpv1.InitializeRequest) (*mcpv1.InitializeResponse, error) {
	resp, err := s.backend.Initialize(ctx, req)
	if err != nil {
		return nil, err
	}
	if resp.SessionId == "" {
		resp.SessionId = fmt.Sprintf("s-%d", time.Now().UnixNano())
	}
	return resp, nil
}

func (s *MCPGRPCService) Connect(stream grpc.BidiStreamingServer[mcpv1.Envelope, mcpv1.Envelope]) error {
	for {
		env, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if env.GetNotification() != nil && env.GetMethod() == "notifications/initialized" {
			continue
		}
		req := env.GetRequest()
		if req == nil {
			continue
		}
		switch env.GetMethod() {
		case "ping":
			ping, _ := structpb.NewStruct(map[string]any{
				"ok": true,
				"ts": time.Now().UTC().Format(time.RFC3339Nano),
			})
			if err := stream.Send(&mcpv1.Envelope{
				Method: "ping",
				Kind: &mcpv1.Envelope_Response{
					Response: &mcpv1.JsonRpcResponse{
						Id:      req.Id,
						Outcome: &mcpv1.JsonRpcResponse_Result{Result: ping},
					},
				},
			}); err != nil {
				return err
			}
		default:
			if err := stream.Send(&mcpv1.Envelope{
				Method: env.GetMethod(),
				Kind: &mcpv1.Envelope_Response{
					Response: &mcpv1.JsonRpcResponse{
						Id: req.Id,
						Outcome: &mcpv1.JsonRpcResponse_Error{
							Error: &mcpv1.JsonRpcError{Code: -32601, Message: "method not found"},
						},
					},
				},
			}); err != nil {
				return err
			}
		}
	}
}

func (s *MCPGRPCService) ListTools(ctx context.Context, req *mcpv1.ListToolsRequest) (*mcpv1.ListToolsResponse, error) {
	return s.backend.ListTools(ctx, req)
}

func (s *MCPGRPCService) CallTool(req *mcpv1.CallToolRequest, stream grpc.ServerStreamingServer[mcpv1.CallToolEvent]) error {
	return s.backend.CallTool(stream.Context(), req, stream.Send)
}

func (s *MCPGRPCService) ListResources(ctx context.Context, req *mcpv1.ListResourcesRequest) (*mcpv1.ListResourcesResponse, error) {
	return s.backend.ListResources(ctx, req)
}

func (s *MCPGRPCService) ReadResource(ctx context.Context, req *mcpv1.ReadResourceRequest) (*mcpv1.ReadResourceResponse, error) {
	return s.backend.ReadResource(ctx, req)
}

func (s *MCPGRPCService) SubscribeResource(req *mcpv1.SubscribeResourceRequest, stream grpc.ServerStreamingServer[mcpv1.ResourceEvent]) error {
	return s.backend.SubscribeResource(stream.Context(), req, stream.Send)
}

func (s *MCPGRPCService) ListPrompts(ctx context.Context, req *mcpv1.ListPromptsRequest) (*mcpv1.ListPromptsResponse, error) {
	return s.backend.ListPrompts(ctx, req)
}

func (s *MCPGRPCService) GetPrompt(ctx context.Context, req *mcpv1.GetPromptRequest) (*mcpv1.GetPromptResponse, error) {
	return s.backend.GetPrompt(ctx, req)
}

func (s *MCPGRPCService) Complete(ctx context.Context, req *mcpv1.CompleteRequest) (*mcpv1.CompleteResponse, error) {
	return s.backend.Complete(ctx, req)
}

func (s *MCPGRPCService) Ping(context.Context, *mcpv1.PingRequest) (*mcpv1.PingResponse, error) {
	return &mcpv1.PingResponse{ServerTime: timestamppb.Now()}, nil
}

func (s *MCPGRPCService) Shutdown(context.Context, *mcpv1.ShutdownRequest) (*mcpv1.ShutdownResponse, error) {
	return &mcpv1.ShutdownResponse{Accepted: true}, nil
}

func (s *MCPGRPCService) GetMetadata(context.Context, *mcpv1.GetMetadataRequest) (*mcpv1.ProtectedResourceMetadata, error) {
	return &mcpv1.ProtectedResourceMetadata{
		Resource:               "sci-bot-mcp://local",
		AuthorizationServers:   []string{},
		ScopesSupported:        []string{"mcp:tools.list", "mcp:tools.call"},
		BearerMethodsSupported: []string{"header"},
	}, nil
}

func RunGRPC(ctx context.Context, addr string, backend *GRPCBackend) error {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen grpc %s: %w", addr, err)
	}
	server := grpc.NewServer()
	service := NewMCPGRPCService(backend)
	mcpv1.RegisterMCPServer(server, service)
	mcpv1.RegisterAuthDiscoveryServer(server, service)

	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()
	return server.Serve(lis)
}
