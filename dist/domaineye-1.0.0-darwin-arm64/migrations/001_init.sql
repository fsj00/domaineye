-- DomainEye 数据库初始化脚本
-- 支持 PostgreSQL + TimescaleDB

-- 1. 创建 DNS 服务器表
CREATE TABLE IF NOT EXISTS dns_servers (
    id SERIAL PRIMARY KEY,
    ip INET NOT NULL,
    port INTEGER NOT NULL DEFAULT 53,
    protocol VARCHAR(10) NOT NULL DEFAULT 'udp',
    name VARCHAR(100),
    description TEXT,
    enabled BOOLEAN NOT NULL DEFAULT true,
    status VARCHAR(20) NOT NULL DEFAULT 'unknown',
    last_check_at TIMESTAMPTZ,
    response_time_ms INTEGER,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_port CHECK (port > 0 AND port <= 65535),
    CONSTRAINT valid_protocol CHECK (protocol IN ('udp', 'tcp', 'doh', 'dot'))
);

CREATE INDEX IF NOT EXISTS idx_dns_servers_enabled ON dns_servers(enabled);
CREATE INDEX IF NOT EXISTS idx_dns_servers_status ON dns_servers(status);

-- 2. 创建 DNS 健康检测日志表
CREATE TABLE IF NOT EXISTS dns_health_logs (
    id SERIAL,
    dns_server_id INTEGER NOT NULL REFERENCES dns_servers(id) ON DELETE CASCADE,
    status VARCHAR(20) NOT NULL,
    response_time_ms INTEGER,
    error_message TEXT,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- 转换为 TimescaleDB hypertable (如果 TimescaleDB 已安装)
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('dns_health_logs', 'checked_at', 
            chunk_time_interval => INTERVAL '1 day', 
            if_not_exists => TRUE);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_health_logs_server_time 
    ON dns_health_logs(dns_server_id, checked_at DESC);

-- 3. 创建解析任务表
CREATE TABLE IF NOT EXISTS resolve_tasks (
    id SERIAL PRIMARY KEY,
    task_id VARCHAR(32) UNIQUE NOT NULL,
    domain VARCHAR(255) NOT NULL,
    record_types VARCHAR(10)[] NOT NULL DEFAULT ARRAY['A'],
    task_type VARCHAR(20) NOT NULL,
    interval_minutes INTEGER,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    description TEXT,
    total_executions INTEGER NOT NULL DEFAULT 0,
    last_execution_at TIMESTAMPTZ,
    next_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    CONSTRAINT valid_task_type CHECK (task_type IN ('once', 'periodic')),
    CONSTRAINT valid_interval CHECK (interval_minutes IS NULL OR interval_minutes > 0)
);

CREATE INDEX IF NOT EXISTS idx_resolve_tasks_status ON resolve_tasks(status);
CREATE INDEX IF NOT EXISTS idx_resolve_tasks_next_run 
    ON resolve_tasks(next_run_at) WHERE status = 'active';

-- 4. 创建解析执行记录表
CREATE TABLE IF NOT EXISTS resolve_executions (
    id SERIAL,
    execution_id VARCHAR(32) UNIQUE NOT NULL,
    task_id VARCHAR(32) NOT NULL REFERENCES resolve_tasks(task_id) ON DELETE CASCADE,
    executed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status VARCHAR(20) NOT NULL,
    total_dns INTEGER NOT NULL DEFAULT 0,
    success_count INTEGER NOT NULL DEFAULT 0,
    failed_count INTEGER NOT NULL DEFAULT 0,
    unique_ips INET[],
    execution_time_ms INTEGER
);

-- 转换为 TimescaleDB hypertable
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('resolve_executions', 'executed_at', 
            chunk_time_interval => INTERVAL '1 day',
            if_not_exists => TRUE);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_executions_task_time 
    ON resolve_executions(task_id, executed_at DESC);

-- 5. 创建详细解析结果表
CREATE TABLE IF NOT EXISTS resolve_results (
    id BIGSERIAL PRIMARY KEY,
    execution_id VARCHAR(32) NOT NULL REFERENCES resolve_executions(execution_id) ON DELETE CASCADE,
    dns_server_id INTEGER NOT NULL REFERENCES dns_servers(id),
    status VARCHAR(20) NOT NULL,
    response_time_ms INTEGER,
    records JSONB,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_results_execution ON resolve_results(execution_id);
CREATE INDEX IF NOT EXISTS idx_results_server ON resolve_results(dns_server_id);

-- 6. 创建更新时间戳触发器
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_dns_servers_updated_at 
    BEFORE UPDATE ON dns_servers 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_resolve_tasks_updated_at 
    BEFORE UPDATE ON resolve_tasks 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- 7. 插入示例数据
INSERT INTO dns_servers (ip, port, protocol, name, description, enabled) VALUES
    ('8.8.8.8'::inet, 53, 'udp', 'Google DNS', 'Google Public DNS', true),
    ('8.8.4.4'::inet, 53, 'udp', 'Google DNS Secondary', 'Google Public DNS Secondary', true),
    ('1.1.1.1'::inet, 53, 'udp', 'Cloudflare DNS', 'Cloudflare Public DNS', true),
    ('1.0.0.1'::inet, 53, 'udp', 'Cloudflare DNS Secondary', 'Cloudflare Public DNS Secondary', true),
    ('223.5.5.5'::inet, 53, 'udp', 'AliDNS', 'Alibaba Public DNS', true),
    ('223.6.6.6'::inet, 53, 'udp', 'AliDNS Secondary', 'Alibaba Public DNS Secondary', true),
    ('114.114.114.114'::inet, 53, 'udp', '114DNS', '114 Public DNS', true),
    ('119.29.29.29'::inet, 53, 'udp', 'DNSPod', 'DNSPod Public DNS', true)
ON CONFLICT DO NOTHING;
