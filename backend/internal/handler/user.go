package handler

import (
	"context"
	"errors"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/service"

	"github.com/jackc/pgx/v5/pgconn"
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

	params := db.CreateUserParams{
		Name:  string(req.Name),
		Email: string(req.Email),
	}

	user, err := h.svc.Q.CreateUser(ctx, params)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			api.
		}

	}

	return &api.CreateUserCreated{
		ID:    api.NumericId(user.ID),
		Name:  api.NonEmptyString(user.Name),
		Email: api.Email(user.Email),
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
