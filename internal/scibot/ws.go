package scibot

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type AskParams struct {
	Message        string
	Lang           string
	PopularScience bool
	FollowUp       bool
}

type ToolEvent struct {
	Kind  string `json:"kind"`
	Tool  string `json:"tool"`
	Query string `json:"query,omitempty"`
	DOI   string `json:"doi,omitempty"`
}

type TurnResult struct {
	SessionID   string      `json:"sessionId,omitempty"`
	Handle      string      `json:"handle,omitempty"`
	QuestionID  string      `json:"questionId,omitempty"`
	ConvID      string      `json:"convId,omitempty"`
	Answer      string      `json:"answer"`
	Thinking    string      `json:"thinking,omitempty"`
	Tools       []ToolEvent `json:"tools,omitempty"`
	Done        WSDoneFrame `json:"done"`
	IsCompleted bool        `json:"isCompleted"`
}

type Conversation struct {
	client      *Client
	conn        *websocket.Conn
	connMu      sync.Mutex
	turnMu      sync.Mutex
	events      chan WSEvent
	errs        chan error
	done        chan struct{}
	closeOnce   sync.Once
	doneOnce    sync.Once
	subscribed  bool
	lastSession string
}

func DialConversation(ctx context.Context, client *Client) (*Conversation, error) {
	return dialConversation(ctx, client, "")
}

func dialConversation(ctx context.Context, client *Client, rawQuery string) (*Conversation, error) {
	baseURL, err := url.Parse(client.BaseURL())
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}

	wsScheme := "wss"
	if baseURL.Scheme == "http" {
		wsScheme = "ws"
	}
	wsURL := &url.URL{
		Scheme:   wsScheme,
		Host:     baseURL.Host,
		Path:     "/",
		RawQuery: rawQuery,
	}

	header := http.Header{}
	header.Set("Origin", client.BaseURL())
	header.Set("User-Agent", defaultUserAgent)
	header.Set("Accept", "*/*")

	if client.HTTPClient().Jar != nil {
		cookies := client.HTTPClient().Jar.Cookies(wsURL)
		if len(cookies) == 0 {
			// Fall back to base URL cookie scope.
			if u, err := url.Parse(client.BaseURL() + "/"); err == nil {
				cookies = client.HTTPClient().Jar.Cookies(u)
			}
		}
		if len(cookies) > 0 {
			parts := make([]string, 0, len(cookies))
			for _, c := range cookies {
				parts = append(parts, c.Name+"="+c.Value)
			}
			header.Set("Cookie", strings.Join(parts, "; "))
		}
	}

	dialer := websocket.Dialer{
		HandshakeTimeout:  15 * time.Second,
		EnableCompression: true,
	}

	conn, resp, err := dialer.DialContext(ctx, wsURL.String(), header)
	if err != nil {
		if resp != nil {
			return nil, fmt.Errorf("websocket dial failed status=%d: %w", resp.StatusCode, err)
		}
		return nil, fmt.Errorf("websocket dial failed: %w", err)
	}

	c := &Conversation{
		client: client,
		conn:   conn,
		events: make(chan WSEvent, 4096),
		errs:   make(chan error, 1),
		done:   make(chan struct{}),
	}
	go c.readLoop()
	return c, nil
}

func (c *Conversation) Ask(ctx context.Context, params AskParams) (*TurnResult, error) {
	if strings.TrimSpace(params.Message) == "" {
		return nil, fmt.Errorf("message is required")
	}
	if params.Lang == "" {
		params.Lang = "en"
	}

	c.turnMu.Lock()
	defer c.turnMu.Unlock()

	if !c.subscribed {
		if err := c.sendJSON(ctx, WSSubscribeMessage{
			Type: "pq_recent_subscribe",
			Lang: params.Lang,
		}); err != nil {
			return nil, err
		}
		c.subscribed = true
	}

	msgType := "chat"
	if params.FollowUp {
		msgType = "conversation"
	}
	outbound := WSChatMessage{
		Type:           msgType,
		Message:        params.Message,
		Lang:           params.Lang,
		PopularScience: params.PopularScience,
	}
	if params.FollowUp {
		outbound.Lang = ""
	}
	if err := c.sendJSON(ctx, outbound); err != nil {
		return nil, err
	}

	return c.awaitTurn(ctx, params)
}

func (c *Conversation) awaitTurn(ctx context.Context, params AskParams) (*TurnResult, error) {
	result := &TurnResult{
		Tools: make([]ToolEvent, 0, 8),
	}
	var answerBuilder strings.Builder
	var thinkingBuilder strings.Builder

	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.done:
			return nil, fmt.Errorf("conversation socket closed")
		case err := <-c.errs:
			return nil, err
		case ev := <-c.events:
			switch ev.FrameType {
			case "session":
				if ev.Session != nil && ev.Session.SessionID != "" {
					result.SessionID = ev.Session.SessionID
					c.lastSession = ev.Session.SessionID
				}
			case "question_handle":
				if ev.Handle != nil {
					result.Handle = ev.Handle.Handle
					result.QuestionID = ev.Handle.QuestionID
				}
			case "conversation_started":
				if ev.ConvStart != nil {
					result.ConvID = ev.ConvStart.ConvID
					if ev.ConvStart.Handle != "" {
						result.Handle = ev.ConvStart.Handle
					}
				}
			case "thinking", "thinking_start":
				if ev.Thinking != nil {
					thinkingBuilder.WriteString(ev.Thinking.Text)
				}
			case "content":
				if ev.Content != nil {
					answerBuilder.WriteString(ev.Content.Text)
				}
			case "tool_start":
				if ev.ToolStart != nil {
					result.Tools = append(result.Tools, ToolEvent{
						Kind:  "start",
						Tool:  ev.ToolStart.Tool,
						Query: ev.ToolStart.Query,
						DOI:   ev.ToolStart.DOI,
					})
				}
			case "tool_end":
				if ev.ToolEnd != nil {
					result.Tools = append(result.Tools, ToolEvent{
						Kind:  "end",
						Tool:  ev.ToolEnd.Tool,
						Query: ev.ToolEnd.Query,
						DOI:   ev.ToolEnd.DOI,
					})
				}
			case "queue_redirect":
				if params.FollowUp {
					return nil, fmt.Errorf("received queue_redirect on follow-up turn")
				}
				queued, err := c.handleQueueRedirect(ctx, params)
				if err != nil {
					return nil, err
				}
				return queued, nil
			case "error":
				msg := "sci-bot returned error"
				if ev.Error != nil {
					if ev.Error.Message != "" {
						msg = ev.Error.Message
					} else if ev.Error.Error != "" {
						msg = ev.Error.Error
					} else if ev.Error.ErrorReason != "" {
						msg = ev.Error.ErrorReason
					} else if ev.Error.Status != "" {
						msg = ev.Error.Status
					}
				}
				return nil, fmt.Errorf("%s", msg)
			case "done":
				if ev.Done == nil {
					continue
				}
				result.Done = *ev.Done
				result.Answer = strings.TrimSpace(answerBuilder.String())
				result.Thinking = strings.TrimSpace(thinkingBuilder.String())
				if result.SessionID == "" {
					result.SessionID = c.lastSession
				}
				result.IsCompleted = true
				return result, nil
			default:
				// ignore non-turn events such as token updates and pq_recent notifications
			}
		}
	}
}

func (c *Conversation) handleQueueRedirect(ctx context.Context, params AskParams) (*TurnResult, error) {
	// Close the current question worker socket; the site reconnects via /?queue=1.
	_ = c.Close()

	queueConv, err := dialConversation(ctx, c.client, "queue=1")
	if err != nil {
		return nil, fmt.Errorf("dial queue websocket: %w", err)
	}
	defer queueConv.Close()

	if err := queueConv.sendJSON(ctx, WSQueueJoinMessage{
		Type:           "queue_join",
		Question:       params.Message,
		Lang:           params.Lang,
		PopularScience: params.PopularScience,
	}); err != nil {
		return nil, fmt.Errorf("queue_join: %w", err)
	}

	var ready *WSQueueReadyFrame
	for ready == nil {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-queueConv.done:
			return nil, fmt.Errorf("queue socket closed before ready")
		case err := <-queueConv.errs:
			return nil, fmt.Errorf("queue socket: %w", err)
		case ev := <-queueConv.events:
			switch ev.FrameType {
			case "queue_ready":
				ready = ev.QueueReady
			case "queue_expired":
				return nil, fmt.Errorf("queue position expired")
			case "queue_cancelled":
				return nil, fmt.Errorf("queue wait cancelled")
			case "queue_verify":
				return nil, fmt.Errorf("queue requires browser verification/PoW which this client cannot complete")
			case "error":
				msg := "queue error"
				if ev.Error != nil && (ev.Error.Message != "" || ev.Error.Error != "") {
					if ev.Error.Message != "" {
						msg = ev.Error.Message
					} else {
						msg = ev.Error.Error
					}
				}
				return nil, fmt.Errorf("%s", msg)
			case "queue_position", "queue_verified":
				// keep waiting
			default:
				// ignore
			}
		}
	}
	if ready == nil || strings.TrimSpace(ready.QueueToken) == "" {
		return nil, fmt.Errorf("queue_ready missing queueToken")
	}

	questionWS, err := dialConversation(ctx, c.client, "qt="+url.QueryEscape(ready.QueueToken))
	if err != nil {
		return nil, fmt.Errorf("dial queued question websocket: %w", err)
	}

	// Adopt the new socket as this conversation's connection.
	c.conn = questionWS.conn
	c.events = questionWS.events
	c.errs = questionWS.errs
	c.done = questionWS.done
	c.closeOnce = sync.Once{}
	c.doneOnce = sync.Once{}
	c.subscribed = false
	c.lastSession = ""

	chat := WSChatMessage{
		Type:           "chat",
		Message:        params.Message,
		Lang:           params.Lang,
		PopularScience: params.PopularScience,
		QueueToken:     ready.QueueToken,
		EnqueuedAt:     ready.EnqueuedAt,
	}
	if err := c.sendJSON(ctx, chat); err != nil {
		return nil, fmt.Errorf("send queued chat: %w", err)
	}
	return c.awaitTurn(ctx, params)
}

func (c *Conversation) Close() error {
	var closeErr error
	c.closeOnce.Do(func() {
		c.closeDone()
		closeErr = c.conn.Close()
	})
	return closeErr
}

func (c *Conversation) sendJSON(ctx context.Context, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal ws payload: %w", err)
	}

	c.connMu.Lock()
	defer c.connMu.Unlock()
	if err := c.conn.SetWriteDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return err
	}
	if err := c.conn.WriteMessage(websocket.TextMessage, raw); err != nil {
		return fmt.Errorf("write websocket frame: %w", err)
	}
	return nil
}

func (c *Conversation) readLoop() {
	defer c.closeDone()
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			select {
			case c.errs <- fmt.Errorf("read websocket frame: %w", err):
			default:
			}
			return
		}

		ev, err := decodeWSEvent(raw)
		if err != nil {
			// drop malformed frames, keep the socket alive
			continue
		}
		select {
		case c.events <- ev:
		case <-c.done:
			return
		}
	}
}

func (c *Conversation) closeDone() {
	c.doneOnce.Do(func() {
		close(c.done)
	})
}

func decodeWSEvent(raw []byte) (WSEvent, error) {
	var base WSFrame
	if err := json.Unmarshal(raw, &base); err != nil {
		return WSEvent{}, err
	}
	event := WSEvent{
		Raw:       append([]byte(nil), raw...),
		FrameType: base.Type,
	}

	switch base.Type {
	case "session":
		var payload WSSessionFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Session = &payload
	case "question_handle":
		var payload WSQuestionHandleFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Handle = &payload
	case "conversation_started":
		var payload WSConversationStartedFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.ConvStart = &payload
	case "thinking":
		var payload WSTextFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Thinking = &payload
	case "thinking_start":
		var payload WSTextFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Thinking = &payload
	case "content":
		var payload WSTextFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Content = &payload
	case "tool_start":
		var payload WSToolFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.ToolStart = &payload
	case "tool_end":
		var payload WSToolFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.ToolEnd = &payload
	case "queue_ready":
		var payload WSQueueReadyFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.QueueReady = &payload
	case "queue_position":
		var payload WSQueuePositionFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.QueuePos = &payload
	case "error":
		var payload WSErrorFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Error = &payload
	case "done":
		var payload WSDoneFrame
		if err := json.Unmarshal(raw, &payload); err != nil {
			return WSEvent{}, err
		}
		event.Done = &payload
	default:
		event.Unknown = &WSUnknownFrame{
			Type: base.Type,
			Raw:  append([]byte(nil), raw...),
		}
	}
	return event, nil
}
