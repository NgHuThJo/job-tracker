package auth

import (
	"context"
	"fmt"
	"jobtracker/db"
	"jobtracker/internal/api"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	svc *AuthService
}

func CreateDefaultRefreshToken(refreshToken string) http.Cookie {
	return http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		MaxAge:   7 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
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

	res := api.RegisterUserCreated{}

	return &res, nil
}

func (h *AuthHandler) LoginUser(ctx context.Context, req *api.LoginUserReq) (api.LoginUserRes, error) {
	email := string(req.Email)
	password := string(req.Password)

	tokens, err := h.svc.LoginUser(ctx, email, password)

	if err != nil {
		return nil, err
	}

	refreshCookie := CreateDefaultRefreshToken(tokens.RefreshToken)

	res := api.LoginUserOKHeaders{
		SetCookie: refreshCookie.String(),
		Response: api.LoginUserOK{
			Jwt: tokens.Token,
		},
	}

	return &res, nil
}

func (h *AuthHandler) LogoutUser(ctx context.Context) (api.LogoutUserRes, error) {
	rawRefreshToken, ok := RefreshTokenFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("failed to get refresh token from context: %s", rawRefreshToken)
	}

	err := h.svc.LogoutUser(ctx, rawRefreshToken)

	if err != nil {
		return nil, err
	}

	// Delete refresh token from cookie header
	refreshCookie := CreateDefaultRefreshToken(rawRefreshToken)

	res := api.LogoutUserNoContent{
		SetCookie: refreshCookie.String(),
	}

	return &res, nil
}
