package apierror

import "errors"

var (
	ErrDuplicate     = errors.New("email already registered")
	ErrFailedRegister = errors.New("failed to register user")

	ErrUserNotFound  = errors.New("user not found")
	ErrWrongPassword = errors.New("wrong password")
	ErrFailedLogin   = errors.New("failed to login")

	ErrFailedReadUser   = errors.New("failed to read user")
	ErrFailedUpdateUser = errors.New("failed to update user")
	ErrEmptyUpdate = errors.New("at least one field must be updated")
	ErrFailedDeleteUser = errors.New("failed to delete user")
)