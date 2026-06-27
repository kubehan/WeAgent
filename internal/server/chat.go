package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/hanwei/weagent/internal/types"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"time":   time.Now().Unix(),
	})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req struct {
		Message   string `json:"message"`
		SessionID string `json:"session_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.SessionID == "" {
		req.SessionID = fmt.Sprintf("session_%d", time.Now().UnixNano())
	}

	stream, err := s.agent.Process(r.Context(), req.Message, req.SessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	var finalContent string
	for event := range stream {
		switch event.Type {
		case types.EventMessage:
			finalContent = event.Content
		case types.EventError:
			slog.Error("agent error in chat", "error", event.Content, "session", req.SessionID)
		case types.EventToolCall:
			slog.Debug("tool call", "content", event.Content, "session", req.SessionID)
		case types.EventToolResult:
			slog.Debug("tool result", "content", event.Content, "session", req.SessionID)
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"session_id": req.SessionID,
		"reply":      finalContent,
	})
}

func (s *Server) handleChatStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming not supported")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	message := r.URL.Query().Get("message")
	sessionID := r.URL.Query().Get("session_id")
	if message == "" {
		return
	}
	if sessionID == "" {
		sessionID = fmt.Sprintf("session_%d", time.Now().UnixNano())
	}

	stream, err := s.agent.Process(r.Context(), message, sessionID)
	if err != nil {
		return
	}

	for event := range stream {
		data, _ := json.Marshal(event)
		fmt.Fprintf(w, "data: %s\n\n", data)
		flusher.Flush()
	}
}

func (s *Server) handleTools(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		tools := s.registry.List()
		writeJSON(w, http.StatusOK, tools)
	case http.MethodPost:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleToolDetail(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sessions := s.agent.GetAllSessions()
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"sessions": sessions,
			"count":    s.agent.SessionCount(),
		})
	case http.MethodDelete:
		sessionID := r.URL.Query().Get("session_id")
		if sessionID != "" {
			s.agent.TruncateSession(sessionID)
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "cleared"})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("websocket upgrade", "error", err)
		return
	}
	defer conn.Close()

	slog.Info("websocket client connected")

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var req struct {
			Type      string `json:"type"`
			Message   string `json:"message"`
			SessionID string `json:"session_id"`
		}

		if err := json.Unmarshal(msg, &req); err != nil {
			continue
		}

		if req.Type != "chat" {
			continue
		}

		if req.SessionID == "" {
			req.SessionID = fmt.Sprintf("ws_%d", time.Now().UnixNano())
		}

		stream, err := s.agent.Process(r.Context(), req.Message, req.SessionID)
		if err != nil {
			continue
		}

		for event := range stream {
			data, _ := json.Marshal(map[string]interface{}{
				"type":       "event",
				"event":      event,
				"session_id": req.SessionID,
			})
			conn.WriteMessage(websocket.TextMessage, data)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
