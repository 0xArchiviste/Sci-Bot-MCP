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
	Count int `json:"count"`
}

type UserSettingsResponse struct {
	OK       bool           `json:"ok"`
	Settings UserSettings   `json:"settings"`
	Defaults UserSettings   `json:"defaults"`
	Country  string         `json:"country"`
	Extra    map[string]any `json:"-"`
}

type UserSettings struct {
	MinReferences int    `json:"minReferences,omitempty"`
	CiteFormat    string `json:"citeFormat,omitempty"`
	AnswerLang    string `json:"answerLanguage,omitempty"`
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
