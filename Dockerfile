# DomainEye - DNS 监控与探测系统
# 多阶段构建

# 构建阶段
FROM golang:1.22-alpine AS builder

# 安装构建依赖
RUN apk add --no-cache git ca-certificates tzdata

# 设置工作目录
WORKDIR /app

# 复制依赖文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建二进制文件
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/worker ./cmd/worker && \
    CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/scheduler ./cmd/scheduler

# API 服务镜像
FROM alpine:latest AS api

# 安装运行时依赖
RUN apk --no-cache add ca-certificates wget

# 设置时区
ENV TZ=Asia/Shanghai

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/bin/api /app/api

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget -q --spider http://localhost:8080/health || exit 1

# 运行
ENTRYPOINT ["/app/api"]

# Worker 服务镜像
FROM alpine:latest AS worker

RUN apk --no-cache add ca-certificates

ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/bin/worker /app/worker

ENTRYPOINT ["/app/worker"]

# Scheduler 服务镜像
FROM alpine:latest AS scheduler

RUN apk --no-cache add ca-certificates

ENV TZ=Asia/Shanghai

WORKDIR /app

COPY --from=builder /app/bin/scheduler /app/scheduler

ENTRYPOINT ["/app/scheduler"]
