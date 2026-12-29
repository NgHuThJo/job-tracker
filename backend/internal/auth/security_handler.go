package auth

import (
	"context"
	"fmt"
	"jobtracker/internal/api"
	"strconv"

	"github.com/go-faster/errors"
	"github.com/golang-jwt/jwt/v5"
)

type SecurityHandler struct {
	jwtSecret []byte
}

func NewSecurityHandler(jwtSecret string) *SecurityHandler {
	return &SecurityHandler{
		jwtSecret: []byte(jwtSecret),
	}
}

type userIDKey struct{}

func WithUserID(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)
	return id, ok
}

func (s *SecurityHandler) HandleBearerAuth(ctx context.Context, operationName api.OperationName, t api.BearerAuth) (context.Context, error) {
	token, err := jwt.Parse(t.Token, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header[jwt.HeaderAlgorithm])
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, errors.Wrap(err, "invalid bearer token")
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return nil, errors.Wrap(err, "missing subject claim")
	}

	userID, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return nil, errors.Wrap(err, "invalid user id type in jwt token")
	}

	return WithUserID(ctx, userID), nil
}

func (s *SecurityHandler) HandleRefreshCookieAuth(ctx context.Context, operationName api.OperationName, t api.RefreshCookieAuth) (context.Context, error) {
	token, err := jwt.Parse(t.APIKey, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header[jwt.HeaderAlgorithm])
		}
		return s.jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, errors.Wrap(err, "invalid refresh token")
	}

	sub, err := token.Claims.GetSubject()
	if err != nil {
		return nil, errors.Wrap(err, "missing subject claim")
	}

	userID, err := strconv.ParseInt(sub, 10, 64)
	if err != nil {
		return nil, errors.Wrap(err, "invalid user id type in refresh token")
	}

	return WithUserID(ctx, userID), nil
}
