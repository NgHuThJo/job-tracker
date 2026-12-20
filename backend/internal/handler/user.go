package handler

import (
	"context"
	"jobtracker/internal/api"
	"jobtracker/internal/service"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *api.CreateUserReq) (api.CreateUserRes, error) {
	h.svc.Logger.Info("create user")

	return &api.CreateUserCreated{
		ID:    api.NumericId(8),
		Name:  api.NonEmptyString("somestring"),
		Email: api.Email("someemail@gmail.com"),
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, params api.GetUserParams) (api.GetUserRes, error) {
	h.svc.Logger.Info("create user")

	return &api.GetUserOK{
		// ID:    api.NumericId(8),
		// Name:  api.NonEmptyString("somestring"),
		// Email: api.Email("someemail@gmail.com"),

	}, nil
}
