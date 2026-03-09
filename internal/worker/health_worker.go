package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/fsj00/domaineye/internal/service"
	"github.com/hibiken/asynq"
)

// 任务类型常量
const (
	TaskTypeDNSHealthCheck = "dns:health_check"
	TaskTypeResolveDomain  = "dns:resolve_domain"
)

// HealthCheckPayload 健康检测任务负载
type HealthCheckPayload struct {
	ServerID uint `json:"server_id"`
}

// HealthWorker 健康检测Worker
type HealthWorker struct {
	dnsService *service.DNSServerService
}

// NewHealthWorker 创建Worker
func NewHealthWorker(dnsService *service.DNSServerService) *HealthWorker {
	return &HealthWorker{dnsService: dnsService}
}

// ProcessHealthCheckTask 处理健康检测任务
func (w *HealthWorker) ProcessHealthCheckTask(ctx context.Context, t *asynq.Task) error {
	var payload HealthCheckPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// 设置超时
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// 执行健康检测
	if err := w.dnsService.PerformHealthCheck(ctx, payload.ServerID); err != nil {
		return fmt.Errorf("failed to perform health check: %w", err)
	}

	return nil
}

// HealthCheckAllPayload 全量健康检测负载
type HealthCheckAllPayload struct{}

// ProcessHealthCheckAllTask 处理全量健康检测任务
func (w *HealthWorker) ProcessHealthCheckAllTask(ctx context.Context, t *asynq.Task) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	if err := w.dnsService.PerformHealthCheckAll(ctx); err != nil {
		return fmt.Errorf("failed to perform health check all: %w", err)
	}

	return nil
}
