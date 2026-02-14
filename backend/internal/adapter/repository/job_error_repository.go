package repository

import (
	"context"
	"fmt"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresJobErrorRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresJobErrorRepository(pool *pgxpool.Pool) *PostgresJobErrorRepository {
	return &PostgresJobErrorRepository{pool: pool}
}

func (r *PostgresJobErrorRepository) SaveBatch(ctx context.Context, errors []*domain.JobError) error {
	if len(errors) == 0 {
		return nil
	}

	query := `
		INSERT INTO job_errors (job_id, row_number, error_message, raw_data)
		VALUES ($1, $2, $3, $4)
	`

	batch := &pgx.Batch{}
	for _, jobError := range errors {
		batch.Queue(query, jobError.JobID, jobError.RowNumber, jobError.ErrorMessage, jobError.RawData)
	}

	br := r.pool.SendBatch(ctx, batch)
	defer br.Close()

	for range errors {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("failed to save job error batch: %w", err)
		}
	}

	return nil
}

func (r *PostgresJobErrorRepository) FindByJobID(ctx context.Context, jobID uuid.UUID, limit, offset int) ([]*domain.JobError, error) {
	query := `
		SELECT id, job_id, row_number, error_message, raw_data, created_at
		FROM job_errors
		WHERE job_id = $1
		ORDER BY row_number ASC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.pool.Query(ctx, query, jobID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to find job errors: %w", err)
	}
	defer rows.Close()

	var jobErrors []*domain.JobError
	for rows.Next() {
		var jobError domain.JobError
		err := rows.Scan(
			&jobError.ID,
			&jobError.JobID,
			&jobError.RowNumber,
			&jobError.ErrorMessage,
			&jobError.RawData,
			&jobError.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job error: %w", err)
		}
		jobErrors = append(jobErrors, &jobError)
	}

	return jobErrors, nil
}

func (r *PostgresJobErrorRepository) CountByJobID(ctx context.Context, jobID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM job_errors WHERE job_id = $1`

	var count int64
	err := r.pool.QueryRow(ctx, query, jobID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count job errors: %w", err)
	}

	return count, nil
}
