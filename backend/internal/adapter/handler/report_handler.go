package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"

	"github.com/ariwiraa/bulk-data-excel/internal/core/ports"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ReportHandler struct {
	jobRepo      ports.JobRepository
	jobErrorRepo ports.JobErrorRepository
}

func NewReportHandler(jobRepo ports.JobRepository, jobErrorRepo ports.JobErrorRepository) *ReportHandler {
	return &ReportHandler{
		jobRepo:      jobRepo,
		jobErrorRepo: jobErrorRepo,
	}
}

func (h *ReportHandler) DownloadErrorReport(c *gin.Context) {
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

	errors, err := h.jobErrorRepo.FindByJobID(c.Request.Context(), jobID, 10000, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch errors"})
		return
	}

	if len(errors) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No errors found for this job"})
		return
	}

	filename := fmt.Sprintf("error_report_%s.csv", job.Filename)
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	headers := []string{"Row Number", "Error Message", "Name", "Email", "Phone", "Address", "Amount"}
	if err := writer.Write(headers); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to write CSV header"})
		return
	}

	for _, jobError := range errors {
		record := []string{
			strconv.Itoa(jobError.RowNumber),
			jobError.ErrorMessage,
			getStringFromMap(jobError.RawData, "name"),
			getStringFromMap(jobError.RawData, "email"),
			getStringFromMap(jobError.RawData, "phone"),
			getStringFromMap(jobError.RawData, "address"),
			getStringFromMap(jobError.RawData, "amount"),
		}
		if err := writer.Write(record); err != nil {
			return
		}
	}
}

func getStringFromMap(m map[string]any, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}
