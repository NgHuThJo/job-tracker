package handler

import (
	"context"
	"jobtracker/internal/api"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserService struct {
	db     *pgxpool.Pool
	logger *slog.Logger
}

type UserHandler struct {
	svc *UserService
}

func NewUserHandler(svc *UserService) *UserHandler {
	return &UserHandler{
		svc: svc,
	}
}

func NewUserService(db *pgxpool.Pool, logger *slog.Logger) *UserService {
	return &UserService{
		db:     db,
		logger: logger,
	}
}

func (h *UserHandler) CreateUser(ctx context.Context, req *api.CreateUserReq) (api.CreateUserRes, error) {
	h.svc.logger.Info("create user")

	return &api.CreateUserCreated{
		ID:    api.NumericId(8),
		Name:  api.NonEmptyString("somestring"),
		Email: api.Email("someemail@gmail.com"),
	}, nil
}

func (h *UserHandler) GetUser(ctx context.Context, params api.GetUserParams) (api.GetUserRes, error) {
	h.svc.logger.Info("create user")

	return &api.User{
		ID:    api.NumericId(8),
		Name:  api.NonEmptyString("somestring"),
		Email: api.Email("someemail@gmail.com"),
	}, nil
}
