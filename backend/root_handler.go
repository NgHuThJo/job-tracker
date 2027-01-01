package main

import (
	"context"
	"errors"
	"jobtracker/internal/api"
	"jobtracker/internal/auth"
	"jobtracker/internal/contact"
	"jobtracker/internal/errs"
	"jobtracker/internal/interview"
	"jobtracker/internal/job"
	"jobtracker/internal/user"
	"net/http"
)

// var _ api.Handler = (*RootHandler)(nil)

type RootHandler struct {
	*user.UserHandler
	*job.JobHandler
	*interview.InterviewHandler
	*contact.ContactHandler
	*auth.AuthHandler
	// api.UnimplementedHandler
}

func NewRootHandler(users *user.UserHandler, jobs *job.JobHandler, interviews *interview.InterviewHandler, contacts *contact.ContactHandler, auth *auth.AuthHandler) *RootHandler {
	return &RootHandler{
		UserHandler:      users,
		JobHandler:       jobs,
		InterviewHandler: interviews,
		ContactHandler:   contacts,
		AuthHandler:      auth,
	}
}

// Is invoked whenever request validator fails or handler returns (nil, error)
func (h *RootHandler) NewError(ctx context.Context, err error) *api.DefaultErrorStatusCode {
	var code int

	switch {
	case errors.Is(err, errs.ErrInvalidInput):
		code = http.StatusBadRequest
	case errors.Is(err, errs.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, errs.ErrConflict):
		code = http.StatusConflict
	case errors.Is(err, errs.ErrTokenExpired):
		code = http.StatusInternalServerError
	case errors.Is(err, errs.ErrTokenReused):
		code = http.StatusInternalServerError
	case errors.Is(err, errs.ErrInternalServer):
		code = http.StatusInternalServerError
	default:
		code = http.StatusInternalServerError
	}

	return &api.DefaultErrorStatusCode{
		StatusCode: code,
		Response: api.DefaultError{
			Code:    code,
			Message: err.Error(),
		},
	}
}
