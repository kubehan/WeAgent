package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hanwei/weagent/internal/service"
	"github.com/hanwei/weagent/internal/tools"
)

type K8sListPods struct {
	k8s *service.K8sService
}

func NewK8sListPods(k8s *service.K8sService) tools.Tool {
	return &K8sListPods{k8s: k8s}
}

func (k *K8sListPods) Name() string {
	return "k8s_list_pods"
}

func (k *K8sListPods) Description() string {
	return "列出 Kubernetes 集群中的 Pod 列表"
}

func (k *K8sListPods) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"cluster_id": {
				"type": "integer",
				"description": "集群 ID，默认使用第一个集群"
			},
			"namespace": {
				"type": "string",
				"description": "命名空间，不传则查询所有命名空间"
			}
		}
	}`)
}

func (k *K8sListPods) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		ClusterID uint   `json:"cluster_id"`
		Namespace string `json:"namespace"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	clusterID := params.ClusterID
	if clusterID == 0 {
		clusters, err := k.k8s.GetClusters()
		if err != nil {
			return "", fmt.Errorf("get clusters: %w", err)
		}
		if len(clusters) == 0 {
			return "没有可用的 Kubernetes 集群", nil
		}
		clusterID = clusters[0].ID
	}

	pods, err := k.k8s.ListPods(ctx, clusterID, params.Namespace)
	if err != nil {
		return "", fmt.Errorf("list pods: %w", err)
	}

	if len(pods) == 0 {
		return "没有找到 Pod", nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Pod 列表（共 %d 个）：\n\n", len(pods))
	for _, p := range pods {
		fmt.Fprintf(&b, "- **%s**\n", p.Name)
		fmt.Fprintf(&b, "  - 命名空间: %s\n", p.Namespace)
		fmt.Fprintf(&b, "  - 状态: %s\n", p.Status)
		if p.Node != "" {
			fmt.Fprintf(&b, "  - 节点: %s\n", p.Node)
		}
		if p.IP != "" {
			fmt.Fprintf(&b, "  - IP: %s\n", p.IP)
		}
	}
	return b.String(), nil
}

type K8sListDeployments struct {
	k8s *service.K8sService
}

func NewK8sListDeployments(k8s *service.K8sService) tools.Tool {
	return &K8sListDeployments{k8s: k8s}
}

func (k *K8sListDeployments) Name() string {
	return "k8s_list_deployments"
}

func (k *K8sListDeployments) Description() string {
	return "列出 Kubernetes 集群中的 Deployment 列表"
}

func (k *K8sListDeployments) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"cluster_id": {
				"type": "integer",
				"description": "集群 ID，默认使用第一个集群"
			},
			"namespace": {
				"type": "string",
				"description": "命名空间，不传则查询所有命名空间"
			}
		}
	}`)
}

func (k *K8sListDeployments) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		ClusterID uint   `json:"cluster_id"`
		Namespace string `json:"namespace"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	clusterID := params.ClusterID
	if clusterID == 0 {
		clusters, err := k.k8s.GetClusters()
		if err != nil {
			return "", fmt.Errorf("get clusters: %w", err)
		}
		if len(clusters) == 0 {
			return "没有可用的 Kubernetes 集群", nil
		}
		clusterID = clusters[0].ID
	}

	deployments, err := k.k8s.ListDeployments(ctx, clusterID, params.Namespace)
	if err != nil {
		return "", fmt.Errorf("list deployments: %w", err)
	}

	if len(deployments) == 0 {
		return "没有找到 Deployment", nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Deployment 列表（共 %d 个）：\n\n", len(deployments))
	for _, d := range deployments {
		fmt.Fprintf(&b, "- **%s**\n", d.Name)
		fmt.Fprintf(&b, "  - 命名空间: %s\n", d.Namespace)
		fmt.Fprintf(&b, "  - 副本: %d/%d\n", d.Available, d.Replicas)
	}
	return b.String(), nil
}

type K8sListServices struct {
	k8s *service.K8sService
}

func NewK8sListServices(k8s *service.K8sService) tools.Tool {
	return &K8sListServices{k8s: k8s}
}

func (k *K8sListServices) Name() string {
	return "k8s_list_services"
}

func (k *K8sListServices) Description() string {
	return "列出 Kubernetes 集群中的 Service 列表"
}

func (k *K8sListServices) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"cluster_id": {
				"type": "integer",
				"description": "集群 ID，默认使用第一个集群"
			},
			"namespace": {
				"type": "string",
				"description": "命名空间，不传则查询所有命名空间"
			}
		}
	}`)
}

func (k *K8sListServices) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		ClusterID uint   `json:"cluster_id"`
		Namespace string `json:"namespace"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	clusterID := params.ClusterID
	if clusterID == 0 {
		clusters, err := k.k8s.GetClusters()
		if err != nil {
			return "", fmt.Errorf("get clusters: %w", err)
		}
		if len(clusters) == 0 {
			return "没有可用的 Kubernetes 集群", nil
		}
		clusterID = clusters[0].ID
	}

	services, err := k.k8s.ListServices(ctx, clusterID, params.Namespace)
	if err != nil {
		return "", fmt.Errorf("list services: %w", err)
	}

	if len(services) == 0 {
		return "没有找到 Service", nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Service 列表（共 %d 个）：\n\n", len(services))
	for _, s := range services {
		fmt.Fprintf(&b, "- **%s**\n", s.Name)
		fmt.Fprintf(&b, "  - 命名空间: %s\n", s.Namespace)
		fmt.Fprintf(&b, "  - 类型: %s\n", s.Type)
		fmt.Fprintf(&b, "  - ClusterIP: %s\n", s.ClusterIP)
		fmt.Fprintf(&b, "  - 端口: %s\n", s.Ports)
	}
	return b.String(), nil
}

type K8sListNodes struct {
	k8s *service.K8sService
}

func NewK8sListNodes(k8s *service.K8sService) tools.Tool {
	return &K8sListNodes{k8s: k8s}
}

func (k *K8sListNodes) Name() string {
	return "k8s_list_nodes"
}

func (k *K8sListNodes) Description() string {
	return "列出 Kubernetes 集群中的节点列表"
}

func (k *K8sListNodes) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"cluster_id": {
				"type": "integer",
				"description": "集群 ID，默认使用第一个集群"
			}
		}
	}`)
}

func (k *K8sListNodes) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		ClusterID uint `json:"cluster_id"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	clusterID := params.ClusterID
	if clusterID == 0 {
		clusters, err := k.k8s.GetClusters()
		if err != nil {
			return "", fmt.Errorf("get clusters: %w", err)
		}
		if len(clusters) == 0 {
			return "没有可用的 Kubernetes 集群", nil
		}
		clusterID = clusters[0].ID
	}

	nodes, err := k.k8s.ListNodes(ctx, clusterID)
	if err != nil {
		return "", fmt.Errorf("list nodes: %w", err)
	}

	if len(nodes) == 0 {
		return "没有找到节点", nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "节点列表（共 %d 个）：\n\n", len(nodes))
	for _, n := range nodes {
		fmt.Fprintf(&b, "- **%s**\n", n.Name)
		fmt.Fprintf(&b, "  - 状态: %s\n", n.Status)
		fmt.Fprintf(&b, "  - 角色: %s\n", n.Role)
		fmt.Fprintf(&b, "  - 版本: %s\n", n.Version)
		fmt.Fprintf(&b, "  - CPU: %s\n", n.CPU)
		fmt.Fprintf(&b, "  - 内存: %s\n", n.Memory)
	}
	return b.String(), nil
}
