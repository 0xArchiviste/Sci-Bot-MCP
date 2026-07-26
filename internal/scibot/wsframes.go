package scibot

import "encoding/json"

type WSFrame struct {
	Type string `json:"type"`
}

type WSSubscribeMessage struct {
	Type string `json:"type"`
	Lang string `json:"lang"`
}

type WSChatMessage struct {
	Type           string `json:"type"`
	Message        string `json:"message"`
	Lang           string `json:"lang,omitempty"`
	PopularScience bool   `json:"popularScience"`
	QueueToken     string `json:"queueToken,omitempty"`
	EnqueuedAt     any    `json:"enqueuedAt,omitempty"`
	ResumeHandle   string `json:"resumeHandle,omitempty"`
	Retry          bool   `json:"retry,omitempty"`
}

type WSQueueJoinMessage struct {
	Type           string `json:"type"`
	Question       string `json:"question"`
	Lang           string `json:"lang,omitempty"`
	PopularScience bool   `json:"popularScience"`
}

type WSQueueReadyFrame struct {
	Type       string `json:"type"`
	Question   string `json:"question,omitempty"`
	QueueToken string `json:"queueToken"`
	EnqueuedAt any    `json:"enqueuedAt,omitempty"`
}

type WSQueuePositionFrame struct {
	Type        string `json:"type"`
	Position    int    `json:"position,omitempty"`
	WaitSeconds int    `json:"waitSeconds,omitempty"`
	Secret      string `json:"secret,omitempty"`
}

type WSErrorFrame struct {
	Type        string `json:"type"`
	Message     string `json:"message,omitempty"`
	Error       string `json:"error,omitempty"`
	ErrorReason string `json:"errorReason,omitempty"`
	Status      string `json:"status,omitempty"`
}

type WSSessionFrame struct {
	Type      string `json:"type"`
	SessionID string `json:"sessionId"`
}

type WSQuestionHandleFrame struct {
	Type       string `json:"type"`
	Handle     string `json:"handle"`
	QuestionID string `json:"questionId"`
}

type WSConversationStartedFrame struct {
	Type   string `json:"type"`
	ConvID string `json:"convId"`
	Handle string `json:"handle"`
}

type WSTextFrame struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type WSToolFrame struct {
	Type  string         `json:"type"`
	Tool  string         `json:"tool"`
	Query string         `json:"query,omitempty"`
	DOI   string         `json:"doi,omitempty"`
	Raw   map[string]any `json:"-"`
}

type WSDoneFrame struct {
	Type           string  `json:"type"`
	Cancelled      bool    `json:"cancelled"`
	TimedOut       bool    `json:"timedOut"`
	Status         string  `json:"status,omitempty"`
	TurnTokens     int     `json:"turnTokens,omitempty"`
	TurnTime       float64 `json:"turnTime,omitempty"`
	IsConversation bool    `json:"isConversation,omitempty"`
	Retryable      bool    `json:"retryable,omitempty"`
}

type WSUnknownFrame struct {
	Type string
	Raw  json.RawMessage
}

type WSEvent struct {
	Raw        json.RawMessage
	FrameType  string
	Session    *WSSessionFrame
	Handle     *WSQuestionHandleFrame
	ConvStart  *WSConversationStartedFrame
	Thinking   *WSTextFrame
	Content    *WSTextFrame
	ToolStart  *WSToolFrame
	ToolEnd    *WSToolFrame
	Done       *WSDoneFrame
	QueueReady *WSQueueReadyFrame
	QueuePos   *WSQueuePositionFrame
	Error      *WSErrorFrame
	Unknown    *WSUnknownFrame
}
