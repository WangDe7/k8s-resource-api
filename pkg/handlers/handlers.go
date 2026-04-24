package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"k8s-resource-api/pkg/k8s"

	"github.com/gin-gonic/gin"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
)

// Handler 处理 API 请求
type Handler struct {
	k8sClient *k8s.Client
	dynamic   dynamic.Interface
}

// NewHandler 创建 Handler
func NewHandler(k8sClient *k8s.Client) *Handler {
	dynamicClient, err := dynamic.NewForConfig(k8sClient.RestConfig)
	if err != nil {
		panic("Failed to create dynamic client: " + err.Error())
	}
	return &Handler{
		k8sClient: k8sClient,
		dynamic:   dynamicClient,
	}
}

// SecretResponse Secret 响应结构
type SecretResponse struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Type      corev1.SecretType `json:"type"`
	Data      map[string]string `json:"data,omitempty"`
}

// ListSecrets 列出指定命名空间的所有 Secret
func (h *Handler) ListSecrets(c *gin.Context) {
	namespace := c.Param("namespace")

	secrets, err := h.k8sClient.ClientSet.CoreV1().Secrets(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []SecretResponse
	for _, secret := range secrets.Items {
		response = append(response, SecretResponse{
			Name:      secret.Name,
			Namespace: secret.Namespace,
			Type:      secret.Type,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"secrets": response,
		"total":   len(response),
	})
}

// GetSecret 获取指定 Secret 详情
func (h *Handler) GetSecret(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	secret, err := h.k8sClient.ClientSet.CoreV1().Secrets(namespace).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	data := make(map[string]string)
	for k, v := range secret.Data {
		data[k] = string(v)
	}

	c.JSON(http.StatusOK, SecretResponse{
		Name:      secret.Name,
		Namespace: secret.Namespace,
		Type:      secret.Type,
		Data:      data,
	})
}

// ConfigMapResponse ConfigMap 响应结构
type ConfigMapResponse struct {
	Name      string            `json:"name"`
	Namespace string            `json:"namespace"`
	Data      map[string]string `json:"data,omitempty"`
}

// ListConfigMaps 列出指定命名空间的所有 ConfigMap
func (h *Handler) ListConfigMaps(c *gin.Context) {
	namespace := c.Param("namespace")

	configMaps, err := h.k8sClient.ClientSet.CoreV1().ConfigMaps(namespace).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []ConfigMapResponse
	for _, cm := range configMaps.Items {
		response = append(response, ConfigMapResponse{
			Name:      cm.Name,
			Namespace: cm.Namespace,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"configmaps": response,
		"total":      len(response),
	})
}

// GetConfigMap 获取指定 ConfigMap 详情
func (h *Handler) GetConfigMap(c *gin.Context) {
	namespace := c.Param("namespace")
	name := c.Param("name")

	configMap, err := h.k8sClient.ClientSet.CoreV1().ConfigMaps(namespace).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, ConfigMapResponse{
		Name:      configMap.Name,
		Namespace: configMap.Namespace,
		Data:      configMap.Data,
	})
}

// ClusterIssuer 是 cert-manager 的 CRD 资源
// 使用 dynamic client 访问

// ClusterIssuerResponse ClusterIssuer 响应结构
type ClusterIssuerResponse struct {
	Name   string                 `json:"name"`
	Spec   map[string]interface{} `json:"spec,omitempty"`
	Status map[string]interface{} `json:"status,omitempty"`
}

// clusterIssuerGVR ClusterIssuer 的 GroupVersionResource
var clusterIssuerGVR = schema.GroupVersionResource{
	Group:    "cert-manager.io",
	Version:  "v1",
	Resource: "clusterissuers",
}

// ListClusterIssuers 列出所有 ClusterIssuer
func (h *Handler) ListClusterIssuers(c *gin.Context) {
	issuers, err := h.dynamic.Resource(clusterIssuerGVR).List(context.Background(), metav1.ListOptions{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []ClusterIssuerResponse
	for _, item := range issuers.Items {
		response = append(response, ClusterIssuerResponse{
			Name: item.GetName(),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"clusterissuers": response,
		"total":          len(response),
	})
}

// GetClusterIssuer 获取指定 ClusterIssuer 详情
func (h *Handler) GetClusterIssuer(c *gin.Context) {
	name := c.Param("name")

	issuer, err := h.dynamic.Resource(clusterIssuerGVR).Get(context.Background(), name, metav1.GetOptions{})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	response := ClusterIssuerResponse{
		Name: issuer.GetName(),
	}

	spec, found, err := unstructured.NestedFieldNoCopy(issuer.Object, "spec")
	if found && err == nil {
		if s, ok := spec.(map[string]interface{}); ok {
			response.Spec = s
		}
	}

	status, found, err := unstructured.NestedFieldNoCopy(issuer.Object, "status")
	if found && err == nil {
		if s, ok := status.(map[string]interface{}); ok {
			response.Status = s
		}
	}

	c.JSON(http.StatusOK, response)
}

// 用于调试的 JSON 辅助函数
func prettyPrint(v interface{}) string {
	b, _ := json.MarshalIndent(v, "", "  ")
	return string(b)
}