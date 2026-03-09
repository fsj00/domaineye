package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/fsj00/domaineye/internal/model"
	"github.com/fsj00/domaineye/internal/service"
)

// DNSServerHandler DNS 服务器处理器
type DNSServerHandler struct {
	service *service.DNSServerService
}

// NewDNSServerHandler 创建处理器
func NewDNSServerHandler(service *service.DNSServerService) *DNSServerHandler {
	return &DNSServerHandler{service: service}
}

// CreateDNSServerRequest 创建请求
type CreateDNSServerRequest struct {
	IP          string `json:"ip" binding:"required,ip"`
	Port        int    `json:"port" binding:"min=1,max=65535"`
	Protocol    string `json:"protocol" binding:"oneof=udp tcp doh dot"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Enabled     bool   `json:"enabled"`
}

// Create 创建 DNS 服务器
func (h *DNSServerHandler) Create(c *gin.Context) {
	var req CreateDNSServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	server := &model.DNSServer{
		IP:          req.IP,
		Port:        req.Port,
		Protocol:    req.Protocol,
		Name:        req.Name,
		Description: req.Description,
		Enabled:     req.Enabled,
		Status:      model.DNSStatusUnknown,
	}

	if err := h.service.Create(c.Request.Context(), server); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, server)
}

// Get 获取单个 DNS 服务器
func (h *DNSServerHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	server, err := h.service.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "dns server not found"})
		return
	}

	c.JSON(http.StatusOK, server)
}

// List 获取 DNS 服务器列表
func (h *DNSServerHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	enabled := c.Query("enabled")

	filter := service.DNSServerFilter{
		Page:     page,
		PageSize: pageSize,
	}

	if enabled != "" {
		enabledBool := enabled == "true"
		filter.Enabled = &enabledBool
	}

	servers, total, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
		"data":       servers,
	})
}

// Update 更新 DNS 服务器
func (h *DNSServerHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var req CreateDNSServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	server := &model.DNSServer{
		ID:          uint(id),
		IP:          req.IP,
		Port:        req.Port,
		Protocol:    req.Protocol,
		Name:        req.Name,
		Description: req.Description,
		Enabled:     req.Enabled,
	}

	if err := h.service.Update(c.Request.Context(), server); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, server)
}

// Delete 删除 DNS 服务器
func (h *DNSServerHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

// GetHealthLogs 获取健康检测日志
type HealthLogsResponse struct {
	Total int                      `json:"total"`
	Data  []model.DNSHealthLog     `json:"data"`
}

func (h *DNSServerHandler) GetHealthLogs(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	var startTime, endTime *time.Time
	if startTimeStr != "" {
		t, _ := time.Parse(time.RFC3339, startTimeStr)
		startTime = &t
	}
	if endTimeStr != "" {
		t, _ := time.Parse(time.RFC3339, endTimeStr)
		endTime = &t
	}

	logs, total, err := h.service.GetHealthLogs(c.Request.Context(), uint(id), startTime, endTime, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"data":      logs,
	})
}

// TriggerHealthCheck 手动触发健康检测
func (h *DNSServerHandler) TriggerHealthCheck(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	if err := h.service.TriggerHealthCheck(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"message": "health check triggered"})
}
