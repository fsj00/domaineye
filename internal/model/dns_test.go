package model

import (
	"testing"
	"time"
)

func TestDNSHealthLog_TableName(t *testing.T) {
	log := &DNSHealthLog{}
	if log.TableName() != "dns_health_logs" {
		t.Errorf("Expected table name 'dns_health_logs', got %s", log.TableName())
	}
}

func TestResolveExecution_TableName(t *testing.T) {
	exec := &ResolveExecution{}
	if exec.TableName() != "resolve_executions" {
		t.Errorf("Expected table name 'resolve_executions', got %s", exec.TableName())
	}
}

func TestConstants(t *testing.T) {
	// Test DNS Protocols
	if DNSProtocolUDP != "udp" {
		t.Errorf("Expected DNSProtocolUDP to be 'udp', got %s", DNSProtocolUDP)
	}
	if DNSProtocolTCP != "tcp" {
		t.Errorf("Expected DNSProtocolTCP to be 'tcp', got %s", DNSProtocolTCP)
	}
	if DNSProtocolDOH != "doh" {
		t.Errorf("Expected DNSProtocolDOH to be 'doh', got %s", DNSProtocolDOH)
	}
	if DNSProtocolDOT != "dot" {
		t.Errorf("Expected DNSProtocolDOT to be 'dot', got %s", DNSProtocolDOT)
	}

	// Test DNS Status
	if DNSStatusOnline != "online" {
		t.Errorf("Expected DNSStatusOnline to be 'online', got %s", DNSStatusOnline)
	}
	if DNSStatusOffline != "offline" {
		t.Errorf("Expected DNSStatusOffline to be 'offline', got %s", DNSStatusOffline)
	}
	if DNSStatusUnknown != "unknown" {
		t.Errorf("Expected DNSStatusUnknown to be 'unknown', got %s", DNSStatusUnknown)
	}
	if DNSStatusTimeout != "timeout" {
		t.Errorf("Expected DNSStatusTimeout to be 'timeout', got %s", DNSStatusTimeout)
	}
	if DNSStatusError != "error" {
		t.Errorf("Expected DNSStatusError to be 'error', got %s", DNSStatusError)
	}

	// Test Task Status
	if TaskStatusActive != "active" {
		t.Errorf("Expected TaskStatusActive to be 'active', got %s", TaskStatusActive)
	}
	if TaskStatusPaused != "paused" {
		t.Errorf("Expected TaskStatusPaused to be 'paused', got %s", TaskStatusPaused)
	}
	if TaskStatusCompleted != "completed" {
		t.Errorf("Expected TaskStatusCompleted to be 'completed', got %s", TaskStatusCompleted)
	}
	if TaskStatusFailed != "failed" {
		t.Errorf("Expected TaskStatusFailed to be 'failed', got %s", TaskStatusFailed)
	}

	// Test Task Types
	if TaskTypeOnce != "once" {
		t.Errorf("Expected TaskTypeOnce to be 'once', got %s", TaskTypeOnce)
	}
	if TaskTypePeriodic != "periodic" {
		t.Errorf("Expected TaskTypePeriodic to be 'periodic', got %s", TaskTypePeriodic)
	}

	// Test Execution Status
	if ExecutionStatusRunning != "running" {
		t.Errorf("Expected ExecutionStatusRunning to be 'running', got %s", ExecutionStatusRunning)
	}
	if ExecutionStatusCompleted != "completed" {
		t.Errorf("Expected ExecutionStatusCompleted to be 'completed', got %s", ExecutionStatusCompleted)
	}
	if ExecutionStatusFailed != "failed" {
		t.Errorf("Expected ExecutionStatusFailed to be 'failed', got %s", ExecutionStatusFailed)
	}
	if ExecutionStatusTimeout != "timeout" {
		t.Errorf("Expected ExecutionStatusTimeout to be 'timeout', got %s", ExecutionStatusTimeout)
	}

	// Test Result Status
	if ResultStatusSuccess != "success" {
		t.Errorf("Expected ResultStatusSuccess to be 'success', got %s", ResultStatusSuccess)
	}
	if ResultStatusFailed != "failed" {
		t.Errorf("Expected ResultStatusFailed to be 'failed', got %s", ResultStatusFailed)
	}
	if ResultStatusTimeout != "timeout" {
		t.Errorf("Expected ResultStatusTimeout to be 'timeout', got %s", ResultStatusTimeout)
	}
}

func TestDNSServer_UpdateStatus(t *testing.T) {
	now := time.Now()
	server := &DNSServer{
		ID:        1,
		IP:        "8.8.8.8",
		Status:    DNSStatusUnknown,
		Enabled:   true,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// 模拟更新状态
	server.Status = DNSStatusOnline
	server.ResponseTimeMs = 50
	checkTime := time.Now()
	server.LastCheckAt = &checkTime

	if server.Status != DNSStatusOnline {
		t.Errorf("Expected status %s, got %s", DNSStatusOnline, server.Status)
	}

	if server.ResponseTimeMs != 50 {
		t.Errorf("Expected response time 50, got %d", server.ResponseTimeMs)
	}

	if server.LastCheckAt == nil {
		t.Error("Expected LastCheckAt to be set")
	}
}

func TestResolveTask_Defaults(t *testing.T) {
	task := &ResolveTask{
		TaskID:   "task_123",
		Domain:   "example.com",
		Status:   TaskStatusActive,
		TaskType: TaskTypeOnce,
	}

	if task.TaskID != "task_123" {
		t.Errorf("Expected TaskID 'task_123', got %s", task.TaskID)
	}

	if task.Domain != "example.com" {
		t.Errorf("Expected Domain 'example.com', got %s", task.Domain)
	}

	if task.Status != TaskStatusActive {
		t.Errorf("Expected Status '%s', got %s", TaskStatusActive, task.Status)
	}

	if task.TaskType != TaskTypeOnce {
		t.Errorf("Expected TaskType '%s', got %s", TaskTypeOnce, task.TaskType)
	}
}

func TestDNSRecord_Struct(t *testing.T) {
	record := DNSRecord{
		Type:  "A",
		Value: "8.8.8.8",
		TTL:   300,
	}

	if record.Type != "A" {
		t.Errorf("Expected Type 'A', got %s", record.Type)
	}

	if record.Value != "8.8.8.8" {
		t.Errorf("Expected Value '8.8.8.8', got %s", record.Value)
	}

	if record.TTL != 300 {
		t.Errorf("Expected TTL 300, got %d", record.TTL)
	}
}

func TestDNSQueryResult_Struct(t *testing.T) {
	result := DNSQueryResult{
		DNSServerID:    1,
		DNSServerIP:    "8.8.8.8",
		Status:         ResultStatusSuccess,
		ResponseTimeMs: 50,
		Records: []DNSRecord{
			{Type: "A", Value: "142.250.80.46", TTL: 300},
		},
		ErrorMessage: "",
	}

	if result.DNSServerID != 1 {
		t.Errorf("Expected DNSServerID 1, got %d", result.DNSServerID)
	}

	if result.DNSServerIP != "8.8.8.8" {
		t.Errorf("Expected DNSServerIP '8.8.8.8', got %s", result.DNSServerIP)
	}

	if result.Status != ResultStatusSuccess {
		t.Errorf("Expected Status '%s', got %s", ResultStatusSuccess, result.Status)
	}

	if len(result.Records) != 1 {
		t.Errorf("Expected 1 record, got %d", len(result.Records))
	}
}
