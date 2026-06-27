package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/hanwei/weagent/internal/types"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/anthropic"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/llms/ollama"
	"github.com/tmc/langchaingo/llms/openai"
)

type ChatRequest struct {
	Model       string          `json:"model"`
	Messages    []ChatMessage   `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
	Stream      bool            `json:"stream,omitempty"`
	Tools       json.RawMessage `json:"tools,omitempty"`
}

type ChatResponse struct {
	Choices []Choice `json:"choices"`
}

type Choice struct {
	Message      ChatMessage `json:"message"`
	FinishReason string      `json:"finish_reason"`
}

type StreamResponse struct {
	Choices []StreamChoice `json:"choices"`
}

type StreamChoice struct {
	Delta Delta `json:"delta"`
}

type Delta struct {
	Content   string     `json:"content,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

type Client struct {
	model  llms.Model
	config Config
}

type Config struct {
	Provider    string
	APIKey      string
	BaseURL     string
	Model       string
	MaxTokens   int
	Temperature float64
	Timeout     int
}

type ChatMessage struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	Name       string     `json:"name,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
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

func NewClient(cfg Config) *Client {
	model, err := createModel(cfg)
	if err != nil {
		slog.Warn("create LLM model, falling back to OpenAI", "provider", cfg.Provider, "error", err)
		model, _ = openai.New(
			openai.WithModel(cfg.Model),
			openai.WithBaseURL(cfg.BaseURL),
			openai.WithToken(cfg.APIKey),
		)
	}
	return &Client{model: model, config: cfg}
}

func createModel(cfg Config) (llms.Model, error) {
	switch cfg.Provider {
	case "openai", "deepseek", "tongyi", "azure":
		return openai.New(
			openai.WithModel(cfg.Model),
			openai.WithBaseURL(cfg.BaseURL),
			openai.WithToken(cfg.APIKey),
		)

	case "anthropic", "claude":
		return anthropic.New(
			anthropic.WithModel(cfg.Model),
			anthropic.WithToken(cfg.APIKey),
			anthropic.WithBaseURL(cfg.BaseURL),
		)

	case "ollama":
		return ollama.New(
			ollama.WithModel(cfg.Model),
			ollama.WithServerURL(cfg.BaseURL),
		)

	case "googleai", "gemini":
		return googleai.New(context.Background(),
			googleai.WithAPIKey(cfg.APIKey),
			googleai.WithDefaultModel(cfg.Model),
		)

	default:
		return openai.New(
			openai.WithModel(cfg.Model),
			openai.WithBaseURL(cfg.BaseURL),
			openai.WithToken(cfg.APIKey),
		)
	}
}

func (c *Client) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if c.model == nil {
		return nil, fmt.Errorf("LLM client not initialized")
	}

	messages := convertMessages(req.Messages)

	opts := []llms.CallOption{
		llms.WithMaxTokens(req.MaxTokens),
		llms.WithTemperature(req.Temperature),
	}
	if req.Model != "" {
		opts = append(opts, llms.WithModel(req.Model))
	}
	if req.Tools != nil {
		opts = append(opts, llms.WithFunctions(convertTools(req.Tools)))
	}

	resp, err := c.model.GenerateContent(ctx, messages, opts...)
	if err != nil {
		return nil, fmt.Errorf("generate content: %w", err)
	}

	return convertResponse(resp), nil
}

// toolCallChunk mirrors the SSE delta tool_calls entry with an Index field
// that langchaingo's ToolCall struct omits.
type toolCallChunk struct {
	Index    int    `json:"index"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (c *Client) ChatStream(ctx context.Context, req ChatRequest) (<-chan StreamResponse, error) {
	if c.model == nil {
		return nil, fmt.Errorf("LLM client not initialized")
	}

	messages := convertMessages(req.Messages)

	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.config.Timeout)*time.Second)

	ch := make(chan StreamResponse, 64)
	var contentMu sync.Mutex
	var contentBuf strings.Builder

	// Manually accumulate tool calls from streaming chunks using the index
	// field (langchaingo v0.1.14's ToolCall lacks Index and mishandles argument
	// continuations when type:"function" is present in every chunk).
	var tcMu sync.Mutex
	var toolCalls []ToolCall

	streamFn := func(ctx context.Context, chunk []byte) error {
		// Attempt to parse as a tool call JSON array
		var tcs []toolCallChunk
		if json.Unmarshal(chunk, &tcs) == nil && len(tcs) > 0 {
			// This is a tool call chunk — accumulate using index
			tcMu.Lock()
			for _, tc := range tcs {
				if tc.ID != "" && tc.Function.Name != "" {
					// New tool call initialization
					toolCalls = append(toolCalls, ToolCall{
						ID:   tc.ID,
						Type: tc.Type,
						Function: ToolFunction{
							Name:      tc.Function.Name,
							Arguments: tc.Function.Arguments,
						},
					})
				} else if tc.Function.Arguments != "" {
					// Argument continuation — append to the correct tool call by index
					if tc.Index >= 0 && tc.Index < len(toolCalls) {
						toolCalls[tc.Index].Function.Arguments += tc.Function.Arguments
					} else if len(toolCalls) > 0 {
						toolCalls[len(toolCalls)-1].Function.Arguments += tc.Function.Arguments
					}
				}
			}
			tcMu.Unlock()
			return nil
		}

		// Regular text content — forward to channel
		text := string(chunk)
		contentMu.Lock()
		contentBuf.Write(chunk)
		contentMu.Unlock()

		select {
		case ch <- StreamResponse{
			Choices: []StreamChoice{{
				Delta: Delta{Content: text},
			}},
		}:
		case <-ctx.Done():
		}
		return nil
	}

	opts := []llms.CallOption{
		llms.WithMaxTokens(req.MaxTokens),
		llms.WithTemperature(req.Temperature),
		llms.WithStreamingFunc(streamFn),
	}
	if req.Model != "" {
		opts = append(opts, llms.WithModel(req.Model))
	}
	if req.Tools != nil {
		opts = append(opts, llms.WithFunctions(convertTools(req.Tools)))
	}

	_, err := c.model.GenerateContent(ctx, messages, opts...)
	cancel()
	if err != nil {
		close(ch)
		return nil, fmt.Errorf("generate content stream: %w", err)
	}

	tcMu.Lock()
	hasToolCalls := len(toolCalls) > 0
	tcMu.Unlock()

	if hasToolCalls {
		ch <- StreamResponse{
			Choices: []StreamChoice{{
				Delta: Delta{
					ToolCalls: toolCalls,
				},
			}},
		}
	}

	close(ch)
	return ch, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func convertMessages(msgs []ChatMessage) []llms.MessageContent {
	result := make([]llms.MessageContent, 0, len(msgs))
	for _, msg := range msgs {
		role := convertRole(msg.Role)
		if msg.ToolCallID != "" {
			result = append(result, llms.MessageContent{
				Role: role,
				Parts: []llms.ContentPart{
					llms.ToolCallResponse{
						ToolCallID: msg.ToolCallID,
						Content:    msg.Content,
					},
				},
			})
		} else if len(msg.ToolCalls) > 0 {
			parts := []llms.ContentPart{llms.TextContent{Text: msg.Content}}
			for _, tc := range msg.ToolCalls {
				parts = append(parts, llms.ToolCall{
					ID:   tc.ID,
					Type: "function",
					FunctionCall: &llms.FunctionCall{
						Name:      tc.Function.Name,
						Arguments: tc.Function.Arguments,
					},
				})
			}
			result = append(result, llms.MessageContent{
				Role:  role,
				Parts: parts,
			})
		} else {
			result = append(result, llms.MessageContent{
				Role:  role,
				Parts: []llms.ContentPart{llms.TextContent{Text: msg.Content}},
			})
		}
	}
	return result
}

func convertRole(role string) llms.ChatMessageType {
	switch role {
	case "user":
		return llms.ChatMessageTypeHuman
	case "assistant", "ai":
		return llms.ChatMessageTypeAI
	case "system":
		return llms.ChatMessageTypeSystem
	case "tool":
		return llms.ChatMessageTypeGeneric
	default:
		return llms.ChatMessageTypeHuman
	}
}

func convertTools(toolsJSON json.RawMessage) []llms.FunctionDefinition {
	var toolDefs []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Parameters  any    `json:"parameters"`
	}
	if err := json.Unmarshal(toolsJSON, &toolDefs); err != nil {
		return nil
	}

	fns := make([]llms.FunctionDefinition, 0, len(toolDefs))
	for _, td := range toolDefs {
		fns = append(fns, llms.FunctionDefinition{
			Name:        td.Name,
			Description: td.Description,
			Parameters:  td.Parameters,
		})
	}
	return fns
}

func convertResponse(resp *llms.ContentResponse) *ChatResponse {
	if resp == nil {
		return nil
	}

	r := &ChatResponse{}
	for _, choice := range resp.Choices {
		msg := ChatMessage{
			Role:    "assistant",
			Content: choice.Content,
		}
		if choice.FuncCall != nil {
			msg.ToolCalls = append(msg.ToolCalls, ToolCall{
				ID:   choice.FuncCall.Name,
				Type: "function",
				Function: ToolFunction{
					Name:      choice.FuncCall.Name,
					Arguments: choice.FuncCall.Arguments,
				},
			})
		}
		for _, tc := range choice.ToolCalls {
			if tc.FunctionCall == nil {
				continue
			}
			msg.ToolCalls = append(msg.ToolCalls, ToolCall{
				ID:   tc.ID,
				Type: "function",
				Function: ToolFunction{
					Name:      tc.FunctionCall.Name,
					Arguments: tc.FunctionCall.Arguments,
				},
			})
		}
		r.Choices = append(r.Choices, Choice{
			Message:      msg,
			FinishReason: choice.StopReason,
		})
	}
	return r
}

func ToChatMessage(m types.Message) ChatMessage {
	cm := ChatMessage{
		Role:    string(m.Role),
		Content: m.Content,
		Name:    m.Name,
	}
	if m.ToolCalls != nil {
		cm.ToolCalls = make([]ToolCall, len(m.ToolCalls))
		for i, tc := range m.ToolCalls {
			cm.ToolCalls[i] = ToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: ToolFunction{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			}
		}
	}
	return cm
}

func FromChatMessage(cm ChatMessage) types.Message {
	m := types.Message{
		Role:    types.Role(cm.Role),
		Content: cm.Content,
		Name:    cm.Name,
	}
	if cm.ToolCalls != nil {
		m.ToolCalls = make([]types.ToolCall, len(cm.ToolCalls))
		for i, tc := range cm.ToolCalls {
			m.ToolCalls[i] = types.ToolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: types.ToolFunction{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			}
		}
	}
	return m
}
