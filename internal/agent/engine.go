package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"github.com/hanwei/weagent/internal/db"
	"github.com/hanwei/weagent/internal/llm"
	"github.com/hanwei/weagent/internal/tools"
	"github.com/hanwei/weagent/internal/types"
)

type Engine struct {
	llm      *llm.Client
	registry *tools.Registry
	config   Config
	sessions sync.Map
}

type Config struct {
	MaxIterations int
	MaxTokens     int
	MemorySize    int
}

type Session struct {
	State    types.AgentState
	Messages []llm.ChatMessage
	mu       sync.Mutex
}

func NewEngine(llmClient *llm.Client, registry *tools.Registry, cfg Config) *Engine {
	return &Engine{
		llm:      llmClient,
		registry: registry,
		config:   cfg,
	}
}

func (e *Engine) ProcessMessage(ctx context.Context, msg types.WorkWeChatMessage) (<-chan types.StreamEvent, error) {
	sessionID := msg.FromUser
	if msg.RoomID != "" {
		sessionID = msg.RoomID
	}

	session := e.loadOrCreateSession(sessionID)

	session.mu.Lock()
	session.Messages = append(session.Messages, llm.ChatMessage{
		Role:    "user",
		Content: msg.Content,
	})
	session.State.Step = 0
	session.State.Finished = false
	session.mu.Unlock()

	ch := make(chan types.StreamEvent, 128)
	go e.runReAct(ctx, session, ch)
	return ch, nil
}

func (e *Engine) runReAct(ctx context.Context, session *Session, ch chan<- types.StreamEvent) {
	defer close(ch)
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic in runReAct", "recover", r)
			ch <- types.StreamEvent{
				Type:    types.EventError,
				Content: fmt.Sprintf("内部错误: %v", r),
				Done:    true,
			}
		}
	}()

	toolDefs := e.registry.List()
	var toolsJSON json.RawMessage
	if len(toolDefs) > 0 {
		data, err := json.Marshal(toolDefs)
		if err == nil {
			toolsJSON = data
			slog.Debug("tool definitions", "json", string(data))
		}
	}

	for i := 0; i < e.config.MaxIterations; i++ {
		session.mu.Lock()
		session.State.Step = i
		msgCount := len(session.Messages)
		req := llm.ChatRequest{
			Messages:  session.Messages,
			Stream:    true,
			MaxTokens: e.config.MaxTokens,
		}
		if len(toolDefs) > 0 {
			req.Tools = toolsJSON
		}
		session.mu.Unlock()

		slog.Debug("ReAct iteration", "iteration", i, "messages", msgCount)

		stream, err := e.llm.ChatStream(ctx, req)
		if err != nil {
			ch <- types.StreamEvent{
				Type:    types.EventError,
				Content: fmt.Sprintf("LLM call failed: %v", err),
				Done:    true,
			}
			return
		}

		assistantMsg := llm.ChatMessage{Role: "assistant"}
		hasToolCalls := false
		var toolCalls []llm.ToolCall
		contentBuf := ""

		for event := range stream {
			for _, choice := range event.Choices {
				if choice.Delta.Content != "" {
					contentBuf += choice.Delta.Content
					ch <- types.StreamEvent{
						Type:    types.EventThinking,
						Content: choice.Delta.Content,
					}
				}

				if choice.Delta.ToolCalls != nil {
					hasToolCalls = true
					if len(toolCalls) == 0 {
						toolCalls = choice.Delta.ToolCalls
					} else {
						for j, tc := range choice.Delta.ToolCalls {
							if j < len(toolCalls) {
								if tc.Function.Arguments != "" {
									toolCalls[j].Function.Arguments += tc.Function.Arguments
								}
								if tc.Function.Name != "" {
									toolCalls[j].Function.Name = tc.Function.Name
								}
								if tc.ID != "" {
									toolCalls[j].ID = tc.ID
								}
							} else {
								toolCalls = append(toolCalls, tc)
							}
						}
					}
				}
			}
		}

		assistantMsg.Content = contentBuf

		session.mu.Lock()
		if hasToolCalls {
			assistantMsg.ToolCalls = toolCalls
			session.Messages = append(session.Messages, assistantMsg)
			persistedID := session.State.ConversationID
			msgsSnapshot := make([]llm.ChatMessage, len(session.Messages))
			copy(msgsSnapshot, session.Messages)
			session.mu.Unlock()

			go e.persistSession(persistedID, msgsSnapshot)

			for _, tc := range toolCalls {
				slog.Debug("tool call details", "name", tc.Function.Name, "args_raw", tc.Function.Arguments, "id", tc.ID)
				ch <- types.StreamEvent{
					Type:    types.EventToolCall,
					Content: fmt.Sprintf("Calling tool: %s", tc.Function.Name),
				}

				argsStr := tc.Function.Arguments
				if argsStr == "" {
					argsStr = "{}"
				}
				var args json.RawMessage
				if err := json.Unmarshal([]byte(argsStr), &args); err != nil {
					slog.Debug("args unmarshal failed", "error", err, "raw", argsStr)
					args = json.RawMessage(argsStr)
				}

				result, err := e.registry.Execute(ctx, tc.Function.Name, args)
				resultContent := result
				if err != nil {
					resultContent = fmt.Sprintf("Error: %v", err)
				}

				ch <- types.StreamEvent{
					Type:    types.EventToolResult,
					Content: fmt.Sprintf("Tool %s result: %s", tc.Function.Name, resultContent),
				}

				session.mu.Lock()
				session.Messages = append(session.Messages, llm.ChatMessage{
					Role:       "tool",
					ToolCallID: tc.ID,
					Content:    resultContent,
				})
				msgsSnapshot = make([]llm.ChatMessage, len(session.Messages))
				copy(msgsSnapshot, session.Messages)
				session.mu.Unlock()

				go e.persistSession(persistedID, msgsSnapshot)
			}
		} else {
			session.Messages = append(session.Messages, assistantMsg)
			session.State.Finished = true
			sessionID := session.State.ConversationID
			msgsSnapshot := make([]llm.ChatMessage, len(session.Messages))
			copy(msgsSnapshot, session.Messages)
			session.mu.Unlock()

			go e.persistSession(sessionID, msgsSnapshot)

			ch <- types.StreamEvent{
				Type:    types.EventMessage,
				Content: contentBuf,
			}
			ch <- types.StreamEvent{
				Type: types.EventDone,
				Done: true,
			}
			return
		}

		if i >= e.config.MaxIterations-1 {
			ch <- types.StreamEvent{
				Type:    types.EventMessage,
				Content: "抱歉，我暂时无法处理这个问题。请尝试换个方式描述，或稍后再试。",
			}
			ch <- types.StreamEvent{
				Type: types.EventDone,
				Done: true,
			}
			session.mu.Lock()
			session.State.Finished = true
			session.mu.Unlock()
		}
	}
}

func (e *Engine) loadOrCreateSession(sessionID string) *Session {
	raw, ok := e.sessions.Load(sessionID)
	if ok {
		return raw.(*Session)
	}

	// Try loading from database
	messages := make([]llm.ChatMessage, 0)
	dbMessages, err := db.LoadSession(sessionID)
	if err == nil && len(dbMessages) > 0 {
		for _, m := range dbMessages {
			messages = append(messages, llm.ToChatMessage(m))
		}
		slog.Debug("loaded session from database", "session_id", sessionID, "messages", len(messages))
	}

	session := &Session{
		State: types.AgentState{
			ConversationID: sessionID,
			MaxSteps:       e.config.MaxIterations,
		},
		Messages: messages,
	}
	e.sessions.Store(sessionID, session)
	return session
}

func (e *Engine) persistSession(sessionID string, messages []llm.ChatMessage) {
	typMessages := make([]types.Message, 0, len(messages))
	for _, m := range messages {
		typMessages = append(typMessages, llm.FromChatMessage(m))
	}
	if err := db.SaveSession(sessionID, typMessages); err != nil {
		slog.Debug("persist session", "session_id", sessionID, "error", err)
	}
}

func (e *Engine) TruncateSession(sessionID string) {
	e.sessions.Delete(sessionID)
	db.DeleteSession(sessionID)
}

func (e *Engine) Process(ctx context.Context, userInput string, sessionID string) (<-chan types.StreamEvent, error) {
	session := e.loadOrCreateSession(sessionID)

	session.mu.Lock()
	session.Messages = append(session.Messages, llm.ChatMessage{
		Role:    "user",
		Content: userInput,
	})
	session.State.Step = 0
	session.State.Finished = false
	session.mu.Unlock()

	ch := make(chan types.StreamEvent, 128)
	go e.runReAct(ctx, session, ch)
	return ch, nil
}

func (e *Engine) GetSession(sessionID string) *Session {
	raw, ok := e.sessions.Load(sessionID)
	if !ok {
		return nil
	}
	return raw.(*Session)
}

func (e *Engine) GetAllSessions() []string {
	var ids []string
	e.sessions.Range(func(key, value interface{}) bool {
		ids = append(ids, key.(string))
		return true
	})
	return ids
}

func (e *Engine) SessionCount() int {
	count := 0
	e.sessions.Range(func(key, value interface{}) bool {
		count++
		return true
	})
	return count
}
