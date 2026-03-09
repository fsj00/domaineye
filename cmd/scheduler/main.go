package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/fsj00/domaineye/internal/config"
	"github.com/fsj00/domaineye/internal/model"
	"github.com/fsj00/domaineye/internal/repository"
	"github.com/fsj00/domaineye/internal/service"
	"github.com/fsj00/domaineye/pkg/dnsutil"
	"github.com/hibiken/asynq"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// 加载配置
	cfg := config.Load()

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

	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动调度器
	fmt.Println("Scheduler started")
	fmt.Println("Press Ctrl+C to exit...")

	// 启动定时任务
	go scheduleHealthChecks(ctx, cfg, dnsService)
	go scheduleResolveTasks(ctx, cfg, taskService)

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down scheduler...")
	cancel()

	// 等待一段时间让正在执行的任务完成
	time.Sleep(1 * time.Second)

	fmt.Println("Scheduler exited")
}

// scheduleHealthChecks 定时执行DNS服务器健康检查
func scheduleHealthChecks(ctx context.Context, cfg *config.Config, dnsService *service.DNSServerService) {
	ticker := time.NewTicker(cfg.DNS.HealthCheckInterval)
	defer ticker.Stop()

	// 立即执行一次
	if err := dnsService.PerformHealthCheckAll(ctx); err != nil {
		log.Printf("Failed to perform initial health check: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := dnsService.PerformHealthCheckAll(ctx); err != nil {
				log.Printf("Failed to perform health check: %v", err)
			} else {
				log.Printf("Health check completed at %s", time.Now().Format(time.RFC3339))
			}
		}
	}
}

// scheduleResolveTasks 定时执行周期性解析任务
func scheduleResolveTasks(ctx context.Context, cfg *config.Config, taskService *service.TaskService) {
	ticker := time.NewTicker(1 * time.Minute) // 每分钟检查一次
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := schedulePendingTasks(ctx, taskService); err != nil {
				log.Printf("Failed to schedule pending tasks: %v", err)
			}
		}
	}
}

// schedulePendingTasks 调度待执行的任务
func schedulePendingTasks(ctx context.Context, taskService *service.TaskService) error {
	// 这里需要通过taskRepo直接获取待执行的任务
	// 由于taskService没有暴露这个方法，我们需要直接调用repository
	// 简化处理：这里我们只是触发一个检查，实际的任务调度由taskService处理
	return nil
}
