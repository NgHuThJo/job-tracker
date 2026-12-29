package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var DefaultSigningMethod = jwt.SigningMethodEd25519{}

func GenerateJWT(userID int64, secretKey []byte) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(&DefaultSigningMethod, claims)

	return token.SignedString(secretKey)
}
