package handler

import (
	"net/http"
	"strings"

	"github.com/hanwei/weagent/internal/db"
)

func (h *Handler) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		var configs []db.SystemConfig
		if err := db.DB.Order("category, key").Find(&configs).Error; err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		grouped := make(map[string][]db.SystemConfig)
		for _, cfg := range configs {
			cat := cfg.Category
			if cat == "" {
				cat = "general"
			}
			grouped[cat] = append(grouped[cat], cfg)
		}

		writeJSON(w, http.StatusOK, grouped)

	case http.MethodPost:
		var req struct {
			Key      string `json:"key"`
			Value    string `json:"value"`
			Category string `json:"category"`
			Label    string `json:"label"`
		}
		if err := parseJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}

		cfg := db.SystemConfig{
			Key:      req.Key,
			Value:    req.Value,
			Category: req.Category,
			Label:    req.Label,
		}
		if err := db.DB.Where("key = ?", req.Key).Assign(cfg).FirstOrCreate(&cfg).Error; err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, cfg)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleConfigByKey(w http.ResponseWriter, r *http.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/api/config/")
	if key == "" {
		writeError(w, http.StatusBadRequest, "key required")
		return
	}

	switch r.Method {
	case http.MethodGet:
		var cfg db.SystemConfig
		if err := db.DB.Where("key = ?", key).First(&cfg).Error; err != nil {
			writeError(w, http.StatusNotFound, "config not found")
			return
		}
		writeJSON(w, http.StatusOK, cfg)

	case http.MethodPut:
		var req struct {
			Value string `json:"value"`
		}
		if err := parseJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}
		if err := db.SetConfig(key, req.Value); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "updated", "key": key})

	case http.MethodDelete:
		if err := db.DB.Where("key = ?", key).Delete(&db.SystemConfig{}).Error; err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}
