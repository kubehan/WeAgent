package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/hanwei/weagent/internal/db"
)

func (h *Handler) handleIssues(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		status := r.URL.Query().Get("status")
		issues, err := h.issue.List(status)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, issues)

	case http.MethodPost:
		var req struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Reporter    string `json:"reporter"`
			Priority    string `json:"priority"`
			GroupID     string `json:"group_id"`
		}
		if err := parseJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}

		issue, err := h.issue.Create(req.Title, req.Description, req.Reporter, req.GroupID, "", req.Priority)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, issue)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleIssueByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/issues/")

	if strings.HasSuffix(idStr, "/status") {
		h.handleIssueStatus(w, r, strings.TrimSuffix(idStr, "/status"))
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		issue, err := h.issue.GetByID(uint(id))
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, issue)

	case http.MethodPut:
		var req struct {
			Status    string `json:"status"`
			Assignee  string `json:"assignee"`
			Title     string `json:"title"`
			Priority  string `json:"priority"`
		}
		if err := parseJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}

		if req.Status != "" {
			issue, err := h.issue.UpdateStatus(uint(id), req.Status, req.Assignee)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, issue)
			return
		}

		if req.Assignee != "" {
			issue, err := h.issue.Assign(uint(id), req.Assignee)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, issue)
			return
		}

		issue, err := h.issue.GetByID(uint(id))
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}

		updates := map[string]interface{}{}
		if req.Title != "" {
			updates["title"] = req.Title
		}
		if req.Priority != "" {
			updates["priority"] = req.Priority
		}
		if len(updates) > 0 {
			db.DB.Model(issue).Updates(updates)
		}

		writeJSON(w, http.StatusOK, issue)

	case http.MethodDelete:
		if err := h.issue.Delete(uint(id)); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleIssueStatus(w http.ResponseWriter, r *http.Request, idStr string) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	var req struct {
		Status   string `json:"status"`
		Assignee string `json:"assignee"`
	}
	if err := parseJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}

	issue, err := h.issue.UpdateStatus(uint(id), req.Status, req.Assignee)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, issue)
}
