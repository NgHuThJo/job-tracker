package handler

import (
	"context"
	"jobtracker/internal/api"
	"net/http"
)

var _ api.Handler = (*Handler)(nil)

type Handler struct {
	*UserHandler
}

func New(users *UserHandler) *Handler {
	return &Handler{
		UserHandler: users,
	}
}

func (h *Handler) NewError(ctx context.Context, err error) *api.BadRequestStatusCode {
	return &api.BadRequestStatusCode{
		StatusCode: http.StatusBadRequest,
		Response: api.HTTPError{
			Code:    http.StatusBadRequest,
			Message: api.NonEmptyString(err.Error()),
		},
	}
}
