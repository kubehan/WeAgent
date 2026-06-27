package wework

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hanwei/weagent/internal/config"
	"github.com/hanwei/weagent/internal/types"
)

const (
	wsURL                  = "wss://openws.work.weixin.qq.com"
	heartbeatInterval      = 30 * time.Second
	maxMissedPong          = 2
	defaultReconnectDelay  = 1 * time.Second
	maxReconnectDelay      = 30 * time.Second
	writeTimeout           = 10 * time.Second
	authTimeout            = 10 * time.Second
)

type MessageHandler func(ctx context.Context, msg types.WorkWeChatMessage) error

type EventHandler func(ctx context.Context, eventType string, data json.RawMessage) error

type WsFrame struct {
	Cmd     string          `json:"cmd"`
	Headers *WsHeaders      `json:"headers,omitempty"`
	Body    json.RawMessage `json:"body,omitempty"`
	ErrCode int             `json:"errcode,omitempty"`
	ErrMsg  string          `json:"errmsg,omitempty"`
}

type WsHeaders struct {
	ReqID string `json:"req_id"`
}

type msgCallbackBody struct {
	MsgID     string `json:"msgid"`
	AibotID   string `json:"aibotid"`
	ChatID    string `json:"chatid"`
	ChatType  string `json:"chattype"`
	From      struct {
		UserID string `json:"userid"`
	} `json:"from"`
	CreateTime int64  `json:"create_time"`
	MsgType    string `json:"msgtype"`
	Text       *struct {
		Content string `json:"content"`
	} `json:"text,omitempty"`
}

type Client struct {
	cfg      config.WorkWeChatConfig
	conn     *websocket.Conn
	mu       sync.Mutex
	dialer   *websocket.Dialer

	msgHandler  MessageHandler
	evtHandlers map[string]EventHandler

	done          chan struct{}
	stopOnce      sync.Once
	isRunning     bool
	authenticated bool

	lastPong   time.Time
	missedPong int

	reconnectAttempt int
}

func NewClient(cfg config.WorkWeChatConfig) *Client {
	return &Client{
		cfg: cfg,
		dialer: &websocket.Dialer{
			HandshakeTimeout: 10 * time.Second,
		},
		evtHandlers: make(map[string]EventHandler),
		done:        make(chan struct{}),
	}
}

func (c *Client) OnMessage(handler MessageHandler) {
	c.msgHandler = handler
}

func (c *Client) OnEvent(eventType string, handler EventHandler) {
	c.evtHandlers[eventType] = handler
}

func GenerateReqID(prefix string) string {
	b := make([]byte, 4)
	rand.Read(b)
	return fmt.Sprintf("%s_%d_%s", prefix, time.Now().UnixMilli(), hex.EncodeToString(b))
}

func (c *Client) Run(ctx context.Context) error {
	c.isRunning = true
	c.reconnectAttempt = 0
	defer func() {
		c.isRunning = false
		c.closeConn()
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.done:
			return nil
		default:
		}

		if err := c.connectAndAuth(ctx); err != nil {
			slog.Error("connect failed, retrying", "error", err)
			c.reconnectAttempt++
			delay := c.backoff()
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-c.done:
				return nil
			case <-time.After(delay):
			}
			continue
		}

		c.reconnectAttempt = 0
		c.authenticated = true

		if err := c.readLoop(ctx); err != nil {
			slog.Warn("connection lost", "error", err)
			c.closeConn()
			c.authenticated = false
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-c.done:
				return nil
			case <-time.After(3 * time.Second):
			}
		}
	}
}

func (c *Client) backoff() time.Duration {
	if c.reconnectAttempt <= 0 {
		return defaultReconnectDelay
	}
	delay := time.Duration(math.Pow(2, float64(c.reconnectAttempt-1))) * time.Second
	if delay > maxReconnectDelay {
		delay = maxReconnectDelay
	}
	return delay
}

func (c *Client) connectAndAuth(ctx context.Context) error {
	slog.Info("connecting to WeWork WebSocket", "url", wsURL)

	conn, _, err := c.dialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()

	authBody, _ := json.Marshal(map[string]string{
		"bot_id": c.cfg.BotID,
		"secret": c.cfg.Secret,
	})

	authFrame := WsFrame{
		Cmd: "aibot_subscribe",
		Headers: &WsHeaders{
			ReqID: GenerateReqID("aibot_subscribe"),
		},
		Body: authBody,
	}

	if err := c.writeJSON(authFrame); err != nil {
		c.closeConn()
		return fmt.Errorf("send auth: %w", err)
	}

	conn.SetReadDeadline(time.Now().Add(authTimeout))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		c.closeConn()
		return fmt.Errorf("read auth response: %w", err)
	}

	var resp WsFrame
	if err := json.Unmarshal(msg, &resp); err != nil {
		c.closeConn()
		return fmt.Errorf("decode auth response: %w", err)
	}

	if resp.ErrCode != 0 {
		c.closeConn()
		return fmt.Errorf("auth failed (code %d): %s", resp.ErrCode, resp.ErrMsg)
	}

	slog.Info("WeWork WebSocket authenticated")
	conn.SetReadDeadline(time.Time{})
	c.lastPong = time.Now()
	c.missedPong = 0
	return nil
}

func (c *Client) readLoop(ctx context.Context) error {
	heartbeatDone := make(chan struct{})
	defer close(heartbeatDone)
	go c.heartbeatLoop(ctx, heartbeatDone)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-c.done:
			return nil
		default:
		}

		c.mu.Lock()
		conn := c.conn
		c.mu.Unlock()

		if conn == nil {
			return fmt.Errorf("connection nil")
		}

		_, msg, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}

		if err := c.handleFrame(ctx, msg); err != nil {
			slog.Error("handle frame", "error", err)
		}
	}
}

func (c *Client) heartbeatLoop(ctx context.Context, done chan struct{}) {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-c.done:
			return
		case <-done:
			return
		case <-ticker.C:
			if err := c.ping(); err != nil {
				slog.Warn("heartbeat failed", "error", err)
				c.mu.Lock()
				c.missedPong++
				missed := c.missedPong
				c.mu.Unlock()
				if missed >= maxMissedPong {
					slog.Error("too many missed pongs, closing connection")
					c.closeConn()
					return
				}
			}
		}
	}
}

func (c *Client) ping() error {
	return c.writeJSON(WsFrame{
		Cmd: "ping",
		Headers: &WsHeaders{
			ReqID: GenerateReqID("ping"),
		},
	})
}

func (c *Client) handleFrame(ctx context.Context, data []byte) error {
	slog.Debug("raw frame", "data", string(data))

	var frame WsFrame
	if err := json.Unmarshal(data, &frame); err != nil {
		slog.Debug("unmarshal failed", "data", string(data), "error", err)
		return fmt.Errorf("unmarshal frame: %w", err)
	}

	slog.Debug("parsed frame", "cmd", frame.Cmd, "errcode", frame.ErrCode, "errmsg", frame.ErrMsg, "has_headers", frame.Headers != nil, "body_len", len(frame.Body))

	// Server response to ping has no cmd field, just headers + errcode
	if frame.Cmd == "" {
		if frame.ErrCode != 0 {
			reqID := ""
			if frame.Headers != nil {
				reqID = frame.Headers.ReqID
			}
			slog.Warn("unknown frame without cmd", "req_id", reqID, "errcode", frame.ErrCode, "errmsg", frame.ErrMsg, "body", string(frame.Body))
		}
		c.mu.Lock()
		c.lastPong = time.Now()
		c.missedPong = 0
		c.mu.Unlock()
		return nil
	}

	switch frame.Cmd {
	case "ping", "pong":
		c.mu.Lock()
		c.lastPong = time.Now()
		c.missedPong = 0
		c.mu.Unlock()

	case "aibot_msg_callback":
		if c.msgHandler == nil {
			return nil
		}
		var body msgCallbackBody
		if err := json.Unmarshal(frame.Body, &body); err != nil {
			return fmt.Errorf("unmarshal msg body: %w", err)
		}

		replyID := ""
		if frame.Headers != nil {
			replyID = frame.Headers.ReqID
		}
		msg := types.WorkWeChatMessage{
			ID:        body.MsgID,
			Timestamp: body.CreateTime / 1000,
			Raw:       data,
			ReplyID:   replyID,
		}
		if body.From.UserID != "" {
			msg.FromUser = body.From.UserID
		}
		if body.ChatType == "group" {
			msg.RoomID = body.ChatID
		} else {
			msg.ToUser = body.ChatID
		}
		switch body.MsgType {
		case "text":
			msg.Type = types.MsgTypeText
			if body.Text != nil {
				msg.Content = body.Text.Content
			}
		case "image":
			msg.Type = types.MsgTypeImage
		default:
			msg.Type = types.MsgTypeText
			if body.Text != nil {
				msg.Content = body.Text.Content
			}
		}
		return c.msgHandler(ctx, msg)

	case "aibot_event_callback":
		return c.handleEvent(frame)

	default:
		slog.Debug("unknown frame cmd", "cmd", frame.Cmd, "errcode", frame.ErrCode)
	}
	return nil
}

func (c *Client) handleEvent(frame WsFrame) error {
	var body struct {
		Event struct {
			EventType string `json:"eventtype"`
			EventKey  string `json:"event_key"`
			TaskID    string `json:"task_id"`
		} `json:"event"`
	}
	if err := json.Unmarshal(frame.Body, &body); err != nil {
		return fmt.Errorf("unmarshal event: %w", err)
	}
	handler, ok := c.evtHandlers[body.Event.EventType]
	if ok {
		return handler(context.Background(), body.Event.EventType, frame.Body)
	}
	slog.Debug("unhandled event", "type", body.Event.EventType)
	return nil
}

func (c *Client) writeJSON(v interface{}) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	// Debug log the outgoing frame
	if data, err := json.Marshal(v); err == nil {
		slog.Debug("send frame", "data", string(data))
	}
	c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	return c.conn.WriteJSON(v)
}

func (c *Client) closeConn() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil {
		c.conn.Close()
		c.conn = nil
	}
}

func (c *Client) ReplyText(ctx context.Context, replyID, content string) error {
	return c.replyStream(ctx, replyID, "", content, true)
}

func (c *Client) ReplyStreamStart(ctx context.Context, replyID, streamID string) error {
	return c.replyStream(ctx, replyID, streamID, "", false)
}

func (c *Client) ReplyStreamChunk(ctx context.Context, replyID, streamID, content string) error {
	return c.replyStream(ctx, replyID, streamID, content, false)
}

func (c *Client) ReplyStreamFinish(ctx context.Context, replyID, streamID, content string) error {
	return c.replyStream(ctx, replyID, streamID, content, true)
}

func (c *Client) replyStream(ctx context.Context, replyID, streamID, content string, finish bool) error {
	if streamID == "" {
		streamID = GenerateReqID("stream")
	}
	body, _ := json.Marshal(map[string]interface{}{
		"msgtype": "stream",
		"stream": map[string]interface{}{
			"id":      streamID,
			"content": content,
			"finish":  finish,
		},
	})
	return c.writeJSON(WsFrame{
		Cmd: "aibot_respond_msg",
		Headers: &WsHeaders{
			ReqID: replyID,
		},
		Body: body,
	})
}

func (c *Client) ReplyMarkdown(ctx context.Context, replyID, content string) error {
	return c.ReplyText(ctx, replyID, content)
}

func (c *Client) SendText(ctx context.Context, chatID, content string) error {
	body, _ := json.Marshal(map[string]interface{}{
		"chatid":  chatID,
		"msgtype": "text",
		"text": map[string]string{
			"content": content,
		},
	})
	return c.writeJSON(WsFrame{
		Cmd: "aibot_send_msg",
		Headers: &WsHeaders{
			ReqID: GenerateReqID("aibot_send_msg"),
		},
		Body: body,
	})
}

func (c *Client) SendMarkdown(ctx context.Context, chatID, content string) error {
	body, _ := json.Marshal(map[string]interface{}{
		"chatid":  chatID,
		"msgtype": "markdown",
		"markdown": map[string]string{
			"content": content,
		},
	})
	return c.writeJSON(WsFrame{
		Cmd: "aibot_send_msg",
		Headers: &WsHeaders{
			ReqID: GenerateReqID("aibot_send_msg"),
		},
		Body: body,
	})
}

func (c *Client) SendMessage(ctx context.Context, msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	c.conn.SetWriteDeadline(time.Now().Add(writeTimeout))
	return c.conn.WriteMessage(websocket.TextMessage, data)
}

func (c *Client) Stop() {
	c.stopOnce.Do(func() {
		close(c.done)
		c.closeConn()
	})
}

func (c *Client) IsRunning() bool {
	return c.isRunning
}

func (c *Client) IsAuthenticated() bool {
	return c.authenticated
}
