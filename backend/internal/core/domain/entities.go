package domain

import (
	"time"

	"github.com/google/uuid"
)

type JobStatus string

const (
	JobStatusPending    JobStatus = "pending"
	JobStatusProcessing JobStatus = "processing"
	JobStatusCompleted  JobStatus = "completed"
	JobStatusFailed     JobStatus = "failed"
)

type Job struct {
	ID            uuid.UUID `json:"id"`
	Filename      string    `json:"filename"`
	TotalRows     int       `json:"total_rows"`
	ProcessedRows int       `json:"processed_rows"`
	Status        JobStatus `json:"status"`
	ErrorSummary  *string   `json:"error_summary,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type JobError struct {
	ID           int64          `json:"id"`
	JobID        uuid.UUID      `json:"job_id"`
	RowNumber    int            `json:"row_number"`
	ErrorMessage string         `json:"error_message"`
	RawData      map[string]any `json:"raw_data,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
}

type ImportedData struct {
	ID        uuid.UUID `json:"id"`
	JobID     uuid.UUID `json:"job_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Address   string    `json:"address"`
	Amount    float64   `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}
