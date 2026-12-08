package signedtoken

import "errors"

var (
	errInvalidKey   = errors.New("key must not be empty")
	errInvalidLabel = errors.New("label must be nonempty and contain no NUL")
	errInvalidToken = errors.New("invalid token")
)
