package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/ariwiraa/bulk-data-excel/internal/adapter/repository"
	"github.com/ariwiraa/bulk-data-excel/internal/adapter/worker"
	"github.com/ariwiraa/bulk-data-excel/pkg/config"
	"github.com/ariwiraa/bulk-data-excel/pkg/database"
	"github.com/ariwiraa/bulk-data-excel/pkg/logger"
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
	importedDataRepo := repository.NewPostgresImportedDataRepository(pool)

	processor := worker.NewExcelProcessor(jobRepo, jobErrorRepo, importedDataRepo)

	srv := worker.NewServer(cfg.Redis.Addr, cfg.Redis.Password, 10, processor)
	srv.RegisterHandlers()

	logger.Log.Info("Worker server starting...")

	go func() {
		if err := srv.Start(); err != nil {
			logger.Log.Fatal("Worker server failed to start", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down worker server...")
	srv.Shutdown()
	logger.Log.Info("Worker server stopped")
}
