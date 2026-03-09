package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/fsj00/domaineye/internal/config"
	"github.com/fsj00/domaineye/internal/model"
	"github.com/fsj00/domaineye/internal/repository"
	"github.com/fsj00/domaineye/internal/service"
	"github.com/fsj00/domaineye/internal/worker"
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

	// 创建Worker处理器
	healthWorker := worker.NewHealthWorker(dnsService)
	resolveWorker := worker.NewResolveWorker(taskService)

	// 创建Asynq服务器
	srv := asynq.NewServer(
		redisOpt,
		asynq.Config{
			Concurrency: cfg.Worker.Concurrency,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	// 注册处理器
	mux := asynq.NewServeMux()
	mux.HandleFunc(worker.TaskTypeDNSHealthCheck, healthWorker.ProcessHealthCheckTask)
	mux.HandleFunc(worker.TaskTypeResolveDomain, resolveWorker.ProcessResolveTask)

	// 启动Worker
	fmt.Printf("Worker started with concurrency: %d\n", cfg.Worker.Concurrency)
	fmt.Println("Press Ctrl+C to exit...")

	// 优雅关闭
	go func() {
		if err := srv.Run(mux); err != nil {
			log.Fatalf("Could not run server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\nShutting down worker...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), cfg.DNS.Timeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Worker exited")
}
