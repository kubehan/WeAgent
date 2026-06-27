package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/hanwei/weagent/internal/db"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

type K8sService struct {
	clients map[uint]*kubernetes.Clientset
}

func NewK8sService() *K8sService {
	return &K8sService{
		clients: make(map[uint]*kubernetes.Clientset),
	}
}

func (s *K8sService) GetClusters() ([]db.K8sCluster, error) {
	var clusters []db.K8sCluster
	if err := db.DB.Find(&clusters).Error; err != nil {
		return nil, err
	}
	return clusters, nil
}

func (s *K8sService) CreateCluster(name, endpoint, kubeConfig, authType, token string) (*db.K8sCluster, error) {
	cluster := &db.K8sCluster{
		Name:        name,
		APIEndpoint: endpoint,
		KubeConfig:  kubeConfig,
		AuthType:    authType,
		Token:       token,
		Status:      "unknown",
	}
	if err := db.DB.Create(cluster).Error; err != nil {
		return nil, fmt.Errorf("create cluster: %w", err)
	}
	return cluster, nil
}

func (s *K8sService) DeleteCluster(id uint) error {
	delete(s.clients, id)
	return db.DB.Delete(&db.K8sCluster{}, id).Error
}

func (s *K8sService) getRestConfig(cluster *db.K8sCluster) (*rest.Config, error) {
	switch cluster.AuthType {
	case "config":
		return clientcmd.RESTConfigFromKubeConfig([]byte(cluster.KubeConfig))
	case "token":
		return &rest.Config{
			Host:        cluster.APIEndpoint,
			BearerToken: cluster.Token,
			TLSClientConfig: rest.TLSClientConfig{
				Insecure: true,
			},
		}, nil
	default:
		return clientcmd.RESTConfigFromKubeConfig([]byte(cluster.KubeConfig))
	}
}

func (s *K8sService) getClient(clusterID uint) (*kubernetes.Clientset, error) {
	if c, ok := s.clients[clusterID]; ok {
		return c, nil
	}

	var cluster db.K8sCluster
	if err := db.DB.First(&cluster, clusterID).Error; err != nil {
		return nil, fmt.Errorf("cluster not found: %w", err)
	}

	restConfig, err := s.getRestConfig(&cluster)
	if err != nil {
		return nil, fmt.Errorf("rest config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("new clientset: %w", err)
	}

	s.clients[clusterID] = clientset

	db.DB.Model(&cluster).Update("status", "connected")
	return clientset, nil
}

type PodInfo struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Status    string `json:"status"`
	Node      string `json:"node"`
	IP        string `json:"ip"`
	CreatedAt string `json:"created_at"`
}

func (s *K8sService) ListPods(ctx context.Context, clusterID uint, namespace string) ([]PodInfo, error) {
	client, err := s.getClient(clusterID)
	if err != nil {
		return nil, err
	}

	opts := metav1.ListOptions{}
	pods, err := client.CoreV1().Pods(namespace).List(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("list pods: %w", err)
	}

	var result []PodInfo
	for _, pod := range pods.Items {
		p := PodInfo{
			Name:      pod.Name,
			Namespace: pod.Namespace,
			Status:    string(pod.Status.Phase),
			Node:      pod.Spec.NodeName,
			IP:        pod.Status.PodIP,
			CreatedAt: pod.CreationTimestamp.Format(time.RFC3339),
		}
		result = append(result, p)
	}

	return result, nil
}

type DeploymentInfo struct {
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	Replicas   int32  `json:"replicas"`
	Available  int32  `json:"available"`
	CreatedAt  string `json:"created_at"`
}

func (s *K8sService) ListDeployments(ctx context.Context, clusterID uint, namespace string) ([]DeploymentInfo, error) {
	client, err := s.getClient(clusterID)
	if err != nil {
		return nil, err
	}

	deployments, err := client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list deployments: %w", err)
	}

	var result []DeploymentInfo
	for _, dep := range deployments.Items {
		d := DeploymentInfo{
			Name:      dep.Name,
			Namespace: dep.Namespace,
			Replicas:  dep.Status.Replicas,
			Available: dep.Status.AvailableReplicas,
			CreatedAt: dep.CreationTimestamp.Format(time.RFC3339),
		}
		result = append(result, d)
	}

	return result, nil
}

type ServiceInfo struct {
	Name        string `json:"name"`
	Namespace   string `json:"namespace"`
	Type        string `json:"type"`
	ClusterIP   string `json:"cluster_ip"`
	Ports       string `json:"ports"`
	CreatedAt   string `json:"created_at"`
}

func (s *K8sService) ListServices(ctx context.Context, clusterID uint, namespace string) ([]ServiceInfo, error) {
	client, err := s.getClient(clusterID)
	if err != nil {
		return nil, err
	}

	services, err := client.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list services: %w", err)
	}

	var result []ServiceInfo
	for _, svc := range services.Items {
		var ports []string
		for _, p := range svc.Spec.Ports {
			ports = append(ports, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
		}
		s := ServiceInfo{
			Name:      svc.Name,
			Namespace: svc.Namespace,
			Type:      string(svc.Spec.Type),
			ClusterIP: svc.Spec.ClusterIP,
			Ports:     strings.Join(ports, ", "),
			CreatedAt: svc.CreationTimestamp.Format(time.RFC3339),
		}
		result = append(result, s)
	}

	return result, nil
}

type NodeInfo struct {
	Name      string `json:"name"`
	Status    string `json:"status"`
	Role      string `json:"role"`
	Version   string `json:"version"`
	CPU       string `json:"cpu"`
	Memory    string `json:"memory"`
	CreatedAt string `json:"created_at"`
}

func (s *K8sService) ListNodes(ctx context.Context, clusterID uint) ([]NodeInfo, error) {
	client, err := s.getClient(clusterID)
	if err != nil {
		return nil, err
	}

	nodes, err := client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}

	var result []NodeInfo
	for _, node := range nodes.Items {
		var role string
		for k := range node.Labels {
			if strings.HasPrefix(k, "node-role.kubernetes.io/") {
				role = strings.TrimPrefix(k, "node-role.kubernetes.io/")
				break
			}
		}

		cpu := node.Status.Allocatable.Cpu().String()
		mem := node.Status.Allocatable.Memory().String()

		n := NodeInfo{
			Name:      node.Name,
			Status:    string(node.Status.Phase),
			Role:      role,
			Version:   node.Status.NodeInfo.KubeletVersion,
			CPU:       cpu,
			Memory:    mem,
			CreatedAt: node.CreationTimestamp.Format(time.RFC3339),
		}
		result = append(result, n)
	}

	return result, nil
}

func (s *K8sService) TestConnection(ctx context.Context, clusterID uint) error {
	client, err := s.getClient(clusterID)
	if err != nil {
		cluster := &db.K8sCluster{}
		db.DB.First(cluster, clusterID)
		db.DB.Model(cluster).Update("status", "error")
		return err
	}

	_, err = client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{Limit: 1})
	if err != nil {
		return fmt.Errorf("list namespaces: %w", err)
	}

	return nil
}

type ResourceInfo struct {
	APIVersion string            `json:"api_version"`
	Kind       string            `json:"kind"`
	Name       string            `json:"name"`
	Namespace  string            `json:"namespace,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
	CreatedAt  string            `json:"created_at"`
}

func (s *K8sService) GetCustomResource(ctx context.Context, clusterID uint, group, version, resource, namespace string) ([]ResourceInfo, error) {
	var cluster db.K8sCluster
	if err := db.DB.First(&cluster, clusterID).Error; err != nil {
		return nil, fmt.Errorf("cluster not found: %w", err)
	}

	restConfig, err := s.getRestConfig(&cluster)
	if err != nil {
		return nil, fmt.Errorf("rest config: %w", err)
	}

	dynamicClient, err := dynamic.NewForConfig(restConfig)
	if err != nil {
		return nil, fmt.Errorf("dynamic client: %w", err)
	}

	gvr := schema.GroupVersionResource{
		Group:    group,
		Version:  version,
		Resource: resource,
	}

	var list *unstructured.UnstructuredList
	if namespace != "" {
		list, err = dynamicClient.Resource(gvr).Namespace(namespace).List(ctx, metav1.ListOptions{})
	} else {
		list, err = dynamicClient.Resource(gvr).List(ctx, metav1.ListOptions{})
	}
	if err != nil {
		return nil, fmt.Errorf("list resource: %w", err)
	}

	var result []ResourceInfo
	for _, item := range list.Items {
		r := ResourceInfo{
			APIVersion: item.GetAPIVersion(),
			Kind:       item.GetKind(),
			Name:       item.GetName(),
			Namespace:  item.GetNamespace(),
			Labels:     item.GetLabels(),
			CreatedAt:  item.GetCreationTimestamp().Format(time.RFC3339),
		}
		result = append(result, r)
	}

	return result, nil
}
