package apperrors

import "errors"

var (
	ErrDependency      = errors.New("dependency failure")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrNotFound        = errors.New("not found")
)
