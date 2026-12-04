package userdeptservice

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid input")
	ErrDuplicateAssignment = errors.New("user is already assigned to this department")
	ErrUserNotFound        = errors.New("user not found or inactive")
	ErrDepartmentNotFound  = errors.New("department not found")
	ErrAssignmentNotFound  = errors.New("department assignment not found")
)
