package repository

import (
	"context"
	"time"

	"github.com/fsj00/domaineye/internal/model"
	"gorm.io/gorm"
)

// TaskRepository 任务仓库
type TaskRepository struct {
	db *gorm.DB
}

// NewTaskRepository 创建仓库
func NewTaskRepository(db *gorm.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// Create 创建任务
func (r *TaskRepository) Create(ctx context.Context, task *model.ResolveTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByTaskID 根据TaskID获取
func (r *TaskRepository) GetByTaskID(ctx context.Context, taskID string) (*model.ResolveTask, error) {
	var task model.ResolveTask
	err := r.db.WithContext(ctx).Where("task_id = ?", taskID).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// List 获取任务列表
func (r *TaskRepository) List(ctx context.Context, status string, page, pageSize int) ([]model.ResolveTask, int64, error) {
	var tasks []model.ResolveTask
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ResolveTask{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error
	if err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// GetActivePeriodicTasks 获取活跃的周期任务
func (r *TaskRepository) GetActivePeriodicTasks(ctx context.Context) ([]model.ResolveTask, error) {
	var tasks []model.ResolveTask
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("task_type = ? AND status = ?", model.TaskTypePeriodic, model.TaskStatusActive).
		Where("next_run_at IS NULL OR next_run_at <= ?", now).
		Find(&tasks).Error
	return tasks, err
}

// Update 更新任务
func (r *TaskRepository) Update(ctx context.Context, task *model.ResolveTask) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// UpdateExecutionInfo 更新执行信息
func (r *TaskRepository) UpdateExecutionInfo(ctx context.Context, taskID string, executionTime time.Time) error {
	updates := map[string]interface{}{
		"total_executions":   gorm.Expr("total_executions + 1"),
		"last_execution_at":  executionTime,
		"next_run_at":        gorm.Expr("CASE WHEN interval_minutes IS NOT NULL THEN ? + interval_minutes * interval '1 minute' ELSE NULL END", executionTime),
	}
	return r.db.WithContext(ctx).Model(&model.ResolveTask{}).Where("task_id = ?", taskID).Updates(updates).Error
}

// Delete 删除任务
func (r *TaskRepository) Delete(ctx context.Context, taskID string) error {
	return r.db.WithContext(ctx).Where("task_id = ?", taskID).Delete(&model.ResolveTask{}).Error
}

// CreateExecution 创建执行记录
func (r *TaskRepository) CreateExecution(ctx context.Context, execution *model.ResolveExecution) error {
	return r.db.WithContext(ctx).Create(execution).Error
}

// GetExecutionByID 根据ID获取执行记录
func (r *TaskRepository) GetExecutionByID(ctx context.Context, executionID string) (*model.ResolveExecution, error) {
	var execution model.ResolveExecution
	err := r.db.WithContext(ctx).Where("execution_id = ?", executionID).First(&execution).Error
	if err != nil {
		return nil, err
	}
	return &execution, nil
}

// GetExecutionsByTaskID 获取任务的执行记录
func (r *TaskRepository) GetExecutionsByTaskID(ctx context.Context, taskID string, page, pageSize int) ([]model.ResolveExecution, int64, error) {
	var executions []model.ResolveExecution
	var total int64

	err := r.db.WithContext(ctx).Model(&model.ResolveExecution{}).Where("task_id = ?", taskID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("executed_at DESC").Offset(offset).Limit(pageSize).Find(&executions).Error
	if err != nil {
		return nil, 0, err
	}

	return executions, total, nil
}

// CreateResult 创建解析结果
func (r *TaskRepository) CreateResult(ctx context.Context, result *model.ResolveResult) error {
	return r.db.WithContext(ctx).Create(result).Error
}

// GetResultsByExecutionID 获取执行结果的详细信息
func (r *TaskRepository) GetResultsByExecutionID(ctx context.Context, executionID string) ([]model.ResolveResult, error) {
	var results []model.ResolveResult
	err := r.db.WithContext(ctx).Where("execution_id = ?", executionID).Find(&results).Error
	return results, err
}
