package auth

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/auth"
	"jobtracker/internal/errs"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthService struct {
	db     *pgxpool.Pool
	q      *db.Queries
	Logger *slog.Logger
}

type JwtTokens struct {
	Token        string
	RefreshToken string
}

func NewAuthService(db *pgxpool.Pool, queries *db.Queries, logger *slog.Logger) *AuthService {
	return &AuthService{
		db:     db,
		q:      queries,
		Logger: logger,
	}
}

func (svc *AuthService) RegisterUser(ctx context.Context, params db.RegisterUserParams) error {
	_, err := svc.q.RegisterUser(ctx, params)

	if err != nil {
		return errs.HandleDbError(svc.Logger, api.RegisterUserOperation, err)
	}

	return nil
}

func (svc *AuthService) LoginUser(ctx context.Context, email, password string) (JwtTokens, error) {
	row, err := svc.q.GetUserCredentials(ctx, email)
	if err != nil {
		return JwtTokens{}, errs.HandleDbError(svc.Logger, api.RegisterUserOperation, err)
	}

	match, err := VerifyPassword(password, row.PasswordHash)
	if err != nil {
		svc.Logger.Error("failed to verify password", slog.Any("error", err))
		return JwtTokens{}, errs.ErrInvalidInput
	}
	if !match {
		return JwtTokens{}, errs.ErrInvalidInput
	}

	token, err := GenerateJWT(row.ID, auth.DefaultJwtSecretKey)
	if err != nil {
		return JwtTokens{}, errs.ErrInvalidInput
	}

	rawRefreshToken, refreshTokenHash, err := GenerateRefreshToken()
	if err != nil {
		return JwtTokens{}, errs.ErrInvalidInput
	}

	params := db.CreateRefreshTokenParams{
		UserID:    row.ID,
		TokenHash: refreshTokenHash,
		IsRevoked: false,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	if err := svc.q.CreateRefreshToken(ctx, params); err != nil {
		return JwtTokens{}, errs.HandleDbError(svc.Logger, api.LoginUserOperation, err)
	}

	return JwtTokens{
		Token:        token,
		RefreshToken: rawRefreshToken,
	}, nil
}

func (svc *AuthService) LogoutUser(ctx context.Context, rawRefreshToken string) error {
	// Delete token from database
	rowsAffected, err := svc.q.RevokeRefreshToken(ctx, rawRefreshToken)
	if err != nil {
		return errs.HandleDbError(svc.Logger, api.LogoutUserOperation, err)
	}

	if rowsAffected == 0 {
		svc.Logger.Error("failed to revoke token", slog.String("token", rawRefreshToken))
		return errs.ErrInvalidInput
	}

	return nil
}
