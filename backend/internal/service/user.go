package service

import (
	"jobtracker/db"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	Db     *pgxpool.Pool
	Q      *db.Queries
	Logger *slog.Logger
}

func NewUserService(db *pgxpool.Pool, logger *slog.Logger, queries *db.Queries) *UserService {
	return &UserService{
		Db:     db,
		Q:      queries,
		Logger: logger,
	}
}
