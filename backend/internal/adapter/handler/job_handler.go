package handler

import (
	"net/http"

	"github.com/ariwiraa/bulk-data-excel/internal/core/ports"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type JobHandler struct {
	jobRepo      ports.JobRepository
	jobErrorRepo ports.JobErrorRepository
}

func NewJobHandler(jobRepo ports.JobRepository, jobErrorRepo ports.JobErrorRepository) *JobHandler {
	return &JobHandler{
		jobRepo:      jobRepo,
		jobErrorRepo: jobErrorRepo,
	}
}

func (h *JobHandler) GetJob(c *gin.Context) {
	jobIDStr := c.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid job ID"})
		return
	}

	job, err := h.jobRepo.FindByID(c.Request.Context(), jobID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Job not found"})
		return
	}

	errorCount, _ := h.jobErrorRepo.CountByJobID(c.Request.Context(), jobID)

	progress := 0.0
	if job.TotalRows > 0 {
		progress = float64(job.ProcessedRows) / float64(job.TotalRows) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"id":             job.ID,
		"filename":       job.Filename,
		"total_rows":     job.TotalRows,
		"processed_rows": job.ProcessedRows,
		"status":         job.Status,
		"error_summary":  job.ErrorSummary,
		"error_count":    errorCount,
		"progress":       progress,
		"created_at":     job.CreatedAt,
		"updated_at":     job.UpdatedAt,
	})
}

func (h *JobHandler) ListJobs(c *gin.Context) {
	limit := 20
	offset := 0

	jobs, err := h.jobRepo.FindAll(c.Request.Context(), limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch jobs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"jobs": jobs,
	})
}

func (h *JobHandler) GetJobErrors(c *gin.Context) {
	jobIDStr := c.Param("id")
	jobID, err := uuid.Parse(jobIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid job ID"})
		return
	}

	limit := 100
	offset := 0

	errors, err := h.jobErrorRepo.FindByJobID(c.Request.Context(), jobID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch errors"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"errors": errors,
	})
}
