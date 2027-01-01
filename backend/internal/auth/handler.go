package auth

import (
	"context"
	"fmt"
	"jobtracker/db"
	"jobtracker/internal/api"
	"net/http"
)

type AuthHandler struct {
	svc *AuthService
}

func CreateDefaultRefreshTokenCookie(refreshToken string) *http.Cookie {
	return &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		MaxAge:   7 * 24 * 60 * 60,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
}

func DeleteCookie(c *http.Cookie) {
	// Also delete any lingering values, not strictly mandatory
	c.Value = ""
	c.MaxAge = -1
}

func NewAuthHandler(svc *AuthService) *AuthHandler {
	return &AuthHandler{
		svc: svc,
	}
}

func (h *AuthHandler) RegisterUser(ctx context.Context, req *api.RegisterUserReq) (api.RegisterUserRes, error) {
	hashedPassword := HashToken(string(req.Password))

	params := db.CreateUserWithCredentialsParams{
		Name:         string(req.Name),
		Email:        string(req.Email),
		PasswordHash: hashedPassword,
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

	refreshCookieString := CreateDefaultRefreshTokenCookie(tokens.RefreshToken).String()

	res := api.LoginUserOKHeaders{
		SetCookie: refreshCookieString,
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

	refreshCookie := CreateDefaultRefreshTokenCookie("")
	// Delete refresh token from cookie header
	DeleteCookie(refreshCookie)

	res := api.LogoutUserNoContent{
		SetCookie: refreshCookie.String(),
	}

	return &res, nil
}

func (h *AuthHandler) RefreshJWTToken(ctx context.Context) (api.RefreshJWTTokenRes, error) {
	rawRefreshToken, ok := RefreshTokenFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("failed to get refresh token from context: %s", rawRefreshToken)
	}

	// Set refresh token cookie with new refresh token
	accessToken, newRefreshToken, err := h.svc.RefreshJWTToken(ctx, rawRefreshToken)
	if err != nil {
		return nil, err
	}

	refreshCookieString := CreateDefaultRefreshTokenCookie(newRefreshToken).String()

	res := api.RefreshJWTTokenOKHeaders{
		SetCookie: refreshCookieString,
		Response:  accessToken,
	}

	return &res, nil
}
