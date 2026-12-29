package auth

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	svc *AuthService
}

func NewAuthHandler(db *pgxpool.Pool, queries *db.Queries, logger *slog.Logger) *AuthService {
	return &AuthService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (h *AuthHandler) RegisterUser(ctx context.Context, req *api.RegisterUserReq) (api.RegisterUserRes, error) {
	params := db.RegisterUserParams{
		Name:  string(req.Name),
		Email: string(req.Email),
	}

	err := h.svc.RegisterUser(ctx, params)

	if err != nil {
		return nil, err
	}

	res := api.RegisterUserNoContent{}

	return &res, nil
}
func (h *AuthHandler) LoginUser(ctx context.Context, req *api.LoginUserReq) (api.LoginUserRes, error) {
	email := string(req.Email)
	password := string(req.Password)

	err := h.svc.LoginUser(ctx, email, password)

	if err != nil {
		return nil, err
	}

	res := api.LoginUserOK{}

	return &res, nil
}
