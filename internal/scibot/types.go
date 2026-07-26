package scibot

import "time"

type LoginResponse struct {
	OK       bool   `json:"ok"`
	Username string `json:"username"`
}

type SimpleOKResponse struct {
	OK bool `json:"ok"`
}

type QueueCountResponse struct {
	Queue int `json:"queue"`
	Busy  int `json:"busy"`
	Slots int `json:"slots"`
	// Count is retained for older callers; mirrors Queue.
	Count int `json:"count,omitempty"`
}

type BalanceResponse struct {
	Tokens int64 `json:"tokens"`
}

type UserSettingsResponse struct {
	OK       bool           `json:"ok"`
	Settings UserSettings   `json:"settings"`
	Defaults UserSettings   `json:"defaults"`
	Country  string         `json:"country"`
	Extra    map[string]any `json:"-"`
}

type UserSettings struct {
	MinReferences   int    `json:"minReferences,omitempty"`
	CiteFormat      string `json:"citeFormat,omitempty"`
	AnswerLang      string `json:"answerLanguage,omitempty"`
	LetterAnimation bool   `json:"letterAnimation,omitempty"`
	ShowReasoning   bool   `json:"showReasoning,omitempty"`
	AutoScroll      bool   `json:"autoScroll,omitempty"`
	MaxSpeed        bool   `json:"maxSpeed,omitempty"`
	PublicByDefault bool   `json:"publicByDefault,omitempty"`
}

type ConversationsResponse struct {
	Conversations []ConversationSummary `json:"conversations"`
}

type ConversationSummary struct {
	ID          string         `json:"_id"`
	UserID      string         `json:"userId,omitempty"`
	Handle      string         `json:"handle"`
	Title       string         `json:"title"`
	TotalTokens int            `json:"totalTokens,omitempty"`
	TurnCount   int            `json:"turnCount,omitempty"`
	Status      string         `json:"status,omitempty"`
	Private     bool           `json:"private,omitempty"`
	CreatedAt   string         `json:"createdAt,omitempty"`
	UpdatedAt   string         `json:"updatedAt,omitempty"`
	Articles    map[string]any `json:"articles,omitempty"`
}

type ConversationDetailResponse struct {
	OK           bool               `json:"ok"`
	Conversation ConversationDetail `json:"conversation"`
}

type ConversationDetail struct {
	ID        string                `json:"_id"`
	UserID    string                `json:"userId,omitempty"`
	Handle    string                `json:"handle"`
	Title     string                `json:"title"`
	Messages  []ConversationMessage `json:"messages"`
	Status    string                `json:"status,omitempty"`
	Private   bool                  `json:"private,omitempty"`
	CreatedAt string                `json:"createdAt,omitempty"`
	UpdatedAt string                `json:"updatedAt,omitempty"`
}

type ConversationMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type TokenHistoryResponse struct {
	History []TokenHistoryEntry `json:"history"`
}

type TokenHistoryEntry struct {
	Type     string `json:"type"`
	Amount   int64  `json:"amount"`
	Balance  int64  `json:"balance"`
	Question string `json:"question,omitempty"`
	Handle   string `json:"handle,omitempty"`
	Date     string `json:"date,omitempty"`
	Reason   string `json:"reason,omitempty"`
}

type QuestionStatusResponse struct {
	OK       bool   `json:"ok"`
	Status   string `json:"status,omitempty"`
	Question string `json:"question,omitempty"`
	Handle   string `json:"handle,omitempty"`
}

type PublicQuestionsResponse struct {
	OK        bool             `json:"ok"`
	Answering []map[string]any `json:"answering,omitempty"`
	Waiting   []map[string]any `json:"waiting,omitempty"`
	Recent    []map[string]any `json:"recent,omitempty"`
	Raw       map[string]any   `json:"-"`
}

type HandleActionRequest struct {
	ID     string `json:"id,omitempty"`
	Handle string `json:"handle,omitempty"`
}

type ShareFinalizationResponse struct {
	OK              bool   `json:"ok"`
	PopSci          bool   `json:"popSci,omitempty"`
	NeedsRefsSynth  bool   `json:"needsRefsSynth,omitempty"`
	WasDeduplicated bool   `json:"wasDeduplicated,omitempty"`
	Status          string `json:"status,omitempty"`
}

type MyActiveResponse struct {
	Generating      []Answer `json:"generating"`
	Answered        []Answer `json:"answered"`
	GeneratingConvs int      `json:"generatingConvs"`
}

type RecentAnswersResponse struct {
	OK    bool          `json:"ok"`
	Items []RecentEntry `json:"items"`
}

type RecentEntry struct {
	Handle     string `json:"handle"`
	Question   string `json:"question"`
	AnsweredAt string `json:"answeredAt"`
	Language   string `json:"language"`
	Topic      string `json:"topic"`
}

type Answer struct {
	ID              string           `json:"_id"`
	Question        string           `json:"question"`
	SessionID       string           `json:"sessionId"`
	PrivateHandle   string           `json:"privateHandle"`
	Status          string           `json:"status"`
	StartedAt       string           `json:"startedAt"`
	AnsweredAt      string           `json:"answeredAt,omitempty"`
	Topic           string           `json:"topic,omitempty"`
	COT             string           `json:"cot,omitempty"`
	TurnTime        float64          `json:"duration,omitempty"`
	InputTokens     int              `json:"inputTokens,omitempty"`
	OutputTokens    int              `json:"outputTokens,omitempty"`
	Language        string           `json:"language,omitempty"`
	References      AnswerReferences `json:"references,omitempty"`
	RawReferences   map[string]int   `json:"refTokens,omitempty"`
	ProviderName    string           `json:"providerName,omitempty"`
	ProvidersUsed   []string         `json:"providersUsed,omitempty"`
	CreatedAtParsed time.Time        `json:"-"`
	Metadata        map[string]any   `json:"-"`
}

type AnswerReferences struct {
	Number int             `json:"number"`
	Array  []AnswerRefItem `json:"array"`
}

type AnswerRefItem struct {
	Num  int    `json:"num"`
	DOI  string `json:"doi"`
	Text string `json:"text"`
}

type EndpointsStatusResponse struct {
	OK        bool `json:"ok"`
	Available bool `json:"available"`
}
