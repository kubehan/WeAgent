package types

import "time"

type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

type Message struct {
	Role      Role              `json:"role"`
	Content   string            `json:"content"`
	Name      string            `json:"name,omitempty"`
	ToolCalls []ToolCall        `json:"tool_calls,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

type ToolFunction struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type ToolResult struct {
	ToolCallID string `json:"tool_call_id"`
	Name       string `json:"name"`
	Content    string `json:"content"`
	Success    bool   `json:"success"`
	Error      string `json:"error,omitempty"`
}

type AgentState struct {
	ConversationID string    `json:"conversation_id"`
	Messages       []Message `json:"messages"`
	Step           int       `json:"step"`
	MaxSteps       int       `json:"max_steps"`
	Finished       bool      `json:"finished"`
	Error          string    `json:"error,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

type StreamEvent struct {
	Type    StreamEventType `json:"type"`
	Content string          `json:"content,omitempty"`
	Done    bool            `json:"done,omitempty"`
	Error   string          `json:"error,omitempty"`
}

type StreamEventType string

const (
	EventThinking   StreamEventType = "thinking"
	EventToolCall   StreamEventType = "tool_call"
	EventToolResult StreamEventType = "tool_result"
	EventMessage    StreamEventType = "message"
	EventError      StreamEventType = "error"
	EventDone       StreamEventType = "done"
)

type WorkWeChatMsgType string

const (
	MsgTypeText     WorkWeChatMsgType = "text"
	MsgTypeMarkdown WorkWeChatMsgType = "markdown"
	MsgTypeImage    WorkWeChatMsgType = "image"
	MsgTypeTemplate WorkWeChatMsgType = "template_card"
	MsgTypeEvent    WorkWeChatMsgType = "event"
)

type WorkWeChatMessage struct {
	ID        string            `json:"id"`
	Type      WorkWeChatMsgType `json:"type"`
	Content   string            `json:"content"`
	FromUser  string            `json:"from_user"`
	ToUser    string            `json:"to_user"`
	RoomID    string            `json:"room_id,omitempty"`
	Timestamp int64             `json:"timestamp"`
	Raw       []byte            `json:"-"`
	ReplyID   string            `json:"-"` // req_id from incoming callback for aibot_respond_msg
}
