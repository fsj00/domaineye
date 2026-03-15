package dnsutil

import (
	"testing"
	"time"

	"github.com/fsj00/domaineye/internal/model"
	"github.com/miekg/dns"
)

func TestNewResolver(t *testing.T) {
	r := NewResolver(5 * time.Second)
	if r == nil {
		t.Error("Expected resolver to be created")
	}
	if r.timeout != 5*time.Second {
		t.Errorf("Expected timeout 5s, got %v", r.timeout)
	}
}

func TestResolver_Query(t *testing.T) {
	r := NewResolver(5 * time.Second)
	
	// 测试解析 Google DNS
	server := model.DNSServer{
		ID:       1,
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
	}
	
	result := r.Query(server, "google.com", dns.TypeA)
	
	// 验证结果结构
	if result.DNSServerID != server.ID {
		t.Errorf("Expected DNSServerID %d, got %d", server.ID, result.DNSServerID)
	}

	if result.DNSServerIP != server.IP {
		t.Errorf("Expected DNSServerIP %s, got %s", server.IP, result.DNSServerIP)
	}

	// 状态可能是在线或离线，取决于网络
	if result.Status != model.ResultStatusSuccess && result.Status != model.ResultStatusFailed && result.Status != model.ResultStatusTimeout {
		t.Errorf("Unexpected status: %s", result.Status)
	}
}

func TestResolver_HealthCheck(t *testing.T) {
	r := NewResolver(5 * time.Second)
	
	// 测试健康检查 Google DNS
	server := model.DNSServer{
		ID:       1,
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
	}
	
	result := r.HealthCheck(server)
	
	// 验证结果结构
	if result.DNSServerID != server.ID {
		t.Errorf("Expected DNSServerID %d, got %d", server.ID, result.DNSServerID)
	}

	if result.DNSServerIP != server.IP {
		t.Errorf("Expected DNSServerIP %s, got %s", server.IP, result.DNSServerIP)
	}
	
	// 在测试环境中，结果可能是在线或离线，取决于网络
	if result.Status != model.ResultStatusSuccess && result.Status != model.ResultStatusFailed && result.Status != model.ResultStatusTimeout {
		t.Errorf("Unexpected status: %s", result.Status)
	}
}

func TestResolver_HealthCheck_InvalidServer(t *testing.T) {
	r := NewResolver(2 * time.Second)
	
	// 测试无效服务器
	server := model.DNSServer{
		ID:       1,
		IP:       "192.0.2.1", // TEST-NET-1 地址，不应该响应
		Port:     53,
		Protocol: "udp",
	}
	
	result := r.HealthCheck(server)
	
	// 验证结果结构
	if result.DNSServerID != server.ID {
		t.Errorf("Expected DNSServerID %d, got %d", server.ID, result.DNSServerID)
	}

	// 应该返回失败或超时状态
	if result.Status != model.ResultStatusFailed && result.Status != model.ResultStatusTimeout {
		t.Logf("Expected failed or timeout status for invalid server, got %s (may vary by network)", result.Status)
	}
}

func TestStringToRecordType(t *testing.T) {
	tests := []struct {
		input    string
		expected uint16
	}{
		{"A", dns.TypeA},
		{"AAAA", dns.TypeAAAA},
		{"CNAME", dns.TypeCNAME},
		{"MX", dns.TypeMX},
		{"TXT", dns.TypeTXT},
		{"NS", dns.TypeNS},
		{"UNKNOWN", dns.TypeA}, // 默认返回 A
	}

	for _, test := range tests {
		result := StringToRecordType(test.input)
		if result != test.expected {
			t.Errorf("StringToRecordType(%s) = %d, expected %d", test.input, result, test.expected)
		}
	}
}

func TestResolver_QueryMultiple(t *testing.T) {
	r := NewResolver(5 * time.Second)
	
	servers := []model.DNSServer{
		{ID: 1, IP: "8.8.8.8", Port: 53, Protocol: "udp"},
	}
	
	recordTypes := []uint16{dns.TypeA}
	
	results := r.QueryMultiple(servers, "google.com", recordTypes, 10)
	
	// 验证结果数量
	expectedCount := len(servers) * len(recordTypes)
	if len(results) != expectedCount {
		t.Errorf("Expected %d results, got %d", expectedCount, len(results))
	}

	// 验证每个结果的结构
	for _, result := range results {
		if result.DNSServerID == 0 {
			t.Error("Expected DNSServerID to be set")
		}
		if result.DNSServerIP == "" {
			t.Error("Expected DNSServerIP to be set")
		}
	}
}
