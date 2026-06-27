package builtin

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hanwei/weagent/internal/tools"
	"github.com/hanwei/weagent/internal/wework"
)

type SendText struct {
	client *wework.Client
}

func NewSendText(client *wework.Client) tools.Tool {
	return &SendText{client: client}
}

func (s *SendText) Name() string {
	return "send_text"
}

func (s *SendText) Description() string {
	return "发送文本消息给企业微信用户"
}

func (s *SendText) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"touser": {
				"type": "string",
				"description": "接收消息的用户ID"
			},
			"content": {
				"type": "string",
				"description": "消息内容"
			}
		},
		"required": ["touser", "content"]
	}`)
}

func (s *SendText) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		ToUser  string `json:"touser"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	if err := s.client.SendText(ctx, params.ToUser, params.Content); err != nil {
		return "", fmt.Errorf("send failed: %w", err)
	}

	return fmt.Sprintf("已向用户 %s 发送文本消息", params.ToUser), nil
}

type SendMarkdown struct {
	client *wework.Client
}

func NewSendMarkdown(client *wework.Client) tools.Tool {
	return &SendMarkdown{client: client}
}

func (s *SendMarkdown) Name() string {
	return "send_markdown"
}

func (s *SendMarkdown) Description() string {
	return "发送 Markdown 格式的消息给企业微信用户"
}

func (s *SendMarkdown) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"touser": {
				"type": "string",
				"description": "接收消息的用户ID"
			},
			"content": {
				"type": "string",
				"description": "Markdown格式的消息内容"
			}
		},
		"required": ["touser", "content"]
	}`)
}

func (s *SendMarkdown) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		ToUser  string `json:"touser"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	if err := s.client.SendMarkdown(ctx, params.ToUser, params.Content); err != nil {
		return "", fmt.Errorf("send failed: %w", err)
	}

	return fmt.Sprintf("已向用户 %s 发送 Markdown 消息", params.ToUser), nil
}


