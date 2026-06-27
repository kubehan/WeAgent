package handler

import (
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) handleK8sClusters(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		clusters, err := h.k8s.GetClusters()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, clusters)

	case http.MethodPost:
		var req struct {
			Name        string `json:"name"`
			APIEndpoint string `json:"api_endpoint"`
			KubeConfig  string `json:"kube_config"`
			AuthType    string `json:"auth_type"`
			Token       string `json:"token"`
		}
		if err := parseJSON(r, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}

		cluster, err := h.k8s.CreateCluster(req.Name, req.APIEndpoint, req.KubeConfig, req.AuthType, req.Token)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, cluster)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleK8sClusterByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/k8s/clusters/")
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
		if err := h.k8s.TestConnection(r.Context(), uint(id)); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	switch r.Method {
	case http.MethodDelete:
		if err := h.k8s.DeleteCluster(uint(id)); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) handleK8sPods(w http.ResponseWriter, r *http.Request) {
	clusterIDStr := r.URL.Query().Get("cluster_id")
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}

	clusterID, err := strconv.ParseUint(clusterIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid cluster_id")
		return
	}

	pods, err := h.k8s.ListPods(r.Context(), uint(clusterID), namespace)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, pods)
}

func (h *Handler) handleK8sDeployments(w http.ResponseWriter, r *http.Request) {
	clusterIDStr := r.URL.Query().Get("cluster_id")
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}

	clusterID, err := strconv.ParseUint(clusterIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid cluster_id")
		return
	}

	deployments, err := h.k8s.ListDeployments(r.Context(), uint(clusterID), namespace)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, deployments)
}

func (h *Handler) handleK8sServices(w http.ResponseWriter, r *http.Request) {
	clusterIDStr := r.URL.Query().Get("cluster_id")
	namespace := r.URL.Query().Get("namespace")
	if namespace == "" {
		namespace = "default"
	}

	clusterID, err := strconv.ParseUint(clusterIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid cluster_id")
		return
	}

	services, err := h.k8s.ListServices(r.Context(), uint(clusterID), namespace)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, services)
}

func (h *Handler) handleK8sNodes(w http.ResponseWriter, r *http.Request) {
	clusterIDStr := r.URL.Query().Get("cluster_id")
	clusterID, err := strconv.ParseUint(clusterIDStr, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid cluster_id")
		return
	}

	nodes, err := h.k8s.ListNodes(r.Context(), uint(clusterID))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, nodes)
}
