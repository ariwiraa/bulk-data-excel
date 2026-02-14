package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/ariwiraa/bulk-data-excel/internal/core/ports"
	"github.com/ariwiraa/bulk-data-excel/internal/service"
	"github.com/ariwiraa/bulk-data-excel/pkg/excel"
	"github.com/ariwiraa/bulk-data-excel/pkg/logger"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

const (
	BatchSize          = 1000
	ProgressUpdateFreq = 100
)

type ExcelProcessor struct {
	jobRepo          ports.JobRepository
	jobErrorRepo     ports.JobErrorRepository
	importedDataRepo ports.ImportedDataRepository
}

func NewExcelProcessor(
	jobRepo ports.JobRepository,
	jobErrorRepo ports.JobErrorRepository,
	importedDataRepo ports.ImportedDataRepository,
) *ExcelProcessor {
	return &ExcelProcessor{
		jobRepo:          jobRepo,
		jobErrorRepo:     jobErrorRepo,
		importedDataRepo: importedDataRepo,
	}
}

func (p *ExcelProcessor) ProcessTask(ctx context.Context, task *asynq.Task) error {
	var payload domain.ProcessExcelTaskPayload
	if err := json.Unmarshal(task.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	logger.Log.Info("Starting Excel processing",
		zap.String("job_id", payload.JobID.String()),
		zap.String("file_path", payload.FilePath),
	)

	if err := p.jobRepo.UpdateStatus(ctx, payload.JobID, domain.JobStatusProcessing, nil); err != nil {
		return fmt.Errorf("failed to update job status to processing: %w", err)
	}

	if err := p.processFile(ctx, &payload); err != nil {
		errMsg := err.Error()
		if updateErr := p.jobRepo.UpdateStatus(ctx, payload.JobID, domain.JobStatusFailed, &errMsg); updateErr != nil {
			logger.Log.Error("Failed to update job status to failed", zap.Error(updateErr))
		}
		return err
	}

	if err := p.jobRepo.UpdateStatus(ctx, payload.JobID, domain.JobStatusCompleted, nil); err != nil {
		return fmt.Errorf("failed to update job status to completed: %w", err)
	}

	logger.Log.Info("Excel processing completed",
		zap.String("job_id", payload.JobID.String()),
	)

	return nil
}

func (p *ExcelProcessor) processFile(ctx context.Context, payload *domain.ProcessExcelTaskPayload) error {
	start := time.Now()

	reader, err := excel.NewStreamReader(payload.FilePath)
	if err != nil {
		return fmt.Errorf("failed to create stream reader: %w", err)
	}
	defer reader.Close()

	headers, err := reader.ReadHeader()
	if err != nil {
		return fmt.Errorf("failed to read header: %w", err)
	}

	validator := service.NewBasicValidator(payload.JobID)

	var (
		dataBatch    []*domain.ImportedData
		errorBatch   []*domain.JobError
		rowNumber    = 2
		totalRows    = 0
		successCount = 0
		errorCount   = 0
	)

	for {
		row, err := reader.ReadRow(headers)
		if err == io.EOF {
			break
		}
		if err != nil {
			logger.Log.Error("failed to read excel row",
				zap.String("job_id", payload.JobID.String()),
				zap.Int("row_number", rowNumber),
				zap.Error(err),
			)
			return fmt.Errorf("failed to read row %d: %w", rowNumber, err)
		}

		validData, errors, err := validator.ValidateBatch(ctx, []map[string]string{row}, rowNumber)
		if err != nil {
			return fmt.Errorf("validation error at row %d: %w", rowNumber, err)
		}

		dataBatch = append(dataBatch, validData...)
		errorBatch = append(errorBatch, errors...)
		successCount += len(validData)
		errorCount += len(errors)

		if len(dataBatch) >= BatchSize {
			if err := p.importedDataRepo.BatchInsert(ctx, dataBatch); err != nil {
				logger.Log.Error("failed to batch insert data",
					zap.String("job_id", payload.JobID.String()),
					zap.Int("batch_size", len(dataBatch)),
					zap.Error(err),
				)
				return fmt.Errorf("failed to batch insert data: %w", err)
			}
			dataBatch = dataBatch[:0]
		}

		if len(errorBatch) >= BatchSize {
			if err := p.jobErrorRepo.SaveBatch(ctx, errorBatch); err != nil {
				logger.Log.Error("failed to save error batch",
					zap.String("job_id", payload.JobID.String()),
					zap.Int("batch_size", len(errorBatch)),
					zap.Error(err),
				)
				return fmt.Errorf("failed to save error batch: %w", err)
			}
			errorBatch = errorBatch[:0]
		}

		if rowNumber%ProgressUpdateFreq == 0 {
			if err := p.jobRepo.UpdateProgress(ctx, payload.JobID, rowNumber-1); err != nil {
				logger.Log.Warn("Failed to update progress",
					zap.String("job_id", payload.JobID.String()),
					zap.Int("processed_rows", rowNumber-1),
					zap.Error(err),
				)
			}
		}

		rowNumber++
		totalRows++
	}

	if len(dataBatch) > 0 {
		if err := p.importedDataRepo.BatchInsert(ctx, dataBatch); err != nil {
			return fmt.Errorf("failed to insert final data batch: %w", err)
		}
	}

	if len(errorBatch) > 0 {
		if err := p.jobErrorRepo.SaveBatch(ctx, errorBatch); err != nil {
			return fmt.Errorf("failed to save final error batch: %w", err)
		}
	}

	if err := p.jobRepo.UpdateProgress(ctx, payload.JobID, totalRows); err != nil {
		logger.Log.Warn("Failed to update final progress", zap.Error(err))
	}

	// Log processing completion with metrics
	logger.Log.Info("excel_processing_complete",
		zap.String("job_id", payload.JobID.String()),
		zap.Int("total_rows", totalRows),
		zap.Int("success_count", successCount),
		zap.Int("error_count", errorCount),
		zap.Duration("processing_time", time.Since(start)),
	)

	return nil
}
