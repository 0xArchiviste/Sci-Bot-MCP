package scibot

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

const defaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36"

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string) (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("create cookie jar: %w", err)
	}

	baseURL = strings.TrimRight(baseURL, "/")
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
			Jar:     jar,
		},
	}, nil
}

func (c *Client) BaseURL() string {
	return c.baseURL
}

func (c *Client) HTTPClient() *http.Client {
	return c.httpClient
}

func (c *Client) Bootstrap(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/", nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Referer", c.baseURL+"/")
	req.Header.Set("Origin", c.baseURL)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("bootstrap request: %w", err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 400 {
		return fmt.Errorf("bootstrap failed with status %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) Login(ctx context.Context, username, password string) (*LoginResponse, error) {
	payload := map[string]string{
		"username": username,
		"password": password,
	}
	var out LoginResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/login", payload, &out); err != nil {
		return nil, err
	}
	if !out.OK {
		return nil, fmt.Errorf("login failed: %s", out.Username)
	}
	return &out, nil
}

func (c *Client) Logout(ctx context.Context) (*SimpleOKResponse, error) {
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/logout", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) QueueCount(ctx context.Context) (*QueueCountResponse, error) {
	var out QueueCountResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/queue/count", nil, &out); err != nil {
		return nil, err
	}
	if out.Count == 0 && out.Queue != 0 {
		out.Count = out.Queue
	}
	return &out, nil
}

func (c *Client) Balance(ctx context.Context) (*BalanceResponse, error) {
	var out BalanceResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/balance", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Conversations(ctx context.Context) (*ConversationsResponse, error) {
	var out ConversationsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/conversations", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Conversation(ctx context.Context, id string) (*ConversationDetailResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("conversation id is required")
	}
	var out ConversationDetailResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/conversation/"+url.PathEscape(id), nil, &out); err != nil {
		return nil, err
	}
	if !out.OK {
		return nil, fmt.Errorf("conversation %q not found", id)
	}
	return &out, nil
}

func (c *Client) TokenHistory(ctx context.Context) (*TokenHistoryResponse, error) {
	var out TokenHistoryResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/token-history", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) QuestionStatus(ctx context.Context, handle string) (*QuestionStatusResponse, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("handle is required")
	}
	path := fmt.Sprintf("/api/question-status?handle=%s", url.QueryEscape(handle))
	var out QuestionStatusResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	if !out.OK {
		return nil, fmt.Errorf("question status unavailable for handle %q", handle)
	}
	return &out, nil
}

func (c *Client) PublicQuestions(ctx context.Context) (*PublicQuestionsResponse, error) {
	var out PublicQuestionsResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/public-questions", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CancelQuestion(ctx context.Context, id, handle string) (*SimpleOKResponse, error) {
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/cancel-question", HandleActionRequest{ID: id, Handle: handle}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) MakePublic(ctx context.Context, id, handle string) (*SimpleOKResponse, error) {
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/make-public", HandleActionRequest{ID: id, Handle: handle}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) MakePrivate(ctx context.Context, id, handle string) (*SimpleOKResponse, error) {
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/make-private", HandleActionRequest{ID: id, Handle: handle}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteQuestion(ctx context.Context, id string) (*SimpleOKResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/delete-question", map[string]string{"id": id}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteConversation(ctx context.Context, id string) (*SimpleOKResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/delete-conversation", map[string]string{"id": id}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ShareConversation(ctx context.Context, id string) (*SimpleOKResponse, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, fmt.Errorf("id is required")
	}
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/share-conversation", map[string]string{"id": id}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) EndpointsStatus(ctx context.Context) (*EndpointsStatusResponse, error) {
	var out EndpointsStatusResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/endpoints-status?registered=1", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) MyActive(ctx context.Context) (*MyActiveResponse, error) {
	var out MyActiveResponse
	if err := c.doJSON(ctx, http.MethodGet, "/api/my-active", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RecentAnswers(ctx context.Context, lang string, offset, limit int) (*RecentAnswersResponse, error) {
	if lang == "" {
		lang = "en"
	}
	if limit <= 0 {
		limit = 32
	}
	path := fmt.Sprintf("/api/recent-answers?lang=%s&offset=%d&limit=%d", url.QueryEscape(lang), offset, limit)
	var out RecentAnswersResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UserSettings(ctx context.Context, uiLang string) (*UserSettingsResponse, error) {
	if uiLang == "" {
		uiLang = "en"
	}
	path := fmt.Sprintf("/api/user-settings?uiLang=%s", url.QueryEscape(uiLang))
	var out UserSettingsResponse
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UpdateUserSettings(ctx context.Context, patch map[string]any) (*SimpleOKResponse, error) {
	var out SimpleOKResponse
	if err := c.doJSON(ctx, http.MethodPost, "/api/user-settings", patch, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) FinalizeShare(ctx context.Context, handle string) (*ShareFinalizationResponse, error) {
	handle = strings.TrimSpace(handle)
	if handle == "" {
		return nil, fmt.Errorf("handle is required")
	}
	path := fmt.Sprintf("/api/share/%s/finalization", url.PathEscape(handle))
	var out ShareFinalizationResponse
	// Site uses GET for finalization status/completion probe.
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetAnswerByHandle(ctx context.Context, handle string) (*Answer, error) {
	active, err := c.MyActive(ctx)
	if err != nil {
		return nil, err
	}
	if ans := findByHandle(active.Generating, handle); ans != nil {
		return ans, nil
	}
	if ans := findByHandle(active.Answered, handle); ans != nil {
		return ans, nil
	}
	return nil, fmt.Errorf("handle %q not found in active/answered set", handle)
}

func findByHandle(answers []Answer, handle string) *Answer {
	for i := range answers {
		if answers[i].PrivateHandle == handle {
			return &answers[i]
		}
	}
	return nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, in any, out any) error {
	var body io.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		body = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return fmt.Errorf("build request %s %s: %w", method, path, err)
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Origin", c.baseURL)
	req.Header.Set("Referer", c.baseURL+"/")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s failed: %w", method, path, err)
	}
	defer resp.Body.Close()

	rawResp, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response %s %s: %w", method, path, err)
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s %s failed with status %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(rawResp)))
	}

	if out == nil || len(rawResp) == 0 {
		return nil
	}
	if err := json.Unmarshal(rawResp, out); err != nil {
		return fmt.Errorf("decode response %s %s: %w", method, path, err)
	}
	return nil
}
