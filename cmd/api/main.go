package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fsj00/domaineye/internal/config"
	"github.com/fsj00/domaineye/internal/handler"
	"github.com/fsj00/domaineye/internal/model"
	"github.com/fsj00/domaineye/internal/repository"
	"github.com/fsj00/domaineye/internal/service"
	"github.com/fsj00/domaineye/pkg/dnsutil"
	"github.com/gin-gonic/gin"
	"github.com/hibiken/asynq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 设置日志
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 连接数据库
	db, err := gorm.Open(postgres.Open(cfg.Database.GetDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.DNSServer{},
		&model.DNSHealthLog{},
		&model.ResolveTask{},
		&model.ResolveExecution{},
		&model.ResolveResult{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 连接Redis
	redisOpt := asynq.RedisClientOpt{
		Addr:     cfg.Redis.GetAddr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	}

	// 创建Asynq客户端
	asynqClient := asynq.NewClient(redisOpt)
	defer asynqClient.Close()

	// 创建DNS解析器
	resolver := dnsutil.NewResolver(cfg.DNS.Timeout)

	// 创建仓库
	dnsRepo := repository.NewDNSServerRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// 创建服务
	dnsService := service.NewDNSServerService(dnsRepo, resolver, asynqClient)
	taskService := service.NewTaskService(taskRepo, dnsRepo, resolver, asynqClient)

	// 创建处理器
	dnsHandler := handler.NewDNSServerHandler(dnsService)
	taskHandler := handler.NewTaskHandler(taskService)

	// 创建Gin路由
	r := gin.Default()

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
		})
	})

	// API路由组
	api := r.Group("/api/v1")
	{
		// DNS服务器管理
		dns := api.Group("/dns-servers")
		{
			dns.POST("", dnsHandler.Create)
			dns.GET("", dnsHandler.List)
			dns.GET("/:id", dnsHandler.Get)
			dns.PUT("/:id", dnsHandler.Update)
			dns.DELETE("/:id", dnsHandler.Delete)
			dns.GET("/:id/health-logs", dnsHandler.GetHealthLogs)
			dns.POST("/:id/health-check", dnsHandler.TriggerHealthCheck)
		}

		// 解析任务
		tasks := api.Group("/resolve-tasks")
		{
			tasks.POST("", taskHandler.Create)
			tasks.GET("", taskHandler.List)
			tasks.GET("/:task_id", taskHandler.Get)
			tasks.GET("/:task_id/results", taskHandler.GetResults)
			tasks.POST("/:task_id/compare", taskHandler.Compare)
		}
	}

	// 启动HTTP服务器
	srv := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: r,
	}

	// 优雅关闭
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("Server started on port %s", cfg.App.Port)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
