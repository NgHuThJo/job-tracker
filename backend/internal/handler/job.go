package handler

import (
	"context"
	"jobtracker/internal/api"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type JobService struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

type JobHandler struct {
	svc *JobService
}

func NewJobHandler(svc *JobService) *JobHandler {
	return &JobHandler{
		svc: svc,
	}
}
func NewJobService(db *pgxpool.Pool, logger *slog.Logger) *JobService {
	return &JobService{
		db:     db,
		logger: logger,
	}
}

func (h *JobHandler) GetJob(ctx context.Context, params api.GetJobParams) (api.GetJobRes, error) {
	h.svc.logger.Info("get job handler")
	return api.GetJobRes{}
}

func (h *JobHandler) DeleteJob(ctx context.Context, params api.DeleteJobParams) (api.DeleteJobRes, error) {
}
