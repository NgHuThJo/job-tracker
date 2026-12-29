package job

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/errs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type JobService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewJobService(db *pgxpool.Pool, queries *db.Queries, logger *slog.Logger) *JobService {
	return &JobService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (svc *JobService) CreateJob(ctx context.Context, params db.CreateJobParams) (db.CreateJobRow, error) {
	row, err := svc.q.CreateJob(ctx, params)

	if err != nil {
		return db.CreateJobRow{}, errs.HandleDbError(svc.Logger, api.CreateJobOperation, err)
	}

	return row, nil
}

func (svc *JobService) GetJob(ctx context.Context, id int64) (db.GetJobRow, error) {
	row, err := svc.q.GetJob(ctx, id)

	if err != nil {
		return db.GetJobRow{}, errs.HandleDbError(svc.Logger, api.GetJobOperation, err)
	}

	return row, nil
}

func (svc *JobService) DeleteJob(ctx context.Context, id int64) error {
	rowsAffected, err := svc.q.DeleteJob(ctx, id)

	if err != nil {
		return errs.HandleDbError(svc.Logger, api.DeleteContactOperation, err)
	}

	if rowsAffected == 0 {
		svc.Logger.Warn(api.DeleteJobOperation+": not found", slog.Int64("id", id))
		return errs.ErrNotFound
	}

	return nil
}
