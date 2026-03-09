package dnsutil

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/miekg/dns"
	"github.com/fsj00/domaineye/internal/model"
)

// Resolver DNS 解析器
type Resolver struct {
	timeout time.Duration
}

// NewResolver 创建解析器
func NewResolver(timeout time.Duration) *Resolver {
	return &Resolver{
		timeout: timeout,
	}
}

// QueryResult 查询结果
type QueryResult struct {
	DNSServerID    uint
	DNSServerIP    string
	Status         string
	ResponseTimeMs int
	Records        []model.DNSRecord
	ErrorMessage   string
}

// Query 向指定 DNS 服务器查询域名
func (r *Resolver) Query(server model.DNSServer, domain string, recordType uint16) QueryResult {
	result := QueryResult{
		DNSServerID: server.ID,
		DNSServerIP: server.IP,
		Records:     make([]model.DNSRecord, 0),
	}

	// 创建 DNS 客户端
	client := &dns.Client{
		Net:     server.Protocol,
		Timeout: r.timeout,
	}

	// 创建查询消息
	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), recordType)
	msg.RecursionDesired = true

	// 执行查询
	start := time.Now()
	serverAddr := fmt.Sprintf("%s:%d", server.IP, server.Port)
	
	ctx, cancel := context.WithTimeout(context.Background(), r.timeout)
	defer cancel()

	rsp, _, err := client.ExchangeContext(ctx, msg, serverAddr)
	result.ResponseTimeMs = int(time.Since(start).Milliseconds())

	if err != nil {
		result.Status = model.ResultStatusFailed
		result.ErrorMessage = err.Error()
		
		// 判断错误类型
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			result.Status = model.ResultStatusTimeout
		}
		return result
	}

	// 检查响应状态
	if rsp.Rcode != dns.RcodeSuccess {
		result.Status = model.ResultStatusFailed
		result.ErrorMessage = fmt.Sprintf("DNS error: %s", dns.RcodeToString[rsp.Rcode])
		return result
	}

	// 解析记录
	result.Status = model.ResultStatusSuccess
	for _, answer := range rsp.Answer {
		record := model.DNSRecord{}
		
		switch rr := answer.(type) {
		case *dns.A:
			record.Type = "A"
			record.Value = rr.A.String()
			record.TTL = rr.Hdr.Ttl
		case *dns.AAAA:
			record.Type = "AAAA"
			record.Value = rr.AAAA.String()
			record.TTL = rr.Hdr.Ttl
		case *dns.CNAME:
			record.Type = "CNAME"
			record.Value = rr.Target
			record.TTL = rr.Hdr.Ttl
		default:
			continue
		}
		
		result.Records = append(result.Records, record)
	}

	return result
}

// QueryMultiple 并发查询多个 DNS 服务器
func (r *Resolver) QueryMultiple(servers []model.DNSServer, domain string, recordTypes []uint16, maxConcurrency int) []QueryResult {
	if maxConcurrency <= 0 {
		maxConcurrency = 20
	}

	results := make([]QueryResult, 0, len(servers)*len(recordTypes))
	resultChan := make(chan QueryResult, len(servers)*len(recordTypes))
	
	// 信号量控制并发
	semaphore := make(chan struct{}, maxConcurrency)
	
	// 启动查询
	for _, server := range servers {
		for _, recordType := range recordTypes {
			go func(s model.DNSServer, rt uint16) {
				semaphore <- struct{}{}
				defer func() { <-semaphore }()
				
				result := r.Query(s, domain, rt)
				resultChan <- result
			}(server, recordType)
		}
	}

	// 收集结果
	expected := len(servers) * len(recordTypes)
	for i := 0; i < expected; i++ {
		result := <-resultChan
		results = append(results, result)
	}

	return results
}

// HealthCheck 检查 DNS 服务器健康状态
func (r *Resolver) HealthCheck(server model.DNSServer) QueryResult {
	// 查询根域名 "." 的 NS 记录
	return r.Query(server, ".", dns.TypeNS)
}

// StringToRecordType 将字符串转换为 DNS 记录类型
func StringToRecordType(recordType string) uint16 {
	switch recordType {
	case "A":
		return dns.TypeA
	case "AAAA":
		return dns.TypeAAAA
	case "CNAME":
		return dns.TypeCNAME
	case "MX":
		return dns.TypeMX
	case "TXT":
		return dns.TypeTXT
	case "NS":
		return dns.TypeNS
	default:
		return dns.TypeA
	}
}
