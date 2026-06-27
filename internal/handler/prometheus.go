package handler

import (
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) handlePrometheusSources(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		sources, err := h.prometheus.GetSources()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sources)

	case http.MethodPost:
		var req struct {
			Name     string `json:"name"`
			URL      string `json:"url"`
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := parseJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}

		source, err := h.prometheus.CreateSource(req.Name, req.URL, req.Username, req.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, source)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handlePrometheusSourceByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/prometheus/sources/")
	// Handle sub-paths like /api/prometheus/sources/1/test
	parts := strings.SplitN(idStr, "/", 2)
	if len(parts) == 0 {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	id, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}

	// Sub-route: test connection
	if len(parts) > 1 && parts[1] == "test" {
		if err := h.prometheus.TestConnection(r.Context(), uint(id)); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	switch r.Method {
	case http.MethodDelete:
		if err := h.prometheus.DeleteSource(uint(id)); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handlePrometheusQuery(w http.ResponseWriter, r *http.Request) {
	sourceIDStr := r.URL.Query().Get("source_id")
	query := r.URL.Query().Get("query")

	sourceID, err := strconv.ParseUint(sourceIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid source_id")
		return
	}

	start := r.URL.Query().Get("start")
	end := r.URL.Query().Get("end")
	step := r.URL.Query().Get("step")

	var result interface{}
	if start != "" && end != "" && step != "" {
		result, err = h.prometheus.QueryRange(r.Context(), uint(sourceID), query, start, end, step)
	} else {
		result, err = h.prometheus.Query(r.Context(), uint(sourceID), query)
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}
