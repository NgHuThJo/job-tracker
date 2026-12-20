package service

import (
	"context"
	"jobtracker/db"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewUserService(db *pgxpool.Pool, logger *slog.Logger, queries *db.Queries) *UserService {
	return &UserService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (s *UserService) RegisterUser(ctx context.Context, email, name, plainPassword string) (db.UserAccount, error) {
}
