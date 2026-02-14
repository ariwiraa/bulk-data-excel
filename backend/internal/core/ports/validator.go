package ports

import (
	"context"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
)

type RowValidator interface {
	Validate(ctx context.Context, row map[string]string, rowNumber int) (*domain.ImportedData, error)
	ValidateBatch(ctx context.Context, rows []map[string]string, startRowNumber int) ([]*domain.ImportedData, []*domain.JobError, error)
}
