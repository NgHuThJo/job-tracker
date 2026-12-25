package user

import (
	"context"
	"jobtracker/db"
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

func (svc *UserService) CreateUser(ctx context.Context, params db.CreateUserParams) (db.CreateUserRow, error) {
	row, err := svc.q.CreateUser(ctx, params)

	if err != nil {
		return db.CreateUserRow{}, errs.HandleDbError(svc.Logger, errs.CreateUserOp, err)
	}

	return row, nil
}
