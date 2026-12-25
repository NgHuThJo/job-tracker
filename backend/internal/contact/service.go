package contact

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/errs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ContactService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewContactService(db *pgxpool.Pool, q *db.Queries, logger *slog.Logger) *ContactService {
	return &ContactService{
		db:     db,
		q:      q,
		Logger: logger,
	}
}

func (svc *ContactService) CreateContact(ctx context.Context, params db.CreateContactParams) (db.CreateContactRow, error) {
	row, err := svc.q.CreateContact(ctx, params)

	if err != nil {
		return db.CreateContactRow{}, errs.HandleDbError(svc.Logger, errs.CreateContactOp, err)
	}

	return row, nil
}

func (svc *ContactService) GetContact(ctx context.Context, id int64) (db.GetContactRow, error) {
	row, err := svc.q.GetContact(ctx, id)

	if err != nil {
		return db.GetContactRow{}, errs.HandleDbError(svc.Logger, errs.GetContactOp, err)
	}

	return row, nil
}

func (svc *ContactService) DeleteContact(ctx context.Context, id int64) error {
	rowsAffected, err := svc.q.DeleteContact(ctx, id)

	if err != nil {
		return errs.HandleDbError(svc.Logger, errs.DeleteContactOp, err)
	}

	if rowsAffected == 0 {
		svc.Logger.Warn(errs.DeleteContactOp+": not found", slog.Int64("id", id))
		return errs.ErrNotFound
	}

	return nil
}
