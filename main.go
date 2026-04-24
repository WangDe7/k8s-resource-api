package main

import (
	"k8s-resource-api/pkg/handlers"
	"k8s-resource-api/pkg/k8s"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化 Kubernetes 客户端
	k8sClient, err := k8s.NewClient()
	if err != nil {
		panic("Failed to create kubernetes client: " + err.Error())
	}

	// 创建 Gin 路由
	r := gin.Default()

	// 创建 handler
	h := handlers.NewHandler(k8sClient)

	// API 路由组
	api := r.Group("/api/v1")
	{
		// Secret 相关接口
		api.GET("/namespaces/:namespace/secrets", h.ListSecrets)
		api.GET("/namespaces/:namespace/secrets/:name", h.GetSecret)

		// ConfigMap 相关接口
		api.GET("/namespaces/:namespace/configmaps", h.ListConfigMaps)
		api.GET("/namespaces/:namespace/configmaps/:name", h.GetConfigMap)

		// ClusterIssuer 相关接口 (cert-manager CRD)
		api.GET("/clusterissuers", h.ListClusterIssuers)
		api.GET("/clusterissuers/:name", h.GetClusterIssuer)
	}

	// 启动服务
	r.Run(":8080")
}