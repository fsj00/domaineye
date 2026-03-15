package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/fsj00/domaineye/internal/constant"
	"github.com/fsj00/domaineye/internal/model"
	"github.com/fsj00/domaineye/pkg/dnsutil"
	"github.com/hibiken/asynq"
)

// DNSServerRepositoryInterface DNS服务器仓库接口
type DNSServerRepositoryInterface interface {
	Create(ctx context.Context, server *model.DNSServer) error
	GetByID(ctx context.Context, id uint) (*model.DNSServer, error)
	List(ctx context.Context, enabled *bool, page, pageSize int) ([]model.DNSServer, int64, error)
	GetAllEnabled(ctx context.Context) ([]model.DNSServer, error)
	Update(ctx context.Context, server *model.DNSServer) error
	Delete(ctx context.Context, id uint) error
	UpdateStatus(ctx context.Context, id uint, status string, responseTimeMs int) error
	CreateHealthLog(ctx context.Context, log *model.DNSHealthLog) error
	GetHealthLogs(ctx context.Context, serverID uint, startTime, endTime *time.Time, page, pageSize int) ([]model.DNSHealthLog, int64, error)
}

// DNSServerService DNS服务器服务
type DNSServerService struct {
	repo     DNSServerRepositoryInterface
	resolver *dnsutil.Resolver
	client   *asynq.Client
}

// DNSServerFilter 过滤器
type DNSServerFilter struct {
	Page     int
	PageSize int
	Enabled  *bool
}

// NewDNSServerService 创建服务
func NewDNSServerService(repo DNSServerRepositoryInterface, resolver *dnsutil.Resolver, client *asynq.Client) *DNSServerService {
	return &DNSServerService{
		repo:     repo,
		resolver: resolver,
		client:   client,
	}
}

// Create 创建DNS服务器
func (s *DNSServerService) Create(ctx context.Context, server *model.DNSServer) error {
	if server.Port == 0 {
		server.Port = 53
	}
	if server.Protocol == "" {
		server.Protocol = model.DNSProtocolUDP
	}
	server.Status = model.DNSStatusUnknown
	return s.repo.Create(ctx, server)
}

// GetByID 根据ID获取
func (s *DNSServerService) GetByID(ctx context.Context, id uint) (*model.DNSServer, error) {
	return s.repo.GetByID(ctx, id)
}

// List 获取列表
func (s *DNSServerService) List(ctx context.Context, filter DNSServerFilter) ([]model.DNSServer, int64, error) {
	return s.repo.List(ctx, filter.Enabled, filter.Page, filter.PageSize)
}

// Update 更新
func (s *DNSServerService) Update(ctx context.Context, server *model.DNSServer) error {
	return s.repo.Update(ctx, server)
}

// Delete 删除
func (s *DNSServerService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

// GetHealthLogs 获取健康检测日志
func (s *DNSServerService) GetHealthLogs(ctx context.Context, serverID uint, startTime, endTime *time.Time, page, pageSize int) ([]model.DNSHealthLog, int64, error) {
	return s.repo.GetHealthLogs(ctx, serverID, startTime, endTime, page, pageSize)
}

// TriggerHealthCheck 触发健康检测
func (s *DNSServerService) TriggerHealthCheck(ctx context.Context, serverID uint) error {
	// 创建异步任务
	payload := HealthCheckPayload{ServerID: serverID}
	data, _ := json.Marshal(payload)
	
	task := asynq.NewTask(constant.TaskTypeDNSHealthCheck, data)
	_, err := s.client.Enqueue(task)
	return err
}

// PerformHealthCheck 执行健康检测
func (s *DNSServerService) PerformHealthCheck(ctx context.Context, serverID uint) error {
	// 获取DNS服务器
	server, err := s.repo.GetByID(ctx, serverID)
	if err != nil {
		return err
	}

	// 执行健康检测
	result := s.resolver.HealthCheck(*server)

	// 创建健康日志
	log := &model.DNSHealthLog{
		DNSServerID:    serverID,
		Status:         result.Status,
		ResponseTimeMs: result.ResponseTimeMs,
		ErrorMessage:   result.ErrorMessage,
		CheckedAt:      time.Now(),
	}

	if err := s.repo.CreateHealthLog(ctx, log); err != nil {
		return err
	}

	// 更新服务器状态
	return s.repo.UpdateStatus(ctx, serverID, result.Status, result.ResponseTimeMs)
}

// HealthCheckPayload 健康检测任务负载
type HealthCheckPayload struct {
	ServerID uint `json:"server_id"`
}

// PerformHealthCheckAll 检测所有启用的DNS服务器
func (s *DNSServerService) PerformHealthCheckAll(ctx context.Context) error {
	servers, err := s.repo.GetAllEnabled(ctx)
	if err != nil {
		return err
	}

	for _, server := range servers {
		if err := s.TriggerHealthCheck(ctx, server.ID); err != nil {
			// 记录错误但继续
			continue
		}
	}

	return nil
}
