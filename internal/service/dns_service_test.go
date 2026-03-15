package service

import (
	"context"
	"testing"
	"time"

	"github.com/fsj00/domaineye/internal/model"
	"github.com/fsj00/domaineye/pkg/dnsutil"
)

// MockDNSServerRepository 模拟仓库
type MockDNSServerRepository struct {
	servers map[uint]*model.DNSServer
	logs    []*model.DNSHealthLog
}

func NewMockDNSServerRepository() *MockDNSServerRepository {
	return &MockDNSServerRepository{
		servers: make(map[uint]*model.DNSServer),
		logs:    make([]*model.DNSHealthLog, 0),
	}
}

func (m *MockDNSServerRepository) Create(ctx context.Context, server *model.DNSServer) error {
	server.ID = uint(len(m.servers) + 1)
	m.servers[server.ID] = server
	return nil
}

func (m *MockDNSServerRepository) GetByID(ctx context.Context, id uint) (*model.DNSServer, error) {
	if server, ok := m.servers[id]; ok {
		return server, nil
	}
	return nil, nil
}

func (m *MockDNSServerRepository) List(ctx context.Context, enabled *bool, page, pageSize int) ([]model.DNSServer, int64, error) {
	var result []model.DNSServer
	for _, s := range m.servers {
		if enabled == nil || *enabled == s.Enabled {
			result = append(result, *s)
		}
	}
	return result, int64(len(result)), nil
}

func (m *MockDNSServerRepository) GetAllEnabled(ctx context.Context) ([]model.DNSServer, error) {
	var result []model.DNSServer
	for _, s := range m.servers {
		if s.Enabled {
			result = append(result, *s)
		}
	}
	return result, nil
}

func (m *MockDNSServerRepository) Update(ctx context.Context, server *model.DNSServer) error {
	m.servers[server.ID] = server
	return nil
}

func (m *MockDNSServerRepository) Delete(ctx context.Context, id uint) error {
	delete(m.servers, id)
	return nil
}

func (m *MockDNSServerRepository) UpdateStatus(ctx context.Context, id uint, status string, responseTimeMs int) error {
	if server, ok := m.servers[id]; ok {
		server.Status = status
		server.ResponseTimeMs = responseTimeMs
		now := time.Now()
		server.LastCheckAt = &now
	}
	return nil
}

func (m *MockDNSServerRepository) CreateHealthLog(ctx context.Context, log *model.DNSHealthLog) error {
	m.logs = append(m.logs, log)
	return nil
}

func (m *MockDNSServerRepository) GetHealthLogs(ctx context.Context, serverID uint, startTime, endTime *time.Time, page, pageSize int) ([]model.DNSHealthLog, int64, error) {
	var result []model.DNSHealthLog
	for _, log := range m.logs {
		if log.DNSServerID == serverID {
			result = append(result, *log)
		}
	}
	return result, int64(len(result)), nil
}

func TestDNSServerService_Create(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	server := &model.DNSServer{
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
		Name:     "Google DNS",
		Enabled:  true,
	}

	err := service.Create(context.Background(), server)
	if err != nil {
		t.Errorf("Create failed: %v", err)
	}

	if server.ID == 0 {
		t.Error("Server ID should be assigned")
	}

	if server.Status != model.DNSStatusUnknown {
		t.Errorf("Initial status should be unknown, got %s", server.Status)
	}
}

func TestDNSServerService_Create_DefaultValues(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	// 测试默认值
	server := &model.DNSServer{
		IP:      "8.8.8.8",
		Enabled: true,
	}

	err := service.Create(context.Background(), server)
	if err != nil {
		t.Errorf("Create failed: %v", err)
	}

	if server.Port != 53 {
		t.Errorf("Default port should be 53, got %d", server.Port)
	}

	if server.Protocol != model.DNSProtocolUDP {
		t.Errorf("Default protocol should be udp, got %s", server.Protocol)
	}
}

func TestDNSServerService_GetByID(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	// 先创建一个服务器
	server := &model.DNSServer{
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
		Name:     "Google DNS",
		Enabled:  true,
	}
	service.Create(context.Background(), server)

	// 测试获取
	result, err := service.GetByID(context.Background(), server.ID)
	if err != nil {
		t.Errorf("GetByID failed: %v", err)
	}

	if result == nil {
		t.Error("Expected server to be found")
		return
	}

	if result.IP != "8.8.8.8" {
		t.Errorf("Expected IP 8.8.8.8, got %s", result.IP)
	}

	// 测试获取不存在的服务器
	result, err = service.GetByID(context.Background(), 999)
	if err != nil {
		t.Errorf("GetByID for non-existent should not error: %v", err)
	}
}

func TestDNSServerService_List(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	// 创建多个服务器
	servers := []*model.DNSServer{
		{IP: "8.8.8.8", Port: 53, Protocol: "udp", Name: "Google DNS", Enabled: true},
		{IP: "8.8.4.4", Port: 53, Protocol: "udp", Name: "Google DNS 2", Enabled: false},
		{IP: "1.1.1.1", Port: 53, Protocol: "udp", Name: "Cloudflare", Enabled: true},
	}

	for _, s := range servers {
		service.Create(context.Background(), s)
	}

	// 测试列出所有
	filter := DNSServerFilter{Page: 1, PageSize: 10}
	result, total, err := service.List(context.Background(), filter)
	if err != nil {
		t.Errorf("List failed: %v", err)
	}

	if total != 3 {
		t.Errorf("Expected total 3, got %d", total)
	}

	if len(result) != 3 {
		t.Errorf("Expected 3 servers, got %d", len(result))
	}

	// 测试按 enabled 过滤
	enabled := true
	filter = DNSServerFilter{Page: 1, PageSize: 10, Enabled: &enabled}
	result, total, err = service.List(context.Background(), filter)
	if err != nil {
		t.Errorf("List with filter failed: %v", err)
	}

	if total != 2 {
		t.Errorf("Expected total 2 enabled servers, got %d", total)
	}
}

func TestDNSServerService_Update(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	// 先创建一个服务器
	server := &model.DNSServer{
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
		Name:     "Google DNS",
		Enabled:  true,
	}
	service.Create(context.Background(), server)

	// 更新服务器
	server.Name = "Updated Google DNS"
	server.Port = 54
	err := service.Update(context.Background(), server)
	if err != nil {
		t.Errorf("Update failed: %v", err)
	}

	// 验证更新
	updated, _ := service.GetByID(context.Background(), server.ID)
	if updated.Name != "Updated Google DNS" {
		t.Errorf("Expected name 'Updated Google DNS', got %s", updated.Name)
	}
	if updated.Port != 54 {
		t.Errorf("Expected port 54, got %d", updated.Port)
	}
}

func TestDNSServerService_Delete(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	// 先创建一个服务器
	server := &model.DNSServer{
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
		Name:     "Google DNS",
		Enabled:  true,
	}
	service.Create(context.Background(), server)

	// 删除服务器
	err := service.Delete(context.Background(), server.ID)
	if err != nil {
		t.Errorf("Delete failed: %v", err)
	}

	// 验证删除
	deleted, _ := service.GetByID(context.Background(), server.ID)
	if deleted != nil {
		t.Error("Expected server to be deleted")
	}
}

func TestDNSServerService_GetHealthLogs(t *testing.T) {
	repo := NewMockDNSServerRepository()
	resolver := dnsutil.NewResolver(5 * time.Second)
	service := NewDNSServerService(repo, resolver, nil)

	// 创建一个服务器
	server := &model.DNSServer{
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
		Name:     "Google DNS",
		Enabled:  true,
	}
	service.Create(context.Background(), server)

	// 添加健康日志
	log := &model.DNSHealthLog{
		DNSServerID:    server.ID,
		Status:         model.ResultStatusSuccess,
		ResponseTimeMs: 50,
		CheckedAt:      time.Now(),
	}
	repo.CreateHealthLog(context.Background(), log)

	// 获取健康日志
	logs, total, err := service.GetHealthLogs(context.Background(), server.ID, nil, nil, 1, 10)
	if err != nil {
		t.Errorf("GetHealthLogs failed: %v", err)
	}

	if total != 1 {
		t.Errorf("Expected 1 log, got %d", total)
	}

	if len(logs) != 1 {
		t.Errorf("Expected 1 log in result, got %d", len(logs))
	}
}

func TestDNSServerService_PerformHealthCheckAll(t *testing.T) {
	// 跳过此测试，因为它需要 asynq 客户端
	t.Skip("Skipping test: requires asynq client")
}

func TestDNSServerFilter_Struct(t *testing.T) {
	enabled := true
	filter := DNSServerFilter{
		Page:     1,
		PageSize: 20,
		Enabled:  &enabled,
	}

	if filter.Page != 1 {
		t.Errorf("Expected page 1, got %d", filter.Page)
	}

	if filter.PageSize != 20 {
		t.Errorf("Expected pageSize 20, got %d", filter.PageSize)
	}

	if filter.Enabled == nil || !*filter.Enabled {
		t.Error("Expected enabled to be true")
	}
}

func TestHealthCheckPayload_Struct(t *testing.T) {
	payload := HealthCheckPayload{
		ServerID: 123,
	}

	if payload.ServerID != 123 {
		t.Errorf("Expected ServerID 123, got %d", payload.ServerID)
	}
}
