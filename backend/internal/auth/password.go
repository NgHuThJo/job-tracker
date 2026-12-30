package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type PasswordHashParams struct {
	Memory     uint32
	Iterations uint32
	Threads    uint8
	SaltLength uint32
	KeyLength  uint32
}

var DefaultPasswordHashParams = &PasswordHashParams{
	Memory:     64 * 1024, // 64 MiB
	Iterations: 3,
	Threads:    2,
	SaltLength: 16,
	KeyLength:  32,
}

func HashPassword(password string, p *PasswordHashParams) (string, error) {
	if p == nil {
		p = DefaultPasswordHashParams
	}

	if p.Memory == 0 || p.Iterations == 0 || p.Threads == 0 {
		return "", fmt.Errorf("invalid argon2id parameters")
	}

	// Generate random salt, use "crypto/rand" instead of "math/rand"
	salt := make([]byte, p.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	// Compute the Argon2id hash
	hash := argon2.IDKey([]byte(password), salt, p.Iterations, p.Memory, p.Threads, p.KeyLength)

	// Encode to unpadded Base64
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// Format into standard PHC string; each $ section holds one kind of metadata
	phcString := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Iterations, p.Threads, b64Salt, b64Hash)

	return phcString, nil
}

func VerifyPassword(password, phcString string) (bool, error) {
	// Note: index 0 is empty before first "$"
	parts := strings.Split(phcString, "$")

	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, fmt.Errorf("invalid hash format")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, fmt.Errorf("incompatible argon2 version: %w", err)
	}

	var params PasswordHashParams
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.Memory, &params.Iterations, &params.Threads); err != nil {
		return false, fmt.Errorf("invalid password hash parameters: %w", err)
	}

	if params.Memory == 0 || params.Iterations == 0 || params.Threads == 0 {
		return false, fmt.Errorf("invalid argon2id parameters")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("failed to decode password hash salt: %w", err)
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("failed to decode expected password hash: %w", err)
	}
	params.KeyLength = uint32(len(expectedHash))

	actualHash := argon2.IDKey([]byte(password), salt, params.Iterations, params.Memory, params.Threads, params.KeyLength)

	match := subtle.ConstantTimeCompare(expectedHash, actualHash) == 1

	return match, nil
}
