package repository

import (
	"context"
	"time"

	"github.com/fsj00/domaineye/internal/model"
	"gorm.io/gorm"
)

// DNSServerRepository DNS服务器仓库
type DNSServerRepository struct {
	db *gorm.DB
}

// NewDNSServerRepository 创建仓库
func NewDNSServerRepository(db *gorm.DB) *DNSServerRepository {
	return &DNSServerRepository{db: db}
}

// Create 创建DNS服务器
func (r *DNSServerRepository) Create(ctx context.Context, server *model.DNSServer) error {
	return r.db.WithContext(ctx).Create(server).Error
}

// GetByID 根据ID获取
func (r *DNSServerRepository) GetByID(ctx context.Context, id uint) (*model.DNSServer, error) {
	var server model.DNSServer
	err := r.db.WithContext(ctx).First(&server, id).Error
	if err != nil {
		return nil, err
	}
	return &server, nil
}

// List 获取列表
func (r *DNSServerRepository) List(ctx context.Context, enabled *bool, page, pageSize int) ([]model.DNSServer, int64, error) {
	var servers []model.DNSServer
	var total int64

	query := r.db.WithContext(ctx).Model(&model.DNSServer{})
	if enabled != nil {
		query = query.Where("enabled = ?", *enabled)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&servers).Error
	if err != nil {
		return nil, 0, err
	}

	return servers, total, nil
}

// GetAllEnabled 获取所有启用的DNS服务器
func (r *DNSServerRepository) GetAllEnabled(ctx context.Context) ([]model.DNSServer, error) {
	var servers []model.DNSServer
	err := r.db.WithContext(ctx).Where("enabled = ?", true).Find(&servers).Error
	return servers, err
}

// Update 更新
func (r *DNSServerRepository) Update(ctx context.Context, server *model.DNSServer) error {
	return r.db.WithContext(ctx).Save(server).Error
}

// Delete 删除
func (r *DNSServerRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.DNSServer{}, id).Error
}

// UpdateStatus 更新状态
func (r *DNSServerRepository) UpdateStatus(ctx context.Context, id uint, status string, responseTimeMs int) error {
	updates := map[string]interface{}{
		"status":           status,
		"response_time_ms": responseTimeMs,
		"last_check_at":    time.Now(),
	}
	return r.db.WithContext(ctx).Model(&model.DNSServer{}).Where("id = ?", id).Updates(updates).Error
}

// CreateHealthLog 创建健康检测日志
func (r *DNSServerRepository) CreateHealthLog(ctx context.Context, log *model.DNSHealthLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

// GetHealthLogs 获取健康检测日志
func (r *DNSServerRepository) GetHealthLogs(ctx context.Context, serverID uint, startTime, endTime *time.Time, page, pageSize int) ([]model.DNSHealthLog, int64, error) {
	var logs []model.DNSHealthLog
	var total int64

	query := r.db.WithContext(ctx).Model(&model.DNSHealthLog{}).Where("dns_server_id = ?", serverID)

	if startTime != nil {
		query = query.Where("checked_at >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("checked_at <= ?", *endTime)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err = query.Order("checked_at DESC").Offset(offset).Limit(pageSize).Find(&logs).Error
	if err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}
