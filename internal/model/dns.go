package model

import (
	"time"
)

// DNSServer DNS服务器模型
type DNSServer struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	IP             string    `gorm:"type:inet;not null" json:"ip"`
	Port           int       `gorm:"not null;default:53" json:"port"`
	Protocol       string    `gorm:"type:varchar(10);not null;default:'udp'" json:"protocol"`
	Name           string    `gorm:"type:varchar(100)" json:"name"`
	Description    string    `gorm:"type:text" json:"description"`
	Enabled        bool      `gorm:"not null;default:true" json:"enabled"`
	Status         string    `gorm:"type:varchar(20);not null;default:'unknown'" json:"status"`
	LastCheckAt    *time.Time `json:"last_check_at"`
	ResponseTimeMs int       `json:"response_time_ms"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// DNSHealthLog DNS健康检测日志
type DNSHealthLog struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	DNSServerID    uint      `gorm:"not null;index" json:"dns_server_id"`
	Status         string    `gorm:"type:varchar(20);not null" json:"status"`
	ResponseTimeMs int       `json:"response_time_ms"`
	ErrorMessage   string    `gorm:"type:text" json:"error_message"`
	CheckedAt      time.Time `gorm:"not null;index" json:"checked_at"`
}

// TableName 指定表名
type DNSHealthLog struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	DNSServerID    uint      `gorm:"not null;index" json:"dns_server_id"`
	Status         string    `gorm:"type:varchar(20);not null" json:"status"`
	ResponseTimeMs int       `json:"response_time_ms"`
	ErrorMessage   string    `gorm:"type:text" json:"error_message"`
	CheckedAt      time.Time `gorm:"not null;index" json:"checked_at"`
}

func (DNSHealthLog) TableName() string {
	return "dns_health_logs"
}

// DNSQueryResult DNS查询结果
type DNSQueryResult struct {
	DNSServerID    uint          `json:"dns_server_id"`
	DNSServerIP    string        `json:"dns_server_ip"`
	Status         string        `json:"status"`
	ResponseTimeMs int           `json:"response_time_ms"`
	Records        []DNSRecord   `json:"records"`
	ErrorMessage   string        `json:"error_message"`
}

// DNSRecord DNS记录
type DNSRecord struct {
	Type  string `json:"type"`
	Value string `json:"value"`
	TTL   uint32 `json:"ttl"`
}

// DNSStatus DNS状态常量
const (
	DNSStatusUnknown  = "unknown"
	DNSStatusOnline   = "online"
	DNSStatusOffline  = "offline"
	DNSStatusTimeout  = "timeout"
	DNSStatusError    = "error"
)

// DNSProtocol DNS协议常量
const (
	DNSProtocolUDP = "udp"
	DNSProtocolTCP = "tcp"
	DNSProtocolDOH = "doh"
	DNSProtocolDOT = "dot"
)
