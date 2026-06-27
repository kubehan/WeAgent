package handler

import (
	"encoding/json"
	"net/http"

	"github.com/hanwei/weagent/internal/service"
)

type Handler struct {
	issue      *service.IssueService
	prometheus *service.PrometheusService
	k8s        *service.K8sService
}

func New(issue *service.IssueService, prometheus *service.PrometheusService, k8s *service.K8sService) *Handler {
	return &Handler{
		issue:      issue,
		prometheus: prometheus,
		k8s:        k8s,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Config endpoints
	mux.HandleFunc("/api/config", h.handleConfig)
	mux.HandleFunc("/api/config/", h.handleConfigByKey)

	// Issue endpoints
	mux.HandleFunc("/api/issues", h.handleIssues)
	mux.HandleFunc("/api/issues/", h.handleIssueByID)

	// Prometheus endpoints
	mux.HandleFunc("/api/prometheus/sources", h.handlePrometheusSources)
	mux.HandleFunc("/api/prometheus/sources/", h.handlePrometheusSourceByID)
	mux.HandleFunc("/api/prometheus/query", h.handlePrometheusQuery)

	// K8s endpoints
	mux.HandleFunc("/api/k8s/clusters", h.handleK8sClusters)
	mux.HandleFunc("/api/k8s/clusters/", h.handleK8sClusterByID)
	mux.HandleFunc("/api/k8s/pods", h.handleK8sPods)
	mux.HandleFunc("/api/k8s/deployments", h.handleK8sDeployments)
	mux.HandleFunc("/api/k8s/services", h.handleK8sServices)
	mux.HandleFunc("/api/k8s/nodes", h.handleK8sNodes)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func parseJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
