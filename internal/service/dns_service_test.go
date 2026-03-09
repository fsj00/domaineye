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
		server.LastCheckAt = time.Now()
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
