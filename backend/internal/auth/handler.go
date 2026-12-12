package auth

import (
	"context"
	"job-tracker/internal/api"
)

func (h *Handler) GetUser(ctx context.Context) (*api.User, error) {
	return &api.User{}, nil
}
