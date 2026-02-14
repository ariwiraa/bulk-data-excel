package repository

import (
	"context"
	"fmt"

	"github.com/ariwiraa/bulk-data-excel/internal/core/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresJobRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresJobRepository(pool *pgxpool.Pool) *PostgresJobRepository {
	return &PostgresJobRepository{pool: pool}
}

func (r *PostgresJobRepository) Save(ctx context.Context, job *domain.Job) error {
	query := `
		INSERT INTO jobs (id, filename, total_rows, processed_rows, status, error_summary, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.pool.Exec(ctx, query,
		job.ID,
		job.Filename,
		job.TotalRows,
		job.ProcessedRows,
		job.Status,
		job.ErrorSummary,
		job.CreatedAt,
		job.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to save job: %w", err)
	}

	return nil
}

func (r *PostgresJobRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Job, error) {
	query := `
		SELECT id, filename, total_rows, processed_rows, status, error_summary, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	var job domain.Job
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&job.ID,
		&job.Filename,
		&job.TotalRows,
		&job.ProcessedRows,
		&job.Status,
		&job.ErrorSummary,
		&job.CreatedAt,
		&job.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to find job: %w", err)
	}

	return &job, nil
}

func (r *PostgresJobRepository) FindAll(ctx context.Context, limit, offset int) ([]*domain.Job, error) {
	query := `
		SELECT id, filename, total_rows, processed_rows, status, error_summary, created_at, updated_at
		FROM jobs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to find jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*domain.Job
	for rows.Next() {
		var job domain.Job
		err := rows.Scan(
			&job.ID,
			&job.Filename,
			&job.TotalRows,
			&job.ProcessedRows,
			&job.Status,
			&job.ErrorSummary,
			&job.CreatedAt,
			&job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, &job)
	}

	return jobs, nil
}

func (r *PostgresJobRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.JobStatus, errorSummary *string) error {
	query := `
		UPDATE jobs
		SET status = $1, error_summary = $2, updated_at = NOW()
		WHERE id = $3
	`

	_, err := r.pool.Exec(ctx, query, status, errorSummary, id)
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	return nil
}

func (r *PostgresJobRepository) UpdateProgress(ctx context.Context, id uuid.UUID, processedRows int) error {
	query := `
		UPDATE jobs
		SET processed_rows = $1, updated_at = NOW()
		WHERE id = $2
	`

	_, err := r.pool.Exec(ctx, query, processedRows, id)
	if err != nil {
		return fmt.Errorf("failed to update job progress: %w", err)
	}

	return nil
}
