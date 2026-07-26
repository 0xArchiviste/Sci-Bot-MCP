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

type getConversationInput struct {
	ID string `json:"id"`
}

type handleActionInput struct {
	ID     string `json:"id,omitempty"`
	Handle string `json:"handle,omitempty"`
}

type questionStatusInput struct {
	Handle string `json:"handle"`
}

type updateSettingsInput struct {
	MinReferences   *int    `json:"minReferences,omitempty"`
	CiteFormat      *string `json:"citeFormat,omitempty"`
	AnswerLanguage  *string `json:"answerLanguage,omitempty"`
	LetterAnimation *bool   `json:"letterAnimation,omitempty"`
	ShowReasoning   *bool   `json:"showReasoning,omitempty"`
	AutoScroll      *bool   `json:"autoScroll,omitempty"`
	MaxSpeed        *bool   `json:"maxSpeed,omitempty"`
	PublicByDefault *bool   `json:"publicByDefault,omitempty"`
	UILang          string  `json:"uiLang,omitempty"`
}

type getSettingsInput struct {
	UILang string `json:"uiLang,omitempty"`
}

type idInput struct {
	ID string `json:"id"`
}

type finalizeShareInput struct {
	Handle string `json:"handle"`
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
			Description: "Fetch current queue depth (queue/busy/slots).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handleQueueCount,
		},
		{
			Name:        "scibot_balance",
			Description: "Fetch current token balance.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handleBalance,
		},
		{
			Name:        "scibot_get_settings",
			Description: "Fetch user settings (minReferences, citeFormat, answerLanguage, maxSpeed, etc).",
			InputSchema: schemaGetSettings(),
			Handler:     r.handleGetSettings,
		},
		{
			Name:        "scibot_update_settings",
			Description: "Update user settings. Only provided fields are patched.",
			InputSchema: schemaUpdateSettings(),
			Handler:     r.handleUpdateSettings,
		},
		{
			Name:        "scibot_list_conversations",
			Description: "List saved multi-turn conversations from /api/conversations.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handleListConversations,
		},
		{
			Name:        "scibot_get_conversation",
			Description: "Fetch a conversation and its messages by conversation _id.",
			InputSchema: schemaID("id", "Conversation _id from scibot_list_conversations"),
			Handler:     r.handleGetConversation,
		},
		{
			Name:        "scibot_question_status",
			Description: "Check question status by private/public handle.",
			InputSchema: schemaHandle(),
			Handler:     r.handleQuestionStatus,
		},
		{
			Name:        "scibot_token_history",
			Description: "Fetch token deduction/top-up history.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handleTokenHistory,
		},
		{
			Name:        "scibot_public_questions",
			Description: "Fetch the public queue/answering board.",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
			Handler:     r.handlePublicQuestions,
		},
		{
			Name:        "scibot_cancel_question",
			Description: "Cancel a generating question by id/handle.",
			InputSchema: schemaHandleAction(),
			Handler:     r.handleCancelQuestion,
		},
		{
			Name:        "scibot_make_public",
			Description: "Make a question answer public/shareable.",
			InputSchema: schemaHandleAction(),
			Handler:     r.handleMakePublic,
		},
		{
			Name:        "scibot_make_private",
			Description: "Make a question answer private.",
			InputSchema: schemaHandleAction(),
			Handler:     r.handleMakePrivate,
		},
		{
			Name:        "scibot_share_conversation",
			Description: "Share a multi-turn conversation (make public).",
			InputSchema: schemaID("id", "Conversation _id"),
			Handler:     r.handleShareConversation,
		},
		{
			Name:        "scibot_finalize_share",
			Description: "Probe share finalization status for a handle.",
			InputSchema: schemaHandle(),
			Handler:     r.handleFinalizeShare,
		},
		{
			Name:        "scibot_delete_question",
			Description: "Delete a saved question by id.",
			InputSchema: schemaID("id", "Question _id"),
			Handler:     r.handleDeleteQuestion,
		},
		{
			Name:        "scibot_delete_conversation",
			Description: "Delete a saved conversation by id.",
			InputSchema: schemaID("id", "Conversation _id"),
			Handler:     r.handleDeleteConversation,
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

func (r *Registry) handleBalance(ctx context.Context, _ json.RawMessage) (any, error) {
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.Balance(ctx)
}

func (r *Registry) handleGetSettings(ctx context.Context, args json.RawMessage) (any, error) {
	var in getSettingsInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.UserSettings(ctx, in.UILang)
}

func (r *Registry) handleUpdateSettings(ctx context.Context, args json.RawMessage) (any, error) {
	var in updateSettingsInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	patch := map[string]any{}
	if in.MinReferences != nil {
		patch["minReferences"] = *in.MinReferences
	}
	if in.CiteFormat != nil {
		patch["citeFormat"] = *in.CiteFormat
	}
	if in.AnswerLanguage != nil {
		patch["answerLanguage"] = *in.AnswerLanguage
	}
	if in.LetterAnimation != nil {
		patch["letterAnimation"] = *in.LetterAnimation
	}
	if in.ShowReasoning != nil {
		patch["showReasoning"] = *in.ShowReasoning
	}
	if in.AutoScroll != nil {
		patch["autoScroll"] = *in.AutoScroll
	}
	if in.MaxSpeed != nil {
		patch["maxSpeed"] = *in.MaxSpeed
	}
	if in.PublicByDefault != nil {
		patch["publicByDefault"] = *in.PublicByDefault
	}
	if len(patch) == 0 {
		return nil, fmt.Errorf("provide at least one settings field to update")
	}
	if _, err := r.client.UpdateUserSettings(ctx, patch); err != nil {
		return nil, err
	}
	return r.client.UserSettings(ctx, in.UILang)
}

func (r *Registry) handleListConversations(ctx context.Context, _ json.RawMessage) (any, error) {
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.Conversations(ctx)
}

func (r *Registry) handleGetConversation(ctx context.Context, args json.RawMessage) (any, error) {
	var in getConversationInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" {
		return nil, fmt.Errorf("id is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.Conversation(ctx, in.ID)
}

func (r *Registry) handleQuestionStatus(ctx context.Context, args json.RawMessage) (any, error) {
	var in questionStatusInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Handle) == "" {
		return nil, fmt.Errorf("handle is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.QuestionStatus(ctx, in.Handle)
}

func (r *Registry) handleTokenHistory(ctx context.Context, _ json.RawMessage) (any, error) {
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.TokenHistory(ctx)
}

func (r *Registry) handlePublicQuestions(ctx context.Context, _ json.RawMessage) (any, error) {
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.PublicQuestions(ctx)
}

func (r *Registry) handleCancelQuestion(ctx context.Context, args json.RawMessage) (any, error) {
	var in handleActionInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" && strings.TrimSpace(in.Handle) == "" {
		return nil, fmt.Errorf("id or handle is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.CancelQuestion(ctx, in.ID, in.Handle)
}

func (r *Registry) handleMakePublic(ctx context.Context, args json.RawMessage) (any, error) {
	var in handleActionInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" && strings.TrimSpace(in.Handle) == "" {
		return nil, fmt.Errorf("id or handle is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.MakePublic(ctx, in.ID, in.Handle)
}

func (r *Registry) handleMakePrivate(ctx context.Context, args json.RawMessage) (any, error) {
	var in handleActionInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" && strings.TrimSpace(in.Handle) == "" {
		return nil, fmt.Errorf("id or handle is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.MakePrivate(ctx, in.ID, in.Handle)
}

func (r *Registry) handleShareConversation(ctx context.Context, args json.RawMessage) (any, error) {
	var in idInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" {
		return nil, fmt.Errorf("id is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.ShareConversation(ctx, in.ID)
}

func (r *Registry) handleFinalizeShare(ctx context.Context, args json.RawMessage) (any, error) {
	var in finalizeShareInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Handle) == "" {
		return nil, fmt.Errorf("handle is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.FinalizeShare(ctx, in.Handle)
}

func (r *Registry) handleDeleteQuestion(ctx context.Context, args json.RawMessage) (any, error) {
	var in idInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" {
		return nil, fmt.Errorf("id is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.DeleteQuestion(ctx, in.ID)
}

func (r *Registry) handleDeleteConversation(ctx context.Context, args json.RawMessage) (any, error) {
	var in idInput
	if err := decodeArgs(args, &in); err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ID) == "" {
		return nil, fmt.Errorf("id is required")
	}
	if err := r.ensureLoggedIn(ctx); err != nil {
		return nil, err
	}
	return r.client.DeleteConversation(ctx, in.ID)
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

func schemaGetSettings() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"uiLang": map[string]any{"type": "string", "description": "UI language for localized defaults (default: en)"},
		},
	}
}

func schemaUpdateSettings() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"minReferences":   map[string]any{"type": "integer"},
			"citeFormat":      map[string]any{"type": "string", "description": "topic|gost|mla|ama|cse|ieee|acs|gsa|aip|aps|cep"},
			"answerLanguage":  map[string]any{"type": "string", "description": "auto|en|es|fr|de|..."},
			"letterAnimation": map[string]any{"type": "boolean"},
			"showReasoning":   map[string]any{"type": "boolean"},
			"autoScroll":      map[string]any{"type": "boolean"},
			"maxSpeed":        map[string]any{"type": "boolean"},
			"publicByDefault": map[string]any{"type": "boolean"},
			"uiLang":          map[string]any{"type": "string"},
		},
	}
}

func schemaHandle() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"handle": map[string]any{"type": "string"},
		},
		"required": []string{"handle"},
	}
}

func schemaHandleAction() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id":     map[string]any{"type": "string"},
			"handle": map[string]any{"type": "string"},
		},
	}
}

func schemaID(name, description string) map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			name: map[string]any{"type": "string", "description": description},
		},
		"required": []string{name},
	}
}
