package interview

import (
	"jobtracker/db"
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
