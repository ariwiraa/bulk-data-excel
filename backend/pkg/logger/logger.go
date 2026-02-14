package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func Init(isDevelopment bool) error {
	var err error
	var config zap.Config

	if isDevelopment {
		config = zap.NewDevelopmentConfig()
		// Force JSON encoding even in development for consistency
		config.Encoding = "json"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		config = zap.NewProductionConfig()
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}

	Log, err = config.Build()
	if err != nil {
		return err
	}

	return nil
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}

// WithTaskContext returns standardized fields for task logging
func WithTaskContext(taskID, jobID, queue string) []zap.Field {
	return []zap.Field{
		zap.String("task_id", taskID),
		zap.String("job_id", jobID),
		zap.String("queue", queue),
	}
}
