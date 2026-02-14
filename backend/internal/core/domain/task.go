package domain

import "github.com/google/uuid"

type ProcessExcelTaskPayload struct {
	JobID    uuid.UUID `json:"job_id"`
	FilePath string    `json:"file_path"`
}
