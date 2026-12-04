package userdeptstore


import "errors"

var (
	ErrDuplicate          = errors.New("user already assigned to this department")
	ErrUserNotFound       = errors.New("active user not found")
	ErrDepartmentNotFound = errors.New("active department not found")
	ErrRecordNotFound     = errors.New("user department record not found")
)