package mcptools

import (
	"context"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/0xArchiviste/Sci-Bot-MCP/internal/scibot"
)

func integrationCreds(t *testing.T) (string, string) {
	t.Helper()
	username := os.Getenv("SCIBOT_USERNAME")
	password := os.Getenv("SCIBOT_PASSWORD")
	if username == "" || password == "" {
		t.Skip("set SCIBOT_USERNAME and SCIBOT_PASSWORD for integration tests")
	}
	return username, password
}

func newLiveRegistry(t *testing.T) *Registry {
	t.Helper()
	username, password := integrationCreds(t)
	baseURL := os.Getenv("SCIBOT_BASE_URL")
	if baseURL == "" {
		baseURL = "https://sci-bot.ru"
	}
	client, err := scibot.NewClient(baseURL)
	if err != nil {
		t.Fatal(err)
	}
	manager := scibot.NewConversationManager(client, 5*time.Minute)
	t.Cleanup(manager.Shutdown)
	return NewRegistry(client, manager, username, password, 300*time.Second)
}

func callTool(t *testing.T, registry *Registry, name string, args any) any {
	t.Helper()
	return callToolTimeout(t, registry, name, args, 90*time.Second)
}

func callToolTimeout(t *testing.T, registry *Registry, name string, args any, timeout time.Duration) any {
	t.Helper()
	var raw json.RawMessage
	if args != nil {
		b, err := json.Marshal(args)
		if err != nil {
			t.Fatal(err)
		}
		raw = b
	}
	for _, tool := range registry.Tools() {
		if tool.Name != name {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		out, err := tool.Handler(ctx, raw)
		if err != nil {
			t.Fatalf("%s failed: %v", name, err)
		}
		return out
	}
	t.Fatalf("tool %q not found", name)
	return nil
}

func TestIntegrationReadOnlyAPIs(t *testing.T) {
	registry := newLiveRegistry(t)

	queueAny := callTool(t, registry, "scibot_queue_count", nil)
	queueBlob, _ := json.Marshal(queueAny)
	var queue scibot.QueueCountResponse
	if err := json.Unmarshal(queueBlob, &queue); err != nil {
		t.Fatal(err)
	}
	if queue.Queue < 0 || queue.Slots < 0 {
		t.Fatalf("unexpected queue payload: %+v", queue)
	}

	balanceAny := callTool(t, registry, "scibot_balance", nil)
	balanceBlob, _ := json.Marshal(balanceAny)
	var balance scibot.BalanceResponse
	if err := json.Unmarshal(balanceBlob, &balance); err != nil {
		t.Fatal(err)
	}
	if balance.Tokens <= 0 {
		t.Fatalf("expected positive token balance, got %d", balance.Tokens)
	}

	settingsAny := callTool(t, registry, "scibot_get_settings", map[string]any{"uiLang": "en"})
	settingsBlob, _ := json.Marshal(settingsAny)
	var settings scibot.UserSettingsResponse
	if err := json.Unmarshal(settingsBlob, &settings); err != nil {
		t.Fatal(err)
	}
	if !settings.OK || settings.Settings.MinReferences <= 0 {
		t.Fatalf("unexpected settings: %s", string(settingsBlob))
	}

	activeAny := callTool(t, registry, "scibot_list_active", nil)
	activeBlob, _ := json.Marshal(activeAny)
	var active scibot.MyActiveResponse
	if err := json.Unmarshal(activeBlob, &active); err != nil {
		t.Fatal(err)
	}

	recentAny := callTool(t, registry, "scibot_list_recent", map[string]any{"lang": "en", "offset": 0, "limit": 3})
	recentBlob, _ := json.Marshal(recentAny)
	var recent scibot.RecentAnswersResponse
	if err := json.Unmarshal(recentBlob, &recent); err != nil {
		t.Fatal(err)
	}
	if !recent.OK {
		t.Fatalf("recent answers not ok: %s", string(recentBlob))
	}

	convsAny := callTool(t, registry, "scibot_list_conversations", nil)
	convsBlob, _ := json.Marshal(convsAny)
	var convs scibot.ConversationsResponse
	if err := json.Unmarshal(convsBlob, &convs); err != nil {
		t.Fatal(err)
	}

	if len(convs.Conversations) > 0 {
		detailAny := callTool(t, registry, "scibot_get_conversation", map[string]any{"id": convs.Conversations[0].ID})
		detailBlob, _ := json.Marshal(detailAny)
		var detail scibot.ConversationDetailResponse
		if err := json.Unmarshal(detailBlob, &detail); err != nil {
			t.Fatal(err)
		}
		if !detail.OK || detail.Conversation.ID == "" {
			t.Fatalf("unexpected conversation detail: %s", string(detailBlob))
		}
	}

	if len(active.Answered) > 0 {
		handle := active.Answered[0].PrivateHandle
		statusAny := callTool(t, registry, "scibot_question_status", map[string]any{"handle": handle})
		statusBlob, _ := json.Marshal(statusAny)
		var status scibot.QuestionStatusResponse
		if err := json.Unmarshal(statusBlob, &status); err != nil {
			t.Fatal(err)
		}
		if !status.OK || status.Status == "" {
			t.Fatalf("unexpected status: %s", string(statusBlob))
		}

		finAny := callTool(t, registry, "scibot_finalize_share", map[string]any{"handle": handle})
		finBlob, _ := json.Marshal(finAny)
		var fin scibot.ShareFinalizationResponse
		if err := json.Unmarshal(finBlob, &fin); err != nil {
			t.Fatal(err)
		}
		if !fin.OK {
			t.Fatalf("finalize share not ok: %s", string(finBlob))
		}
	}

	historyAny := callTool(t, registry, "scibot_token_history", nil)
	historyBlob, _ := json.Marshal(historyAny)
	var history scibot.TokenHistoryResponse
	if err := json.Unmarshal(historyBlob, &history); err != nil {
		t.Fatal(err)
	}

	pubAny := callTool(t, registry, "scibot_public_questions", nil)
	if pubAny == nil {
		t.Fatal("public questions returned nil")
	}
}

func TestIntegrationAskAsync(t *testing.T) {
	if os.Getenv("SCIBOT_LIVE_ASK") != "1" {
		t.Skip("set SCIBOT_LIVE_ASK=1 to run live ask/async websocket test (uses tokens)")
	}
	registry := newLiveRegistry(t)

	result := callToolTimeout(t, registry, "scibot_ask_async", map[string]any{
		"message":        "Reply with exactly one word: pong",
		"lang":           "en",
		"timeoutSeconds": 900,
	}, 60*time.Second)
	blob, _ := json.Marshal(result)
	var out map[string]any
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatal(err)
	}
	conversationID, _ := out["conversationId"].(string)
	if conversationID == "" {
		t.Fatalf("missing conversationId in response: %s", string(blob))
	}

	deadline := time.Now().Add(12 * time.Minute)
	for time.Now().Before(deadline) {
		stateAny := callToolTimeout(t, registry, "scibot_get_answer", map[string]any{"conversationId": conversationID}, 30*time.Second)
		stateBlob, _ := json.Marshal(stateAny)
		var state AsyncState
		if err := json.Unmarshal(stateBlob, &state); err != nil {
			t.Fatal(err)
		}
		switch state.Status {
		case "completed":
			if state.Result == nil || state.Result.Answer == "" {
				t.Fatalf("completed without answer: %s", string(stateBlob))
			}
			t.Logf("async answer: %s", state.Result.Answer)
			return
		case "error":
			t.Fatalf("async ask failed: %s", state.Error)
		}
		time.Sleep(5 * time.Second)
	}
	t.Fatal("timed out waiting for async ask completion")
}

func TestIntegrationSyncAsk(t *testing.T) {
	if os.Getenv("SCIBOT_LIVE_ASK") != "1" {
		t.Skip("set SCIBOT_LIVE_ASK=1 to run live sync ask websocket test (uses tokens)")
	}
	registry := newLiveRegistry(t)
	result := callToolTimeout(t, registry, "scibot_ask", map[string]any{
		"message":        "Reply with exactly one word: pong",
		"lang":           "en",
		"timeoutSeconds": 900,
	}, 15*time.Minute)
	blob, _ := json.Marshal(result)
	var out struct {
		ConversationID string             `json:"conversationId"`
		Turn           *scibot.TurnResult `json:"turn"`
	}
	if err := json.Unmarshal(blob, &out); err != nil {
		t.Fatal(err)
	}
	if out.ConversationID == "" || out.Turn == nil || out.Turn.Answer == "" {
		t.Fatalf("unexpected ask response: %s", string(blob))
	}
	t.Logf("sync answer: %s", out.Turn.Answer)
}
