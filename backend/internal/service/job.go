package service

import (
	"context"
	"fmt"
	"jobtracker/db"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type JobService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewJobService(db *pgxpool.Pool, logger *slog.Logger, queries *db.Queries) *JobService {
	return &JobService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (svc *JobService) CreateJob(ctx context.Context, params db.CreateJobParams) (*db.CreateJobRow, error) {
	row, err := svc.q.CreateJob(ctx, params)

	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	return &row, nil
}

func (svc *JobService) GetJob(ctx context.Context, id int64) (*db.GetJobRow, error) {
	row, err := svc.q.GetJob(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	return &row, nil
}

func (svc *JobService) DeleteJob(ctx context.Context, id int64) error {
	row, err := svc.q.DeleteJob(ctx, id)

	if row == 0 {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	return nil
}
