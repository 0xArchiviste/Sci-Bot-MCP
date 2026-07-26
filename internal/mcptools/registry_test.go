package mcptools

import (
	"testing"
	"time"

	"github.com/0xArchiviste/Sci-Bot-MCP/internal/scibot"
)

func TestToolCatalogIncludesSiteFeatures(t *testing.T) {
	client, err := scibot.NewClient("https://sci-bot.ru")
	if err != nil {
		t.Fatal(err)
	}
	manager := scibot.NewConversationManager(client, time.Minute)
	defer manager.Shutdown()
	registry := NewRegistry(client, manager, "u", "p", time.Minute)

	want := map[string]bool{
		"scibot_ask":                 false,
		"scibot_reply":               false,
		"scibot_ask_async":           false,
		"scibot_get_answer":          false,
		"scibot_list_active":         false,
		"scibot_list_recent":         false,
		"scibot_queue_count":         false,
		"scibot_balance":             false,
		"scibot_get_settings":        false,
		"scibot_update_settings":     false,
		"scibot_list_conversations":  false,
		"scibot_get_conversation":    false,
		"scibot_question_status":     false,
		"scibot_token_history":       false,
		"scibot_public_questions":    false,
		"scibot_cancel_question":     false,
		"scibot_make_public":         false,
		"scibot_make_private":        false,
		"scibot_share_conversation":  false,
		"scibot_finalize_share":      false,
		"scibot_delete_question":     false,
		"scibot_delete_conversation": false,
	}

	for _, tool := range registry.Tools() {
		if _, ok := want[tool.Name]; !ok {
			t.Fatalf("unexpected tool %q", tool.Name)
		}
		want[tool.Name] = true
		if tool.Handler == nil {
			t.Fatalf("tool %q missing handler", tool.Name)
		}
		if tool.InputSchema == nil {
			t.Fatalf("tool %q missing schema", tool.Name)
		}
	}
	for name, seen := range want {
		if !seen {
			t.Fatalf("missing tool %q", name)
		}
	}
}
