package handler

import (
	"context"
	"jobtracker/internal/api"
	"jobtracker/internal/service"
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
	h.svc.Logger.Info("in get job handler")
	return &api.GetJobOK{}
}

func (h *JobHandler) CreateJob(ctx context.Context, req api.CreateJobReq) (api.CreateJobRes, error) {
	h.svc.Logger.Info("in create job handler")
	return api.CreateJobCreated{}
}

func (h *JobHandler) DeleteJob(ctx context.Context, params api.DeleteJobParams) (api.DeleteJobRes, error) {
	h.svc.Logger.Info("in delete job handler")
	return api.DeleteJobNoContent{}
}
