package user

import (
	"context"
	"jobtracker/internal/api"
)

type UserHandler struct {
	svc *UserService
}

func NewUserHandler(svc *UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

func (h *UserHandler) GetUser(ctx context.Context, req api.GetUserParams) (api.GetUserRes, error) {
	params := int64(req.ID)

	row, err := h.svc.GetUser(ctx, params)

	if err != nil {
		return nil, err
	}

	res := api.GetUserOK{
		ID:    api.NumericId(row.ID),
		Name:  api.NonEmptyString(row.Name),
		Email: api.Email(row.Email),
	}

	return &res, nil
}

func (h *UserHandler) DeleteUser(ctx context.Context, req api.DeleteUserParams) (api.DeleteUserRes, error) {
	params := int64(req.ID)

	err := h.svc.DeleteUser(ctx, params)

	if err != nil {
		return nil, err
	}

	return &api.DeleteUserNoContent{}, nil
}
