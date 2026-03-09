package dnsutil

import (
	"testing"
	"time"

	"github.com/fsj00/domaineye/internal/model"
	"github.com/miekg/dns"
)

func TestResolver_Query(t *testing.T) {
	resolver := NewResolver(5 * time.Second)

	// 测试Google DNS
	server := model.DNSServer{
		ID:       1,
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
	}

	result := resolver.Query(server, "google.com", dns.TypeA)

	if result.Status != model.ResultStatusSuccess && result.Status != model.ResultStatusTimeout {
		t.Errorf("Expected success or timeout, got %s", result.Status)
	}

	if result.DNSServerID != 1 {
		t.Errorf("Expected server ID 1, got %d", result.DNSServerID)
	}

	if result.Status == model.ResultStatusSuccess && len(result.Records) == 0 {
		t.Error("Expected records for successful query")
	}
}

func TestResolver_HealthCheck(t *testing.T) {
	resolver := NewResolver(5 * time.Second)

	server := model.DNSServer{
		ID:       1,
		IP:       "8.8.8.8",
		Port:     53,
		Protocol: "udp",
	}

	result := resolver.HealthCheck(server)

	// 健康检测应该成功
	if result.Status != model.ResultStatusSuccess && result.Status != model.ResultStatusTimeout {
		t.Errorf("Health check failed with status: %s, error: %s", result.Status, result.ErrorMessage)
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
		{"UNKNOWN", dns.TypeA}, // 默认值
	}

	for _, test := range tests {
		result := StringToRecordType(test.input)
		if result != test.expected {
			t.Errorf("StringToRecordType(%s) = %d, expected %d", test.input, result, test.expected)
		}
	}
}
