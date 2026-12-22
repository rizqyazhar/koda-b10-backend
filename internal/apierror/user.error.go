package apierror

import "errors"

var ErrDuplicate = errors.New("Email already used")

var ErrFailedRegister = errors.New("Register failed")