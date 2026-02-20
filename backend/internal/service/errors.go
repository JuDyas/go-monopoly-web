package service

import "errors"

// User errors
var (
	ErrUserDataNotFound     = errors.New("user data not found")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrFailedToHashPassword = errors.New("failed to hash password")
)
