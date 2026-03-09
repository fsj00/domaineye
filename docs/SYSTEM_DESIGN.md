# DomainEye - DNS 监控与探测系统设计方案

## 1. 技术栈选型

| 组件 | 选型 | 版本 | 理由 |
|------|------|------|------|
| **后端语言** | Go | 1.22+ | 高性能、原生并发、DNS 库成熟 |
| **Web 框架** | Gin | v1.9+ | 轻量、高性能、中间件丰富 |
| **数据库** | PostgreSQL | 15+ | 关系型数据存储 |
| **时序扩展** | TimescaleDB | 2.11+ | 时序数据优化、自动分区 |
| **任务队列** | Asynq | v0.24+ | 基于 Redis 的分布式任务队列 |
| **DNS 库** | miekg/dns | v1.1+ | Go 标准 DNS 库 |
| **缓存** | Redis | 7+ | 任务状态缓存、分布式锁 |
| **配置** | Viper | v1.18+ | 多格式配置支持 |
| **ORM** | GORM | v1.25+ | 数据库操作 |
| **日志** | Zap | v1.26+ | 高性能结构化日志 |

---

## 2. 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         DomainEye 系统架构                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌──────────────┐         ┌──────────────┐                      │
│  │   REST API   │◄───────►│   Web UI     │                      │
│  │   (Gin)      │         │   (React)    │                      │
│  └──────┬───────┘         └──────────────┘                      │
│         │                                                        │
│         ▼                                                        │
│  ┌─────────────────────────────────────────┐                     │
│  │           API Layer (Gin)                │                     │
│  │  ┌─────────┐ ┌─────────┐ ┌───────────┐ │                     │
│  │  │DNS服务  │ │解析任务 │ │结果查询   │ │                     │
│  │  │Handler  │ │Handler  │ │Handler    │ │                     │
│  │  └────┬────┘ └────┬────┘ └─────┬─────┘ │                     │
│  └───────┼───────────┼────────────┼───────┘                     │
│          │           │            │                              │
│          ▼           ▼            ▼                              │
│  ┌─────────────────────────────────────────┐                     │
│  │         Service Layer                   │                     │
│  │  ┌─────────┐ ┌─────────┐ ┌───────────┐ │                     │
│  │  │DNS服务  │ │任务调度 │ │结果分析   │ │                     │
│  │  │Service  │ │Service  │ │Service    │ │                     │
│  │  └────┬────┘ └────┬────┘ └─────┬─────┘ │                     │
│  └───────┼───────────┼────────────┼───────┘                     │
│          │           │            │                              │
│          ▼           ▼            ▼                              │
│  ┌─────────────────────────────────────────┐                     │
│  │         Repository Layer                │                     │
│  │  ┌─────────┐ ┌─────────┐ ┌───────────┐ │                     │
│  │  │DNS服务  │ │解析任务 │ │执行结果   │ │                     │
│  │  │Repo     │ │Repo     │ │Repo       │ │                     │
│  │  └────┬────┘ └────┬────┘ └─────┬─────┘ │                     │
│  └───────┼───────────┼────────────┼───────┘                     │
│          │           │            │                              │
│          ▼           ▼            ▼                              │
│  ┌─────────────────────────────────────────┐                     │
│  │         Data Layer                      │                     │
│  │  ┌─────────┐ ┌─────────┐ ┌───────────┐ │                     │
│  │  │PostgreSQL│ │Timescale│ │   Redis   │ │                     │
│  │  │(元数据) │ │DB(时序) │ │ (缓存)    │ │                     │
│  │  └─────────┘ └─────────┘ └───────────┘ │                     │
│  └─────────────────────────────────────────┘                     │
│                                                                  │
│  ┌─────────────────────────────────────────┐                     │
│  │         Worker Layer (Asynq)            │                     │
│  │  ┌─────────┐ ┌─────────┐ ┌───────────┐ │                     │
│  │  │DNS健康  │ │域名解析 │ │结果分析   │ │                     │
│  │  │检测Worker│ │Worker   │ │Worker     │ │                     │
│  │  └─────────┘ └─────────┘ └───────────┘ │                     │
│  └─────────────────────────────────────────┘                     │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## 3. 核心流程设计

### 3.1 DNS 服务器健康检测流程

```
┌─────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────┐
│ 定时器   │────►│ 创建检测任务 │────►│ Asynq队列   │────►│ Worker  │
│(Cron)   │     │ (API/内部)  │     │ (Redis)     │     │ 消费任务 │
└─────────┘     └─────────────┘     └─────────────┘     └────┬────┘
                                                              │
                                                              ▼
┌─────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────┐
│ 更新状态 │◄────│ 存储结果    │◄────│ 并发探测    │◄────│ 获取启用  │
│(DB)     │     │ (Timescale) │     │ (miekg/dns) │     │ DNS列表   │
└─────────┘     └─────────────┘     └─────────────┘     └─────────┘
```

**流程说明**:
1. Cron 定时触发（可配置周期，默认 5 分钟）
2. 创建健康检测任务，放入 Asynq 队列
3. Worker 消费任务，获取所有启用的 DNS 服务器列表
4. 并发探测每个 DNS 服务器（查询根域名 "."）
5. 记录响应时间和状态到 TimescaleDB
6. 更新 DNS 服务器当前状态

### 3.2 域名解析任务流程

```
┌─────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────┐
│ 用户提交 │────►│ 创建解析任务 │────►│ 判断任务类型 │────►│ 一次性   │
│ 解析请求 │     │ (API)       │     │             │     │ 立即执行 │
└─────────┘     └─────────────┘     └─────────────┘     └────┬────┘
                                                              │
                         ┌────────────────────────────────────┘
                         │
                         ▼
                    ┌─────────┐
                    │ 周期任务 │
                    │ 创建Cron │
                    └────┬────┘
                         │
                         ▼
┌─────────┐     ┌─────────────┐     ┌─────────────┐     ┌─────────┐
│ 存储结果 │◄────│ 并发查询    │◄────│ Worker执行  │◄────│ 获取启用  │
│(Timescale)│    │ 所有DNS     │     │ 解析任务    │     │ DNS列表   │
└─────────┘     └─────────────┘     └─────────────┘     └─────────┘
```

**流程说明**:
1. 用户通过 API 提交解析任务（域名 + 任务类型）
2. 系统创建任务记录，生成唯一 TaskID
3. 一次性任务：立即放入队列执行
4. 周期任务：创建 Cron 定时器，按周期触发
5. Worker 执行时，并发查询所有启用的 DNS 服务器
6. 聚合所有结果，存储到 TimescaleDB
7. 更新任务状态和结果摘要

---

## 4. API 接口定义

### 4.1 DNS 服务管理接口

#### 创建 DNS 服务器
```http
POST /api/v1/dns-servers
Content-Type: application/json

{
  "ip": "8.8.8.8",
  "port": 53,
  "protocol": "udp",
  "name": "Google DNS",
  "description": "Google Public DNS",
  "enabled": true
}

Response 201:
{
  "id": 1,
  "ip": "8.8.8.8",
  "port": 53,
  "protocol": "udp",
  "name": "Google DNS",
  "description": "Google Public DNS",
  "enabled": true,
  "status": "unknown",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

#### 获取 DNS 服务器列表
```http
GET /api/v1/dns-servers?page=1&page_size=20&enabled=true

Response 200:
{
  "total": 100,
  "page": 1,
  "page_size": 20,
  "data": [
    {
      "id": 1,
      "ip": "8.8.8.8",
      "port": 53,
      "protocol": "udp",
      "name": "Google DNS",
      "enabled": true,
      "status": "online",
      "last_check_at": "2024-01-15T10:30:00Z",
      "response_time_ms": 15
    }
  ]
}
```

#### 获取 DNS 服务器健康历史
```http
GET /api/v1/dns-servers/{id}/health-logs?start_time=2024-01-01T00:00:00Z&end_time=2024-01-15T23:59:59Z

Response 200:
{
  "total": 1440,
  "data": [
    {
      "id": 1,
      "dns_server_id": 1,
      "status": "online",
      "response_time_ms": 15,
      "checked_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

### 4.2 域名解析任务接口

#### 创建解析任务
```http
POST /api/v1/resolve-tasks
Content-Type: application/json

{
  "domain": "example.com",
  "record_types": ["A", "AAAA"],
  "task_type": "periodic",
  "interval": "10m",
  "description": "监控 example.com 解析"
}

Response 201:
{
  "task_id": "task_abc123",
  "domain": "example.com",
  "record_types": ["A", "AAAA"],
  "task_type": "periodic",
  "interval": "10m",
  "status": "active",
  "created_at": "2024-01-15T10:30:00Z",
  "next_run_at": "2024-01-15T10:40:00Z"
}
```

#### 获取任务详情
```http
GET /api/v1/resolve-tasks/{task_id}

Response 200:
{
  "task_id": "task_abc123",
  "domain": "example.com",
  "record_types": ["A", "AAAA"],
  "task_type": "periodic",
  "interval": "10m",
  "status": "active",
  "total_executions": 100,
  "last_execution_at": "2024-01-15T10:30:00Z",
  "created_at": "2024-01-15T10:30:00Z"
}
```

#### 获取任务执行结果
```http
GET /api/v1/resolve-tasks/{task_id}/results?page=1&page_size=20

Response 200:
{
  "total": 100,
  "page": 1,
  "page_size": 20,
  "data": [
    {
      "execution_id": "exec_xyz789",
      "executed_at": "2024-01-15T10:30:00Z",
      "status": "completed",
      "summary": {
        "total_dns": 10,
        "success_count": 9,
        "failed_count": 1,
        "unique_ips": ["93.184.216.34", "2606:2800:220:1:248:1893:25c8:1946"]
      },
      "details": [
        {
          "dns_server_id": 1,
          "dns_server_ip": "8.8.8.8",
          "status": "success",
          "response_time_ms": 25,
          "records": [
            {"type": "A", "value": "93.184.216.34"},
            {"type": "AAAA", "value": "2606:2800:220:1:248:1893:25c8:1946"}
          ]
        }
      ]
    }
  ]
}
```

#### 对比两次执行结果
```http
POST /api/v1/resolve-tasks/{task_id}/compare
Content-Type: application/json

{
  "execution_id_1": "exec_xyz789",
  "execution_id_2": "exec_abc456"
}

Response 200:
{
  "execution_id_1": "exec_xyz789",
  "execution_id_2": "exec_abc456",
  "executed_at_1": "2024-01-15T10:30:00Z",
  "executed_at_2": "2024-01-15T10:40:00Z",
  "differences": {
    "added_ips": ["192.0.2.1"],
    "removed_ips": ["198.51.100.1"],
    "dns_changes": [
      {
        "dns_server_ip": "8.8.8.8",
        "change_type": "response_time",
        "old_value": "15ms",
        "new_value": "45ms"
      }
    ]
  }
}
```

---

## 5. 数据库设计

### 5.1 表结构

#### dns_servers - DNS 服务器表
```sql
CREATE TABLE dns_servers (
    id SERIAL PRIMARY KEY,
    ip INET NOT NULL,
    port INTEGER NOT NULL DEFAULT 53,
    protocol VARCHAR(10) NOT NULL DEFAULT 'udp', -- udp, tcp, doh, dot
    name VARCHAR(100),
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT true,
    status VARCHAR(20) NOT NULL DEFAULT 'unknown', -- unknown, online, offline, timeout
    last_check_at TIMESTAMPTZ,
    response_time_ms INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_port CHECK (port > 0 AND port <= 65535),
    CONSTRAINT valid_protocol CHECK (protocol IN ('udp', 'tcp', 'doh', 'dot'))
);

CREATE INDEX idx_dns_servers_enabled ON dns_servers(enabled);
CREATE INDEX idx_dns_servers_status ON dns_servers(status);
```

#### dns_health_logs - DNS 健康检测日志表 (TimescaleDB  hypertable)
```sql
CREATE TABLE dns_health_logs (
    id SERIAL,
    dns_server_id INTEGER NOT NULL REFERENCES dns_servers(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL,
    response_time_ms INTEGER,
    error_message TEXT,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 转换为 TimescaleDB hypertable
SELECT create_hypertable('dns_health_logs', 'checked_at', chunk_time_interval => INTERVAL '1 day');

CREATE INDEX idx_health_logs_server_time ON dns_health_logs(dns_server_id, checked_at DESC);
```

#### resolve_tasks - 解析任务表
```sql
CREATE TABLE resolve_tasks (
    task_id VARCHAR(32) PRIMARY KEY,
    domain VARCHAR(255) NOT NULL,
    record_types VARCHAR(10)[] NOT NULL DEFAULT ARRAY['A'],
    task_type VARCHAR(20) NOT NULL, -- once, periodic
    interval_minutes INTEGER, -- 周期任务的间隔（分钟）
    status VARCHAR(20) NOT NULL DEFAULT 'active', -- active, paused, completed, failed
    description TEXT,
    total_executions INTEGER NOT NULL DEFAULT 0,
    last_execution_at TIMESTAMPTZ,
    next_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_task_type CHECK (task_type IN ('once', 'periodic')),
    CONSTRAINT valid_interval CHECK (interval_minutes IS NULL OR interval_minutes > 0)
);

CREATE INDEX idx_resolve_tasks_status ON resolve_tasks(status);
CREATE INDEX idx_resolve_tasks_next_run ON resolve_tasks(next_run_at) WHERE status = 'active';
```

#### resolve_executions - 解析执行记录表 (TimescaleDB hypertable)
```sql
CREATE TABLE resolve_executions (
    execution_id VARCHAR(32) PRIMARY KEY,
    task_id VARCHAR(32) NOT NULL REFERENCES resolve_tasks(task_id) ON DELETE CASCADE,
    executed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status VARCHAR(20) NOT NULL, -- running, completed, failed, timeout
    total_dns INTEGER NOT NULL DEFAULT 0,
    success_count INTEGER NOT NULL DEFAULT 0,
    failed_count INTEGER NOT NULL DEFAULT 0,
    unique_ips INET[],
    execution_time_ms INTEGER
);

-- 转换为 TimescaleDB hypertable
SELECT create_hypertable('resolve_executions', 'executed_at', chunk_time_interval => INTERVAL '1 day');

CREATE INDEX idx_executions_task_time ON resolve_executions(task_id, executed_at DESC);
```

#### resolve_results - 详细解析结果表
```sql
CREATE TABLE resolve_results (
    id BIGSERIAL PRIMARY KEY,
    execution_id VARCHAR(32) NOT NULL REFERENCES resolve_executions(execution_id) ON DELETE CASCADE,
    dns_server_id INTEGER NOT NULL REFERENCES dns_servers(id),
    status VARCHAR(20) NOT NULL, -- success, failed, timeout
    response_time_ms INTEGER,
    records JSONB, -- [{"type": "A", "value": "1.2.3.4"}, ...]
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_results_execution ON resolve_results(execution_id);
CREATE INDEX idx_results_server ON resolve_results(dns_server_id);
```

---

## 6. 关键实现考量

### 6.1 并发 DNS 查询实现

使用 Go 的 goroutine + channel 实现并发查询：

```go
// ConcurrentDNSQuery 并发查询多个 DNS 服务器
func ConcurrentDNSQuery(servers []DNSServer, domain string, recordType uint16) []DNSResult {
    var wg sync.WaitGroup
    resultChan := make(chan DNSResult, len(servers))
    
    // 限制并发数
    semaphore := make(chan struct{}, 20)
    
    for _, server := range servers {
        wg.Add(1)
        go func(s DNSServer) {
            defer wg.Done()
            
            semaphore <- struct{}{}        // 获取信号量
            defer func() { <-semaphore }() // 释放信号量
            
            result := queryDNS(s, domain, recordType)
            resultChan <- result
        }(server)
    }
    
    // 等待所有查询完成
    go func() {
        wg.Wait()
        close(resultChan)
    }()
    
    // 收集结果
    var results []DNSResult
    for r := range resultChan {
        results = append(results, r)
    }
    
    return results
}
```

### 6.2 任务调度设计

使用 Asynq 实现分布式任务调度：

```go
// 任务类型定义
const (
    TaskTypeDNSHealthCheck = "dns:health_check"
    TaskTypeResolveDomain  = "dns:resolve_domain"
)

// 健康检测任务
func ScheduleHealthCheck() {
    // 周期性任务使用 Cron
    entryID, err := scheduler.Register(
        "*/5 * * * *", // 每5分钟
        asynq.NewTask(TaskTypeDNSHealthCheck, nil),
    )
}

// 解析任务
func EnqueueResolveTask(task ResolveTask) error {
    payload, _ := json.Marshal(task)
    
    if task.TaskType == "once" {
        // 一次性任务立即执行
        _, err := client.Enqueue(
            asynq.NewTask(TaskTypeResolveDomain, payload),
        )
        return err
    } else {
        // 周期任务创建 Cron
        _, err := scheduler.Register(
            fmt.Sprintf("*/%d * * * *", task.IntervalMinutes),
            asynq.NewTask(TaskTypeResolveDomain, payload),
        )
        return err
    }
}
```

### 6.3 时序数据存储优化

TimescaleDB 优化策略：

1. **自动分区**: 按时间自动分区，提高查询性能
2. **数据保留策略**: 自动清理过期数据
3. **连续聚合**: 预计算常用统计指标

```sql
-- 创建连续聚合视图（每小时统计）
CREATE MATERIALIZED VIEW dns_health_hourly
WITH (timescaledb.continuous) AS
SELECT
    dns_server_id,
    time_bucket('1 hour', checked_at) AS bucket,
    COUNT(*) AS check_count,
    AVG(response_time_ms) AS avg_response_time,
    COUNT(*) FILTER (WHERE status = 'online') AS online_count
FROM dns_health_logs
GROUP BY dns_server_id, bucket;

-- 数据保留策略（保留30天）
SELECT add_retention_policy('dns_health_logs', INTERVAL '30 days');
```

---

## 7. 部署架构

### Docker Compose 配置

```yaml
version: '3.8'

services:
  api:
    build: .
    command: ["/app/api"]
    ports:
      - "8080:8080"
    environment:
      - DATABASE_URL=postgres://user:pass@postgres:5432/domaineye
      - REDIS_URL=redis:6379
    depends_on:
      - postgres
      - redis

  worker:
    build: .
    command: ["/app/worker"]
    environment:
      - DATABASE_URL=postgres://user:pass@postgres:5432/domaineye
      - REDIS_URL=redis:6379
    depends_on:
      - postgres
      - redis
    deploy:
      replicas: 3

  postgres:
    image: timescale/timescaledb:latest-pg15
    environment:
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=pass
      - POSTGRES_DB=domaineye
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data

volumes:
  postgres_data:
  redis_data:
```

---

## 8. 监控与告警

### 监控指标

| 指标 | 类型 | 说明 |
|------|------|------|
| dns_health_check_total | Counter | DNS 健康检测次数 |
| dns_health_check_duration | Histogram | DNS 健康检测耗时 |
| resolve_task_total | Counter | 解析任务执行次数 |
| resolve_task_duration | Histogram | 解析任务执行耗时 |
| resolve_execution_ips | Gauge | 每次执行返回的 IP 数量 |

### 告警规则

1. **DNS 服务器离线**: 连续 3 次检测失败
2. **解析任务失败**: 任务执行失败率 > 10%
3. **响应时间异常**: DNS 响应时间 > 500ms
4. **IP 变化**: 域名解析结果 IP 发生变化

---

## 9. 项目目录结构

```
DomainEye/
├── cmd/
│   ├── api/              # API 服务入口
│   │   └── main.go
│   └── worker/           # Worker 服务入口
│       └── main.go
├── internal/
│   ├── config/           # 配置管理
│   │   └── config.go
│   ├── handler/          # HTTP 处理器
│   │   ├── dns_server.go
│   │   └── resolve_task.go
│   ├── service/          # 业务逻辑层
│   │   ├── dns_service.go
│   │   ├── task_service.go
│   │   └── health_service.go
│   ├── repository/       # 数据访问层
│   │   ├── dns_repo.go
│   │   ├── task_repo.go
│   │   └── result_repo.go
│   ├── model/            # 数据模型
│   │   ├── dns.go
│   │   ├── task.go
│   │   └── result.go
│   ├── worker/           # 任务处理器
│   │   ├── health_worker.go
│   │   └── resolve_worker.go
│   └── middleware/       # 中间件
│       ├── auth.go
│       └── logger.go
├── pkg/
│   ├── dnsutil/          # DNS 工具
│   │   └── resolver.go
│   └── validator/        # 验证器
│       └── validator.go
├── migrations/           # 数据库迁移
│   └── 001_init.sql
├── scripts/              # 脚本
│   └── setup.sh
├── docs/                 # 文档
│   └── SYSTEM_DESIGN.md
├── docker-compose.yml
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

---

## 10. 开发计划

### Phase 1: 基础架构 (Week 1)
- [ ] 项目初始化，目录结构搭建
- [ ] 数据库表结构创建
- [ ] 基础 API 框架搭建

### Phase 2: DNS 服务管理 (Week 2)
- [ ] DNS 服务器 CRUD 接口
- [ ] 健康检测 Worker
- [ ] 健康历史查询

### Phase 3: 解析任务 (Week 3)
- [ ] 任务提交接口
- [ ] 解析 Worker
- [ ] 结果存储与查询

### Phase 4: 高级功能 (Week 4)
- [ ] 结果对比功能
- [ ] 监控告警
- [ ] 性能优化

### Phase 5: 部署与文档 (Week 5)
- [ ] Docker 部署
- [ ] 完整测试
- [ ] 文档完善
