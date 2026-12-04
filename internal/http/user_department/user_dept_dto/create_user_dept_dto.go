package userdeptdto

type CreateDepartmentDTO struct {
	UserID       int64 `json:"user_id"`
	DepartmentID int64 `json:"department_id"`
}
