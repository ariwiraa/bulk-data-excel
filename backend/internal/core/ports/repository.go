package ports

import (
	"context"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/google/uuid"
)

type JobRepository interface {
	Save(ctx context.Context, job *domain.Job) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Job, error)
	FindAll(ctx context.Context, limit, offset int) ([]*domain.Job, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.JobStatus, errorSummary *string) error
	UpdateProgress(ctx context.Context, id uuid.UUID, processedRows int) error
}

type JobErrorRepository interface {
	SaveBatch(ctx context.Context, errors []*domain.JobError) error
	FindByJobID(ctx context.Context, jobID uuid.UUID, limit, offset int) ([]*domain.JobError, error)
	CountByJobID(ctx context.Context, jobID uuid.UUID) (int64, error)
}

type ImportedDataRepository interface {
	BatchInsert(ctx context.Context, data []*domain.ImportedData) error
}
