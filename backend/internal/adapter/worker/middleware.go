package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"time"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/ariwiraa/bulk-data-excel/pkg/logger"
	"github.com/hibiken/asynq"
	"go.uber.org/zap"
)

// LoggingMiddleware wraps Asynq task handler with structured logging
type LoggingMiddleware struct {
	handler asynq.Handler
}

// NewLoggingMiddleware creates a new logging middleware wrapper
func NewLoggingMiddleware(handler asynq.Handler) *LoggingMiddleware {
	return &LoggingMiddleware{handler: handler}
}

// ProcessTask implements asynq.Handler with logging, panic recovery, and latency tracking
func (m *LoggingMiddleware) ProcessTask(ctx context.Context, task *asynq.Task) (err error) {
	start := time.Now()

	// Extract task metadata
	taskID, _ := asynq.GetTaskID(ctx)
	queue, _ := asynq.GetQueueName(ctx)

	// Extract job_id from payload
	var payload domain.ProcessExcelTaskPayload
	jobID := "unknown"
	if unmarshalErr := json.Unmarshal(task.Payload(), &payload); unmarshalErr == nil {
		jobID = payload.JobID.String()
	}

	// Log task start
	logger.Log.Info("task_started",
		zap.String("task_id", taskID),
		zap.String("job_id", jobID),
		zap.String("queue", queue),
		zap.String("task_type", task.Type()),
	)

	// Panic recovery with stack trace
	defer func() {
		if r := recover(); r != nil {
			stack := string(debug.Stack())
			logger.Log.Error("task_panicked",
				zap.String("task_id", taskID),
				zap.String("job_id", jobID),
				zap.String("queue", queue),
				zap.Any("panic", r),
				zap.String("stack", stack),
				zap.Duration("latency", time.Since(start)),
			)
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()

	// Execute handler
	err = m.handler.ProcessTask(ctx, task)

	// Calculate latency
	latency := time.Since(start)

	// Log completion or failure
	if err != nil {
		logger.Log.Error("task_failed",
			zap.String("task_id", taskID),
			zap.String("job_id", jobID),
			zap.String("queue", queue),
			zap.Error(err),
			zap.Duration("latency", latency),
		)
	} else {
		logger.Log.Info("task_completed",
			zap.String("task_id", taskID),
			zap.String("job_id", jobID),
			zap.String("queue", queue),
			zap.Duration("latency", latency),
		)
	}

	return err
}
