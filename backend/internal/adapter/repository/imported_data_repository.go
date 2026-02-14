package repository

import (
	"context"
	"fmt"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresImportedDataRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresImportedDataRepository(pool *pgxpool.Pool) *PostgresImportedDataRepository {
	return &PostgresImportedDataRepository{pool: pool}
}

func (r *PostgresImportedDataRepository) BatchInsert(ctx context.Context, data []*domain.ImportedData) error {
	if len(data) == 0 {
		return nil
	}

	columns := []string{"id", "job_id", "name", "email", "phone", "address", "amount", "created_at"}

	rows := make([][]any, len(data))
	for i, item := range data {
		rows[i] = []any{
			item.ID,
			item.JobID,
			item.Name,
			item.Email,
			item.Phone,
			item.Address,
			item.Amount,
			item.CreatedAt,
		}
	}

	copyCount, err := r.pool.CopyFrom(
		ctx,
		pgx.Identifier{"imported_data"},
		columns,
		pgx.CopyFromRows(rows),
	)

	if err != nil {
		return fmt.Errorf("failed to batch insert imported data: %w", err)
	}

	if copyCount != int64(len(data)) {
		return fmt.Errorf("expected to insert %d rows, but inserted %d", len(data), copyCount)
	}

	return nil
}
