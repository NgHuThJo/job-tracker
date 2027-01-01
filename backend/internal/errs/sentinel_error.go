package errs

import "errors"

var (
	ErrNotFound       = errors.New("resource not found")
	ErrConflict       = errors.New("resource already exists")
	ErrInvalidInput   = errors.New("invalid input data")
	ErrTokenReused    = errors.New("revoked token is reused")
	ErrTokenExpired   = errors.New("token has expired")
	ErrInternalServer = errors.New("unknown server-side error")
)
