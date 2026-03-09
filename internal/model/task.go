package model

import (
	"time"
)

// ResolveTask 域名解析任务模型
type ResolveTask struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	TaskID          string     `gorm:"type:varchar(32);uniqueIndex;not null" json:"task_id"`
	Domain          string     `gorm:"type:varchar(255);not null" json:"domain"`
	RecordTypes     []string   `gorm:"type:text[];not null" json:"record_types"`
	TaskType        string     `gorm:"type:varchar(20);not null" json:"task_type"`
	IntervalMinutes *int       `json:"interval_minutes"`
	Status          string     `gorm:"type:varchar(20);not null;default:'active'" json:"status"`
	Description     string     `gorm:"type:text" json:"description"`
	TotalExecutions int        `gorm:"not null;default:0" json:"total_executions"`
	LastExecutionAt *time.Time `json:"last_execution_at"`
	NextRunAt       *time.Time `json:"next_run_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// ResolveExecution 解析执行记录
type ResolveExecution struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	ExecutionID     string    `gorm:"type:varchar(32);uniqueIndex;not null" json:"execution_id"`
	TaskID          string    `gorm:"type:varchar(32);not null;index" json:"task_id"`
	ExecutedAt      time.Time `gorm:"not null;index" json:"executed_at"`
	Status          string    `gorm:"type:varchar(20);not null" json:"status"`
	TotalDNS        int       `gorm:"not null;default:0" json:"total_dns"`
	SuccessCount    int       `gorm:"not null;default:0" json:"success_count"`
	FailedCount     int       `gorm:"not null;default:0" json:"failed_count"`
	UniqueIPs       []string  `gorm:"type:inet[]" json:"unique_ips"`
	ExecutionTimeMs int       `json:"execution_time_ms"`
}

func (ResolveExecution) TableName() string {
	return "resolve_executions"
}

// ResolveResult 详细解析结果
type ResolveResult struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	ExecutionID    string    `gorm:"type:varchar(32);not null;index" json:"execution_id"`
	DNSServerID    uint      `gorm:"not null;index" json:"dns_server_id"`
	Status         string    `gorm:"type:varchar(20);not null" json:"status"`
	ResponseTimeMs int       `json:"response_time_ms"`
	Records        string    `gorm:"type:jsonb" json:"records"` // JSON string
	ErrorMessage   string    `gorm:"type:text" json:"error_message"`
	CreatedAt      time.Time `json:"created_at"`
}

// TaskStatus 任务状态常量
const (
	TaskStatusActive    = "active"
	TaskStatusPaused    = "paused"
	TaskStatusCompleted = "completed"
	TaskStatusFailed    = "failed"
)

// TaskType 任务类型常量
const (
	TaskTypeOnce     = "once"
	TaskTypePeriodic = "periodic"
)

// ExecutionStatus 执行状态常量
const (
	ExecutionStatusRunning   = "running"
	ExecutionStatusCompleted = "completed"
	ExecutionStatusFailed    = "failed"
	ExecutionStatusTimeout   = "timeout"
)

// ResultStatus 结果状态常量
const (
	ResultStatusSuccess = "success"
	ResultStatusFailed  = "failed"
	ResultStatusTimeout = "timeout"
)
