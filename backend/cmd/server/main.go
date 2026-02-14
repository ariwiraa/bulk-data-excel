package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ariwiraa/bulk-data-excel/internal/adapter/handler"
	"github.com/ariwiraa/bulk-data-excel/internal/adapter/queue"
	"github.com/ariwiraa/bulk-data-excel/internal/adapter/repository"
	"github.com/ariwiraa/bulk-data-excel/pkg/config"
	"github.com/ariwiraa/bulk-data-excel/pkg/database"
	"github.com/ariwiraa/bulk-data-excel/pkg/logger"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	if err := logger.Init(true); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	cfg := config.Load()

	pool, err := database.NewPostgresPool(cfg.Database)
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer pool.Close()

	logger.Log.Info("Database connection established")

	jobRepo := repository.NewPostgresJobRepository(pool)
	jobErrorRepo := repository.NewPostgresJobErrorRepository(pool)

	queueClient := queue.NewClient(cfg.Redis.Addr, cfg.Redis.Password)
	defer queueClient.Close()

	if err := os.MkdirAll(cfg.Upload.Dir, 0755); err != nil {
		logger.Log.Fatal("Failed to create upload directory", zap.Error(err))
	}

	uploadHandler := handler.NewUploadHandler(jobRepo, queueClient, cfg.Upload.Dir, cfg.Upload.MaxFileSize)
	jobHandler := handler.NewJobHandler(jobRepo, jobErrorRepo)
	reportHandler := handler.NewReportHandler(jobRepo, jobErrorRepo)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173", "http://localhost:5174", "http://localhost:5175", "http://localhost:5176"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := r.Group("/api/v1")
	{
		api.POST("/upload", uploadHandler.Upload)
		api.GET("/jobs", jobHandler.ListJobs)
		api.GET("/jobs/:id", jobHandler.GetJob)
		api.GET("/jobs/:id/errors", jobHandler.GetJobErrors)
		api.GET("/jobs/:id/download-report", reportHandler.DownloadErrorReport)
	}

	logger.Log.Info("Server starting", zap.String("port", cfg.Server.Port))

	go func() {
		if err := r.Run(":" + cfg.Server.Port); err != nil {
			logger.Log.Fatal("Server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Server stopped")
}
