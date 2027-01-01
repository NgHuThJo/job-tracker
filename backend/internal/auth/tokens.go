package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const RefreshTokenTTL = 7 * 24 * time.Hour
const JwtTTL = time.Hour

var DefaultSigningMethod = jwt.SigningMethodEd25519{}

// TODO: remove secret key when done with dev
var DefaultJwtSecretKey = "some-random-jwt-secret-key-string"

func GenerateJWT(userID int64, secretKey []byte) (string, error) {
	now := time.Now()

	claims := jwt.MapClaims{
		"sub": strconv.FormatInt(userID, 10),
		"exp": now.Add(JwtTTL).Unix(),
		"iat": now.Unix(),
	}

	token := jwt.NewWithClaims(&DefaultSigningMethod, claims)

	return token.SignedString(secretKey)
}

func GenerateRefreshToken() (rawToken string, tokenHash string, err error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", "", fmt.Errorf("failed to fill byte array of refresh token: %w", err)
	}

	// For cookies, Base64 is needed because raw bytes contain unprintable control characters,
	// quotes and semicolons which break HTTP headers
	rawToken = base64.RawStdEncoding.EncodeToString(bytes)
	// Here, Base64 is used to convert raw binary bytes into a readable string
	tokenHash = HashToken(rawToken)

	return rawToken, tokenHash, nil
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])

	return tokenHash
}
