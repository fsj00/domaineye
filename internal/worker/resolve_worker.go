package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/fsj00/domaineye/internal/service"
	"github.com/hibiken/asynq"
)

// ResolveTaskPayload 解析任务负载
type ResolveTaskPayload struct {
	TaskID string `json:"task_id"`
}

// ResolveWorker 解析任务Worker
type ResolveWorker struct {
	taskService *service.TaskService
}

// NewResolveWorker 创建Worker
func NewResolveWorker(taskService *service.TaskService) *ResolveWorker {
	return &ResolveWorker{taskService: taskService}
}

// ProcessResolveTask 处理解析任务
func (w *ResolveWorker) ProcessResolveTask(ctx context.Context, t *asynq.Task) error {
	var payload ResolveTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	// 设置超时
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	// 执行解析
	if err := w.taskService.PerformResolve(ctx, payload.TaskID); err != nil {
		return fmt.Errorf("failed to perform resolve: %w", err)
	}

	return nil
}
