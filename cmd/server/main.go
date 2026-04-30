package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"otp-receiver/internal/api"
	"otp-receiver/internal/model"
	"otp-receiver/internal/repository"
	"otp-receiver/internal/service"
	"otp-receiver/internal/worker"
	"otp-receiver/pkg/config"
	"otp-receiver/pkg/database"
)

func main() {
	// 读取启动配置路径（默认 config.yaml）
	configPath := flag.String("config", "config.yaml", "config file path")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	// 初始化数据库连接并自动迁移表结构
	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatalf("init database failed: %v", err)
	}

	if err := db.AutoMigrate(&model.OTPRecord{}); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}

	// 组装依赖：仓储层 -> 服务层 -> worker / API
	otpRepo := repository.NewOTPRepository(db)
	otpService := service.NewOTPService(otpRepo)
	totpService := service.NewTOTPService()

	// 启动 IMAP 轮询 worker（后台 goroutine）
	imapWorker := worker.NewIMAPWorker(cfg.IMAP, otpService)

	rootCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	imapWorker.Start(rootCtx)

	router := api.NewRouter(otpService, totpService)
	httpServer := &http.Server{
		Addr:    cfg.HTTP.Address,
		Handler: router,
	}

	// 启动 HTTP 服务
	go func() {
		log.Printf("http server listening on %s", cfg.HTTP.Address)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server failed: %v", err)
		}
	}()

	// 监听退出信号，优雅关闭 HTTP 与后台任务
	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, syscall.SIGINT, syscall.SIGTERM)
	<-stopCh
	log.Printf("shutdown signal received")

	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("http shutdown failed: %v", err)
	}

	log.Printf("service stopped")
}
