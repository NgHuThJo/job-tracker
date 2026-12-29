package auth

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/errs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

func NewAuthService(db *pgxpool.Pool, queries *db.Queries, logger *slog.Logger) *AuthService {
	return &AuthService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (svc *AuthService) RegisterUser(ctx context.Context, params db.RegisterUserParams, secretKey []byte) (string, error) {
	row, err := svc.q.RegisterUser(ctx, params)

	if err != nil {
		return "", errs.HandleDbError(svc.Logger, api.RegisterUserOperation, err)
	}

	token, err := GenerateJWT(row.ID, secretKey)
	if err != nil {
		return "", errs.ErrInvalidInput
	}

	return token, nil
}

func (svc *AuthService) LoginUser(ctx context.Context, email, password string) error {
	row, err := svc.q.GetUserCredentials(ctx, email)
	if err != nil {
		return errs.HandleDbError(svc.Logger, api.RegisterUserOperation, err)
	}

	match, err := VerifyPassword(password, row.PasswordHash)
	if err != nil {
		svc.Logger.Info("failed to verify password", slog.Any("error", err))
		return errs.ErrInvalidInput
	}
	if !match {
		return errs.ErrInvalidInput
	}

	return nil
}
