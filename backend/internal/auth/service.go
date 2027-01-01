package auth

import (
	"context"
	"fmt"
	"jobtracker/db"
	"jobtracker/internal/api"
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

func (svc *AuthService) RegisterUser(ctx context.Context, params db.CreateUserWithCredentialsParams) error {
	_, err := svc.q.CreateUserWithCredentials(ctx, params)

	if err != nil {
		return errs.HandleDbError(svc.Logger, api.RegisterUserOperation, err)
	}

	return nil
}

func (svc *AuthService) LoginUser(ctx context.Context, email, password string) (JwtTokens, error) {
	row, err := svc.q.GetUserCredentials(ctx, email)
	if err != nil {
		return JwtTokens{}, errs.HandleDbError(svc.Logger, api.LoginUserOperation, err)
	}

	match, err := VerifyPassword(password, row.PasswordHash)
	if err != nil {
		svc.Logger.Error("failed to verify password", slog.Any("error", err))
		return JwtTokens{}, errs.ErrInvalidInput
	}
	if !match {
		return JwtTokens{}, errs.ErrInvalidInput
	}

	token, err := GenerateJWT(row.ID, []byte(DefaultJwtSecretKey))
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
		ExpiresAt: time.Now().UTC().Add(RefreshTokenTTL),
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
	hashedRefreshToken := HashToken(rawRefreshToken)

	// Delete token from database
	err := svc.q.RevokeRefreshToken(ctx, hashedRefreshToken)
	if err != nil {
		return errs.HandleDbError(svc.Logger, api.LogoutUserOperation, err)
	}

	return nil
}

func (svc *AuthService) RefreshJWTToken(ctx context.Context, rawRefreshToken string) (newAccessToken string, newRawRefreshToken string, err error) {
	// Hash incoming token
	hashedRefreshToken := HashToken(rawRefreshToken)

	// Start transaction
	tx, err := svc.db.Begin(ctx)
	if err != nil {
		return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
	}
	defer tx.Rollback(ctx)
	qtx := svc.q.WithTx(tx)

	// Get token from database and compare against new token
	row, err := qtx.GetRefreshToken(ctx, hashedRefreshToken)
	if err != nil {
		return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
	}

	// Validate token
	if row.IsRevoked {
		// Revoke all tokens from user
		if err := qtx.RevokeAllRefreshTokensByID(ctx, row.UserID); err != nil {
			return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
		}

		return "", "", errs.ErrTokenReused
	}

	if time.Now().UTC().After(row.ExpiresAt) {
		return "", "", errs.ErrTokenExpired
	}

	// Revoke old token
	if err := qtx.RevokeRefreshToken(ctx, row.TokenHash); err != nil {
		return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
	}

	// Generate new refresh token
	newRawRefreshToken, newRefreshTokenHash, err := GenerateRefreshToken()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate refresh token: %w", err)
	}

	params := db.CreateRefreshTokenParams{
		UserID:    row.UserID,
		TokenHash: newRefreshTokenHash,
		ExpiresAt: time.Now().UTC().Add(
			RefreshTokenTTL,
		),
	}

	// Save new token hash in database
	if err := qtx.CreateRefreshToken(ctx, params); err != nil {
		return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
	}

	// Create new access token
	newAccessToken, err = GenerateJWT(row.UserID, []byte(DefaultJwtSecretKey))
	if err != nil {
		return "", "", fmt.Errorf("failed to generate access token: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return "", "", errs.HandleDbError(svc.Logger, api.RefreshJWTTokenOperation, err)
	}

	return newAccessToken, newRawRefreshToken, nil
}
