package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"homework-correction-service/internal/client"
	"homework-correction-service/internal/config"
	"homework-correction-service/internal/handler"
	"homework-correction-service/internal/middleware"
	"homework-correction-service/internal/repository"
	"homework-correction-service/internal/service"
)

func main() {
	// 加载配置
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	repo, err := repository.NewRepository(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 初始化HTTP客户端
	httpClient := client.NewHTTPClient(
		cfg.ExternalServices.BaseURL,
		cfg.ExternalServices.TimeoutSec,
		cfg.ExternalServices.MaxRetries,
	)

	// 初始化外部服务客户端（内部已集成限流器）
	layoutClient := client.NewLayoutClient(httpClient)
	ocrClient := client.NewOCRClient(httpClient)
	solveClient := client.NewSolveClient(httpClient)
	gradeClient := client.NewGradeClient(httpClient)

	// 初始化题目处理器
	questionProcessor := &service.QuestionProcessor{
		OCR:    ocrClient,
		Solve:  solveClient,
		Grade:  gradeClient,
		Repo:   repo,
	}

	// 初始化作业处理器
	jobProcessor := &service.JobProcessor{
		Repo:     repo,
		Layout:   layoutClient,
		Question: questionProcessor,
	}

	// 初始化HTTP处理器
	h := handler.NewHandler(repo, jobProcessor)

	// 设置Gin模式
	if cfg.Server.Mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())

	// 注册路由
	r.GET("/health", h.Health)
	r.POST("/api/jobs", h.SubmitJob)
	r.GET("/api/jobs/:id", h.GetJob)
	r.GET("/api/jobs/:id/questions", h.GetQuestions)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:    ":" + string(rune(cfg.Server.Port)),
		Handler: r,
	}

	// 启动服务器（异步）
	go func() {
		log.Printf("Server starting on port %d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
