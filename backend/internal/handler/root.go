package handler

import (
	"context"
	"jobtracker/internal/api"
	"net/http"
)

var _ api.Handler = (*RootHandler)(nil)

type RootHandler struct {
	*UserHandler
	*JobHandler
}

func NewRootHandler(users *UserHandler, jobs *JobHandler) *RootHandler {
	return &RootHandler{
		UserHandler: users,
		JobHandler:  jobs,
	}
}

func (h *RootHandler) NewError(ctx context.Context, err error) *api.BadRequestStatusCode {
	return &api.BadRequestStatusCode{
		StatusCode: http.StatusBadRequest,
		Response: api.BadRequest{
			Code:    http.StatusBadRequest,
			Message: api.NonEmptyString(err.Error()),
		},
	}
}
