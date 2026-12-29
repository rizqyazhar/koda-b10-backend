package apierror

import "errors"

var (
	ErrInvalidFormat     = errors.New("invalid hash format")
	ErrWrongAlgorithm    = errors.New("wrong algorithm used")
	ErrMismatchedVersion = errors.New("mismatched argon2id version")
	ErrInvalidConfig     = errors.New("invalid config")
	ErrInvalidEncoding   = errors.New("invalid encoding")
	ErrMismatchedHash    = errors.New("mismatched hash")
)