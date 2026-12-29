package user

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/errs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewUserService(db *pgxpool.Pool, queries *db.Queries, logger *slog.Logger) *UserService {
	return &UserService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (svc *UserService) GetUser(ctx context.Context, id int64) (db.GetUserRow, error) {
	row, err := svc.q.GetUser(ctx, id)

	if err != nil {
		return db.GetUserRow{}, errs.HandleDbError(svc.Logger, api.GetUserOperation, err)
	}

	return row, nil
}

func (svc *UserService) DeleteUser(ctx context.Context, id int64) error {
	rowsAffected, err := svc.q.DeleteUser(ctx, id)

	if err != nil {
		return errs.HandleDbError(svc.Logger, api.DeleteUserOperation, err)
	}

	if rowsAffected == 0 {
		svc.Logger.Warn(api.DeleteUserOperation+": not found",
			slog.Int64("id", id))
		return errs.ErrNotFound
	}

	return nil
}
