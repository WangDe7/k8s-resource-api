# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# 安装依赖
RUN apk add --no-cache git

# 复制 go.mod 和 go.sum 并下载依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码并构建
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o k8s-resource-api .

# Runtime stage
FROM alpine:3.19

WORKDIR /app

# 安装 ca-certificates 用于 HTTPS 连接
RUN apk --no-cache add ca-certificates

# 从 builder 复制二进制文件
COPY --from=builder /app/k8s-resource-api .

# 创建非 root 用户
RUN adduser -D -g '' appuser
USER appuser

EXPOSE 8080

ENTRYPOINT ["./k8s-resource-api"]