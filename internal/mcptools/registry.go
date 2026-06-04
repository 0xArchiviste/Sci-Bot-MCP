package mcptools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/0xArchiviste/Sci-Bot-MCP/internal/scibot"
)

type ToolHandler func(ctx context.Context, args json.RawMessage) (any, error)

type ToolSpec struct {
	Name        string
	Description string
	InputSchema map[string]any
	Handler     ToolHandler
}

type askInput struct {
	Message        string `json:"message"`
	Lang           string `json:"lang,omitempty"`
	PopularScience bool   `json:"popularScience,omitempty"`
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"`
}

type askReplyInput struct {
	ConversationID string `json:"conversationId"`
	Message        string `json:"message"`
	Lang           string `json:"lang,omitempty"`
	PopularScience bool   `json:"popularScience,omitempty"`
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"`
}

type askAsyncInput struct {
	Message        string `json:"message"`
	Lang           string `json:"lang,omitempty"`
	PopularScience bool   `json:"popularScience,omitempty"`
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"`
}

type getAnswerInput struct {
	ConversationID string `json:"conversationId,omitempty"`
	Handle         string `json:"handle,omitempty"`
	SessionID      string `json:"sessionId,omitempty"`
}

type listRecentInput struct {
	Lang   string `json:"lang,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

type AsyncState struct {
	Status    string             `json:"status"`
	StartedAt time.Time          `json:"startedAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
	Result    *scibot.TurnResult `json:"result,omitempty"`
	Error     string             `json:"error,omitempty"`
}

type Registry struct {
	client      *scibot.Client
	manager     *scibot.ConversationManager
	username    string
	password    string
	askTimeout  time.Duration
	loginMu     sync.Mutex
	loggedIn    bool
	asyncMu     sync.RWMutex
	asyncStates map[string]*AsyncState
}

func NewRegistry(client *scibot.Client, manager *scibot.ConversationManager, username, password string, askTimeout time.Duration) *Registry {
	return &Registry{
		client:      client,
		manager:     manager,
		username:    username,
		password:    password,
		askTimeout:  askTimeout,
		asyncStates: make(map[string]*AsyncState),
	}
}

func (r *Registry) Tools() []ToolSpec {
	return []ToolSpec{
		{
			Name:        "scibot_ask",
			Description: "Start a new Sci-Bot conversation turn and wait for the final answer.",
			InputSchema: schemaAsk(),
			Handler:     r.handleAsk,
		},
		{
			Name:        "scibot_reply",
			Description: "Send a follow-up message in an existing conversation and wait for completion.",
			InputSchema: schemaReply(),
			Handler:     r.handleReply,
		},
		{
			Name:        "scibot_ask_async",
			Description: "Start a conversation turn asynchronously and return immediately.",
			InputSchema: schemaAsk(),
			Handler:     r.handleAskAsync,
		},
		{
			Name:        "scibot_get_answer",
			Description: "Fetch answer state by conversation id (async state) or by handle/session id from my-active.",
			InputSchema: schemaGetAnswer(),
			Handler:     r.handleGetAnswer,
		},
		{
			Name:        "scibot_list_active",
			Description: "List generating and answered conversations from /api/my-active.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handleListActive,
		},
		{
			Name:        "scibot_list_recent",
			Description: "List recent answered conversations.",
			InputSchema: schemaListRecent(),
			Handler:     r.handleListRecent,
		},
		{
			Name:        "scibot_queue_count",
			Description: "Fetch current queue depth.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handleQueueCount,
		},
	}
}

func (r *Registry) handleAsk(ctx context.Context, args json.RawMessage) (any, error) {
	var in askInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Message) == "" {
		return nil, fmt.Errorf("message is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	turnCtx, cancel := r.withAskTimeout(ctx, in.TimeoutSeconds)
	defer cancel()

	conversationID, conversation, err := r.manager.Open(turnCtx)
	if err != nil {
		return nil, err
	}
	result, err := conversation.Ask(turnCtx, scibot.AskParams{
		Message:        in.Message,
		Lang:           in.Lang,
		PopularScience: in.PopularScience,
		FollowUp:       false,
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"conversationId": conversationID,
		"turn":           result,
	}, nil
}

func (r *Registry) handleReply(ctx context.Context, args json.RawMessage) (any, error) {
	var in askReplyInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ConversationID) == "" {
		return nil, fmt.Errorf("conversationId is required")
	}
	if strings.TrimSpace(in.Message) == "" {
		return nil, fmt.Errorf("message is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	conversation, err := r.manager.Get(in.ConversationID)
	if err != nil {
		return nil, err
	}
	turnCtx, cancel := r.withAskTimeout(ctx, in.TimeoutSeconds)
	defer cancel()
	result, err := conversation.Ask(turnCtx, scibot.AskParams{
		Message:        in.Message,
		Lang:           in.Lang,
		PopularScience: in.PopularScience,
		FollowUp:       true,
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"conversationId": in.ConversationID,
		"turn":           result,
	}, nil
}

func (r *Registry) handleAskAsync(ctx context.Context, args json.RawMessage) (any, error) {
	var in askAsyncInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Message) == "" {
		return nil, fmt.Errorf("message is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}

	conversationID, conversation, err := r.manager.Open(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	r.asyncMu.Lock()
	r.asyncStates[conversationID] = &AsyncState{
		Status:    "running",
		StartedAt: now,
		UpdatedAt: now,
	}
	r.asyncMu.Unlock()

	timeout := r.askTimeout
	if in.TimeoutSeconds > 0 {
		timeout = time.Duration(in.TimeoutSeconds) * time.Second
	}
	go r.runAsyncTurn(conversationID, conversation, in, timeout)

	return map[string]any{
		"conversationId": conversationID,
		"status":         "running",
	}, nil
}

func (r *Registry) handleGetAnswer(ctx context.Context, args json.RawMessage) (any, error) {
	var in getAnswerInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}

	if in.ConversationID != "" {
		r.asyncMu.RLock()
		state, ok := r.asyncStates[in.ConversationID]
		r.asyncMu.RUnlock()
		if ok {
			return state, nil
		}
	}

	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	active, err := r.client.MyActive(ctx)
	if err != nil {
		return nil, err
	}
	if in.Handle != "" {
		if ans := findByHandle(active.Generating, in.Handle); ans != nil {
			return ans, nil
		}
		if ans := findByHandle(active.Answered, in.Handle); ans != nil {
			return ans, nil
		}
		return nil, fmt.Errorf("handle %q not found", in.Handle)
	}
	if in.SessionID != "" {
		if ans := findBySession(active.Generating, in.SessionID); ans != nil {
			return ans, nil
		}
		if ans := findBySession(active.Answered, in.SessionID); ans != nil {
			return ans, nil
		}
		return nil, fmt.Errorf("sessionId %q not found", in.SessionID)
	}
	return nil, fmt.Errorf("provide one of: conversationId, handle, sessionId")
}

func (r *Registry) handleListActive(ctx context.Context, _ json.RawMessage) (any, error) {
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.MyActive(ctx)
}

func (r *Registry) handleListRecent(ctx context.Context, args json.RawMessage) (any, error) {
	var in listRecentInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.RecentAnswers(ctx, in.Lang, in.Offset, in.Limit)
}

func (r *Registry) handleQueueCount(ctx context.Context, _ json.RawMessage) (any, error) {
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.QueueCount(ctx)
}

func (r *Registry) ensureLoggedIn(ctx context.Context) error {
	r.loginMu.Lock()
	defer r.loginMu.Unlock()
	if r.loggedIn {
		return nil
	}
	if err := r.client.Bootstrap(ctx); err != nil {
		return err
	}
	if _, err := r.client.Login(ctx, r.username, r.password); err != nil {
		return err
	}
	r.loggedIn = true
	return nil
}

func (r *Registry) withAskTimeout(parent context.Context, overrideSeconds int) (context.Context, context.CancelFunc) {
	timeout := r.askTimeout
	if overrideSeconds > 0 {
		timeout = time.Duration(overrideSeconds) * time.Second
	}
	return context.WithTimeout(parent, timeout)
}

func (r *Registry) runAsyncTurn(conversationID string, conversation *scibot.Conversation, in askAsyncInput, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	result, err := conversation.Ask(ctx, scibot.AskParams{
		Message:        in.Message,
		Lang:           in.Lang,
		PopularScience: in.PopularScience,
		FollowUp:       false,
	})
	now := time.Now().UTC()

	r.asyncMu.Lock()
	defer r.asyncMu.Unlock()
	state, ok := r.asyncStates[conversationID]
	if !ok {
		state = &AsyncState{
			StartedAt: now,
		}
		r.asyncStates[conversationID] = state
	}
	state.UpdatedAt = now
	if err != nil {
		state.Status = "error"
		state.Error = err.Error()
		return
	}
	state.Status = "completed"
	state.Result = result
}

func decodeArgs(raw json.RawMessage, out any) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	return nil
}

func findByHandle(answers []scibot.Answer, handle string) *scibot.Answer {
	for i := range answers {
		if answers[i].PrivateHandle == handle {
			return &answers[i]
		}
	}
	return nil
}

func findBySession(answers []scibot.Answer, sessionID string) *scibot.Answer {
	for i := range answers {
		if answers[i].SessionID == sessionID {
			return &answers[i]
		}
	}
	return nil
}

func schemaAsk() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"message":        map[string]any{"type": "string", "description": "Question to send to sci-bot"},
			"lang":           map[string]any{"type": "string", "description": "Language code (default: en)"},
			"popularScience": map[string]any{"type": "boolean", "description": "Toggle popular science mode"},
			"timeoutSeconds": map[string]any{"type": "integer", "description": "Optional request timeout override"},
		},
		"required": []string{"message"},
	}
}

func schemaReply() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"conversationId": map[string]any{"type": "string"},
			"message":        map[string]any{"type": "string"},
			"lang":           map[string]any{"type": "string"},
			"popularScience": map[string]any{"type": "boolean"},
			"timeoutSeconds": map[string]any{"type": "integer"},
		},
		"required": []string{"conversationId", "message"},
	}
}

func schemaGetAnswer() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"conversationId": map[string]any{"type": "string"},
			"handle":         map[string]any{"type": "string"},
			"sessionId":      map[string]any{"type": "string"},
		},
	}
}

func schemaListRecent() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"lang":   map[string]any{"type": "string"},
			"offset": map[string]any{"type": "integer"},
			"limit":  map[string]any{"type": "integer"},
		},
	}
}
