package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/0xArchiviste/Sci-Bot-MCP/internal/config"
	"github.com/0xArchiviste/Sci-Bot-MCP/internal/mcptools"
	"github.com/0xArchiviste/Sci-Bot-MCP/internal/scibot"
	"github.com/0xArchiviste/Sci-Bot-MCP/internal/server"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "serve":
		if err := cmdServe(os.Args[2:]); err != nil {
			log.Fatal(err)
		}
	case "login":
		if err := cmdLogin(); err != nil {
			log.Fatal(err)
		}
	case "doctor":
		if err := cmdDoctor(); err != nil {
			log.Fatal(err)
		}
	case "help", "-h", "--help":
		usage()
	default:
		usage()
		log.Fatalf("unknown command: %s", os.Args[1])
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `sci-bot-mcp

Usage:
  sci-bot-mcp serve [--stdio] [--http addr] [--grpc addr] [--no-grpc]
  sci-bot-mcp login
  sci-bot-mcp doctor

Environment:
  SCIBOT_USERNAME
  SCIBOT_PASSWORD
  SCIBOT_BASE_URL          (default: https://sci-bot.ru)
  SCIBOT_ASK_TIMEOUT       (seconds, default: 300)
  SCIBOT_HTTP_ADDR         (default: 127.0.0.1:8765)
  SCIBOT_GRPC_ADDR         (default: 127.0.0.1:50051)
  SCIBOT_GRPC_DISABLE      (default: false)
`)
}

func cmdServe(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateCredentials(); err != nil {
		return err
	}

	flags := flag.NewFlagSet("serve", flag.ContinueOnError)
	stdio := flags.Bool("stdio", true, "run MCP over stdio")
	httpAddr := flags.String("http", "", "run streamable HTTP server on addr (example 127.0.0.1:8765)")
	grpcAddr := flags.String("grpc", cfg.GRPCAddr, "run custom gRPC transport on addr")
	noGRPC := flags.Bool("no-grpc", cfg.GRPCDisable, "disable custom gRPC transport")
	if err := flags.Parse(args); err != nil {
		return err
	}

	baseClient, manager, registry, err := buildRuntime(cfg)
	if err != nil {
		return err
	}
	defer manager.Shutdown()
	_ = baseClient

	mcpServer, err := server.NewMCPServer(registry)
	if err != nil {
		return err
	}

	// stdio transport is typically used standalone.
	if *stdio {
		if *httpAddr != "" || !*noGRPC {
			return fmt.Errorf("--stdio cannot be combined with --http or gRPC; run as a dedicated stdio process")
		}
		return server.RunStdio(context.Background(), mcpServer)
	}

	if *httpAddr == "" && *noGRPC {
		return fmt.Errorf("nothing to serve: enable at least one of --http or gRPC")
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	errCh := make(chan error, 2)
	if *httpAddr != "" {
		handler := server.NewHTTPHandler(mcpServer)
		httpSrv := &http.Server{
			Addr:              *httpAddr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
		}
		go func() {
			log.Printf("streamable HTTP listening on %s", *httpAddr)
			if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errCh <- err
			}
		}()
		go func() {
			<-ctx.Done()
			shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			httpSrv.Shutdown(shCtx)
		}()
	}

	if !*noGRPC {
		backend := server.NewGRPCBackend(registry)
		go func() {
			log.Printf("gRPC MCP listening on %s", *grpcAddr)
			errCh <- server.RunGRPC(ctx, *grpcAddr, backend)
		}()
	}

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		return err
	}
}

func cmdLogin() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateCredentials(); err != nil {
		return err
	}
	client, err := scibot.NewClient(cfg.BaseURL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.Bootstrap(ctx); err != nil {
		return err
	}
	resp, err := client.Login(ctx, cfg.Username, cfg.Password)
	if err != nil {
		return err
	}
	return printJSON(resp)
}

func cmdDoctor() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := cfg.ValidateCredentials(); err != nil {
		return err
	}
	client, err := scibot.NewClient(cfg.BaseURL)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	if err := client.Bootstrap(ctx); err != nil {
		return err
	}
	loginResp, err := client.Login(ctx, cfg.Username, cfg.Password)
	if err != nil {
		return err
	}
	endpoints, err := client.EndpointsStatus(ctx)
	if err != nil {
		return err
	}
	queue, err := client.QueueCount(ctx)
	if err != nil {
		return err
	}
	active, err := client.MyActive(ctx)
	if err != nil {
		return err
	}
	balance, err := client.Balance(ctx)
	if err != nil {
		return err
	}
	settings, err := client.UserSettings(ctx, "en")
	if err != nil {
		return err
	}
	conversations, err := client.Conversations(ctx)
	if err != nil {
		return err
	}
	out := map[string]any{
		"login":     loginResp,
		"endpoints": endpoints,
		"queue":     queue,
		"balance":   balance,
		"settings":  settings.Settings,
		"active": map[string]any{
			"generating": len(active.Generating),
			"answered":   len(active.Answered),
		},
		"conversations": len(conversations.Conversations),
	}
	return printJSON(out)
}

func buildRuntime(cfg config.Config) (*scibot.Client, *scibot.ConversationManager, *mcptools.Registry, error) {
	client, err := scibot.NewClient(cfg.BaseURL)
	if err != nil {
		return nil, nil, nil, err
	}
	manager := scibot.NewConversationManager(client, 10*time.Minute)
	registry := mcptools.NewRegistry(client, manager, cfg.Username, cfg.Password, cfg.AskTimeout)
	return client, manager, registry, nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
