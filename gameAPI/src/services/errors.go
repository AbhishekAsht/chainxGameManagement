package services

import "errors"

// Common errors
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailExists        = errors.New("email already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailSendFailed    = errors.New("failed to send email")
)

// Password reset specific errors
var (
	ErrInvalidToken    = errors.New("invalid reset token")
	ErrTokenExpired    = errors.New("reset token expired")
	ErrInvalidPassword = errors.New("invalid password format")
)
