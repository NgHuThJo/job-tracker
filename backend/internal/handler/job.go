package handler

import (
	"context"
	"jobtracker/internal/api"
	"jobtracker/internal/service"
	"log/slog"
)

type JobHandler struct {
	svc *service.JobService
}

func NewJobHandler(svc *service.JobService) *JobHandler {
	return &JobHandler{
		svc: svc,
	}
}

func (h *JobHandler) GetJob(ctx context.Context, params api.GetJobParams) (api.GetJobRes, error) {
	h.svc.Logger.Info("in getjob handler", slog.Int64("job_id", int64(params.ID)))

	// Create domain object
	pgID := int64(params.ID)

	// Make query
	// row, err := h.svc.

	// Convert to response DTO

	// Return response
	return &api.GetJobOK{}
}

func (h *JobHandler) CreateJob(ctx context.Context, req api.CreateJobReq) (api.CreateJobRes, error) {
	h.svc.Logger.Info("in createjob handler")
	return api.CreateJobCreated{}
}

func (h *JobHandler) DeleteJob(ctx context.Context, params api.DeleteJobParams) (api.DeleteJobRes, error) {
	h.svc.Logger.Info("in deletejob handler")
	return api.DeleteJobNoContent{}
}
