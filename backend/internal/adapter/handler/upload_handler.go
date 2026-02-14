package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/ariwiraa/bulk-data-excel/internal/adapter/queue"
	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/ariwiraa/bulk-data-excel/internal/core/ports"
	"github.com/ariwiraa/bulk-data-excel/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UploadHandler struct {
	jobRepo     ports.JobRepository
	queueClient *queue.Client
	uploadDir   string
	maxFileSize int64
}

func NewUploadHandler(jobRepo ports.JobRepository, queueClient *queue.Client, uploadDir string, maxFileSize int64) *UploadHandler {
	return &UploadHandler{
		jobRepo:     jobRepo,
		queueClient: queueClient,
		uploadDir:   uploadDir,
		maxFileSize: maxFileSize,
	}
}

func (h *UploadHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	if file.Size > h.maxFileSize {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("File size exceeds maximum allowed size of %d bytes", h.maxFileSize),
		})
		return
	}

	ext := filepath.Ext(file.Filename)
	if ext != ".xlsx" && ext != ".xls" && ext != ".csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only .xlsx, .xls, and .csv files are allowed"})
		return
	}

	jobID := uuid.New()
	filename := fmt.Sprintf("%s_%s", jobID.String(), file.Filename)
	filePath := filepath.Join(h.uploadDir, filename)

	if err := c.SaveUploadedFile(file, filePath); err != nil {
		logger.Log.Error("Failed to save uploaded file", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	job := &domain.Job{
		ID:            jobID,
		Filename:      file.Filename,
		TotalRows:     0,
		ProcessedRows: 0,
		Status:        domain.JobStatusPending,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := h.jobRepo.Save(c.Request.Context(), job); err != nil {
		logger.Log.Error("Failed to save job", zap.Error(err))
		os.Remove(filePath)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job"})
		return
	}

	payload := &domain.ProcessExcelTaskPayload{
		JobID:    jobID,
		FilePath: filePath,
	}

	if err := h.queueClient.EnqueueProcessExcel(c.Request.Context(), payload); err != nil {
		logger.Log.Error("Failed to enqueue task", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to enqueue processing task"})
		return
	}

	logger.Log.Info("File uploaded and job enqueued",
		zap.String("job_id", jobID.String()),
		zap.String("filename", file.Filename),
	)

	c.JSON(http.StatusOK, gin.H{
		"job_id":   jobID.String(),
		"filename": file.Filename,
		"status":   job.Status,
	})
}
