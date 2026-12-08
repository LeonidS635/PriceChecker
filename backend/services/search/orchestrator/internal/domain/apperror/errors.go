package apperror

import "errors"

var (
	ErrInvalidArgument     = errors.New("invalid argument")
	ErrSearchNotFound      = errors.New("search not found or expired")
	ErrSearchOwnerMismatch = errors.New("search belongs to another user")
	ErrIncorrectTask       = errors.New("incorrect task")
)
