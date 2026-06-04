package mcptools

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/0xArchiviste/Sci-Bot-MCP/internal/scibot"
)

func TestIntegrationAskAsync(t *testing.T) {
	username := os.Getenv("SCIBOT_USERNAME")
	password := os.Getenv("SCIBOT_PASSWORD")
	if username == "" || password == "" {
		t.Skip("set SCIBOT_USERNAME and SCIBOT_PASSWORD for integration test")
	}

	client, err := scibot.NewClient("https://sci-bot.ru")
	if err != nil {
		t.Fatal(err)
	}
	manager := scibot.NewConversationManager(client, 5*time.Minute)
	defer manager.Shutdown()

	registry := NewRegistry(client, manager, username, password, 300*time.Second)
	var askTool *ToolSpec
	for _, tool := range registry.Tools() {
		if tool.Name == "scibot_ask_async" {
			tm := tool
			askTool = &tm
			break
		}
	}
	if askTool == nil {
		t.Fatal("scibot_ask_async tool missing")
	}

	args, _ := json.Marshal(map[string]any{
		"message": "What age did Abraham Lincoln die?",
		"lang":    "en",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	result, err := askTool.Handler(ctx, args)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	blob, _ := json.Marshal(result)
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatal(err)
	}
	if out["conversationId"] == "" {
		t.Fatalf("missing conversationId in response: %s", string(blob))
	}
}
