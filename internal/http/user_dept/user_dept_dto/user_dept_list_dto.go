package userdeptdto

type UserDeptListDTO struct {
	UserID       *int64 `json:"user_id"`
	DepartmentID *int64 `json:"department_id"`

	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}
