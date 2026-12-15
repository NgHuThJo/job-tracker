package handler

import (
	"context"
	"jobtracker/internal/api"
)

type UserService interface {
	Create(ctx context.Context, req *api.CreateUserReq) (api.CreateUserRes, error)
	GetByID(ctx context.Context, id int64) (api.GetUserRes, error)
}

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *api.CreateUserReq) (api.CreateUserRes, error) {
	return h.svc.Create(ctx, req)
}

func (h *UserHandler) GetUser(ctx context.Context, params api.GetUserParams) (api.GetUserRes, error) {
	return h.svc.GetByID(ctx, int64(params.ID))
}
