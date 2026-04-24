package k8s

import (
	"os"
	"path/filepath"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

// Client 封装 Kubernetes 客户端
type Client struct {
	ClientSet  *kubernetes.Clientset
	RestConfig *rest.Config
}

// NewClient 创建 Kubernetes 客户端
func NewClient() (*Client, error) {
	var config *rest.Config
	var err error

	// 优先使用 in-cluster 配置
	config, err = rest.InClusterConfig()
	if err != nil {
		// 如果不在集群内，使用 kubeconfig 文件
		kubeconfig := os.Getenv("KUBECONFIG")
		if kubeconfig == "" {
			home := homedir.HomeDir()
			if home != "" {
				kubeconfig = filepath.Join(home, ".kube", "config")
			}
		}

		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, err
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, err
	}

	return &Client{
		ClientSet:  clientset,
		RestConfig: config,
	}, nil
}