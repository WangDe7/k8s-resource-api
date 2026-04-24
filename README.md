# K8s Resource API

基于 Gin 框架的 Kubernetes 资源查询 API 服务。

## 功能

- 获取 Secret 列表和详情
- 获取 ConfigMap 列表和详情
- 获取 ClusterIssuer 列表和详情 (cert-manager CRD)

## 前置条件

- Go 1.25+
- Kubernetes 集群访问权限 (kubeconfig 或 in-cluster 配置)
- 如需访问 ClusterIssuer，需要集群已安装 cert-manager

## 构建

```bash
go build -o k8s-resource-api
```

## 运行

### 使用 kubeconfig (本地开发)

```bash
# 默认使用 ~/.kube/config
./k8s-resource-api

# 或指定 kubeconfig 路径
export KUBECONFIG=/path/to/kubeconfig
./k8s-resource-api
```

### 在 Kubernetes 集群内运行

需要为 Pod 配置适当的 RBAC 权限:

```yaml
apiVersion: v1
kind: ServiceAccount
metadata:
  name: k8s-resource-api
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: k8s-resource-api
rules:
- apiGroups: [""]
  resources: ["secrets", "configmaps"]
  verbs: ["get", "list"]
- apiGroups: ["cert-manager.io"]
  resources: ["clusterissuers"]
  verbs: ["get", "list"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: k8s-resource-api
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: k8s-resource-api
subjects:
- kind: ServiceAccount
  name: k8s-resource-api
  namespace: default
```

## API 接口

服务默认运行在 `http://localhost:8080`

### Secret

```bash
# 列出指定命名空间的 Secret
GET /api/v1/namespaces/{namespace}/secrets

# 获取 Secret 详情
GET /api/v1/namespaces/{namespace}/secrets/{name}
```

### ConfigMap

```bash
# 列出指定命名空间的 ConfigMap
GET /api/v1/namespaces/{namespace}/configmaps

# 获取 ConfigMap 详情
GET /api/v1/namespaces/{namespace}/configmaps/{name}
```

### ClusterIssuer

```bash
# 列出所有 ClusterIssuer
GET /api/v1/clusterissuers

# 获取 ClusterIssuer 详情
GET /api/v1/clusterissuers/{name}
```

## 示例

```bash
# 列出 default 命名空间的 Secret
curl http://localhost:8080/api/v1/namespaces/default/secrets

# 获取特定 Secret
curl http://localhost:8080/api/v1/namespaces/default/secrets/my-secret

# 列出 kube-system 命名空间的 ConfigMap
curl http://localhost:8080/api/v1/namespaces/kube-system/configmaps

# 列出所有 ClusterIssuer
curl http://localhost:8080/api/v1/clusterissuers
```

## 项目结构

```
k8s-resource-api/
├── main.go                 # 主入口
├── pkg/
│   ├── k8s/
│   │   └── client.go       # Kubernetes 客户端初始化
│   └── handlers/
│       └── handlers.go     # API 处理器
├── go.mod
├── go.sum
└── README.md
```