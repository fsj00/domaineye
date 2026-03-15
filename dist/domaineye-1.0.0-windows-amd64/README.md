# DomainEye - DNS 监控与探测系统

一个基于 Go + PostgreSQL + TimescaleDB 的高性能 DNS 监控与探测系统。

## 功能特性

### DNS 服务管理
- ✅ DNS 服务器 CRUD 管理
- ✅ 支持 UDP/TCP/DOH/DOT 多种协议
- ✅ 周期性健康检测（可配置）
- ✅ 健康状态历史记录
- ✅ 响应时间监控

### 域名解析任务
- ✅ 单次/周期性解析任务
- ✅ 并发查询多个 DNS 服务器
- ✅ A/AAAA 记录解析
- ✅ 解析结果历史记录
- ✅ 结果差异对比

### 技术特性
- 🚀 高性能并发 DNS 查询
- 📊 时序数据存储（TimescaleDB）
- 🔄 分布式任务队列（Asynq）
- 🐳 Docker 一键部署
- 📈 内置监控指标

## 技术栈

| 组件 | 技术 |
|------|------|
| 后端语言 | Go 1.22+ |
| Web 框架 | Gin |
| 数据库 | PostgreSQL 15 + TimescaleDB |
| 任务队列 | Asynq (Redis) |
| DNS 库 | miekg/dns |
| 部署 | Docker Compose |

## 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/fsj00/domaineye.git
cd domaineye
```

### 2. 启动服务

```bash
docker-compose up -d
```

### 3. 验证服务

```bash
# 检查 API 服务
curl http://localhost:8080/health

# 检查数据库
docker-compose exec postgres psql -U domaineye -d domaineye -c "SELECT COUNT(*) FROM dns_servers;"
```

## API 文档

### DNS 服务器管理

#### 创建 DNS 服务器
```bash
POST /api/v1/dns-servers
Content-Type: application/json

{
  "ip": "8.8.8.8",
  "port": 53,
  "protocol": "udp",
  "name": "Google DNS",
  "enabled": true
}
```

#### 获取 DNS 服务器列表
```bash
GET /api/v1/dns-servers?page=1&page_size=20
```

#### 获取健康检测历史
```bash
GET /api/v1/dns-servers/{id}/health-logs?start_time=2024-01-01T00:00:00Z&end_time=2024-01-15T23:59:59Z
```

### 域名解析任务

#### 创建解析任务
```bash
POST /api/v1/resolve-tasks
Content-Type: application/json

{
  "domain": "example.com",
  "record_types": ["A", "AAAA"],
  "task_type": "periodic",
  "interval": "10m",
  "description": "监控 example.com 解析"
}
```

#### 获取任务结果
```bash
GET /api/v1/resolve-tasks/{task_id}/results
```

#### 对比执行结果
```bash
POST /api/v1/resolve-tasks/{task_id}/compare
Content-Type: application/json

{
  "execution_id_1": "exec_xyz789",
  "execution_id_2": "exec_abc456"
}
```

## 系统架构

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   REST API  │────►│   Service   │────►│ Repository  │
│    (Gin)    │     │    Layer    │     │   (GORM)    │
└─────────────┘     └──────┬──────┘     └──────┬──────┘
                           │                    │
                    ┌──────┴──────┐     ┌──────┴──────┐
                    │    Asynq    │     │  PostgreSQL │
                    │  (Redis)    │     │+TimescaleDB │
                    └──────┬──────┘     └─────────────┘
                           │
                    ┌──────┴──────┐
                    │   Worker    │
                    │  (DNS查询)  │
                    └─────────────┘
```

## 数据库设计

### 核心表

- `dns_servers` - DNS 服务器信息
- `dns_health_logs` - 健康检测日志（TimescaleDB hypertable）
- `resolve_tasks` - 解析任务
- `resolve_executions` - 执行记录（TimescaleDB hypertable）
- `resolve_results` - 详细解析结果

## 配置说明

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `APP_ENV` | 运行环境 | `development` |
| `APP_PORT` | API 端口 | `8080` |
| `DATABASE_URL` | 数据库连接 | - |
| `REDIS_URL` | Redis 连接 | - |
| `LOG_LEVEL` | 日志级别 | `info` |
| `WORKER_CONCURRENCY` | Worker 并发数 | `20` |

## 开发指南

### 本地开发

```bash
# 1. 安装依赖
go mod download

# 2. 启动数据库和 Redis
docker-compose up -d postgres redis

# 3. 运行数据库迁移
psql -U domaineye -d domaineye -f migrations/001_init.sql

# 4. 启动 API 服务
go run cmd/api/main.go

# 5. 启动 Worker
go run cmd/worker/main.go

# 6. 启动 Scheduler
go run cmd/scheduler/main.go
```

### 运行测试

```bash
go test ./...
```

## 监控

- Prometheus 指标: `http://localhost:8080/metrics`
- Grafana 面板: `http://localhost:3000` (admin/admin)

## 许可证

MIT License
