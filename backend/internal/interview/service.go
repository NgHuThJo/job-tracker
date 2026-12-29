package interview

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/errs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type InterviewService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewInterviewService(db *pgxpool.Pool, q *db.Queries, logger *slog.Logger) *InterviewService {
	return &InterviewService{
		db:     db,
		q:      q,
		Logger: logger,
	}
}

func (svc *InterviewService) CreateInterview(ctx context.Context, params db.CreateInterviewParams) (*db.CreateInterviewRow, error) {
	row, err := svc.q.CreateInterview(ctx, params)

	if err != nil {
		return nil, errs.HandleDbError(svc.Logger, api.CreateInterviewOperation, err)
	}

	return &row, nil
}

func (svc *InterviewService) GetInterview(ctx context.Context, id int64) (*db.GetInterviewRow, error) {
	row, err := svc.q.GetInterview(ctx, id)

	if err != nil {
		return nil, errs.HandleDbError(svc.Logger, api.GetInterviewOperation, err)
	}

	return &row, nil
}

func (svc *InterviewService) DeleteInterview(ctx context.Context, id int64) error {
	rowsAffected, err := svc.q.DeleteInterview(ctx, id)

	if err != nil {
		return errs.HandleDbError(svc.Logger, api.DeleteInterviewOperation, err)
	}

	if rowsAffected == 0 {
		svc.Logger.Warn(api.DeleteInterviewOperation+": not found", slog.Int64("id", id))
		return errs.ErrNotFound
	}

	return nil
}
