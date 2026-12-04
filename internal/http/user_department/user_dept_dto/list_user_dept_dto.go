package userdeptdto

type ListUserDepartmentDTO struct {
	UserID       int64 `json:"user_id,omitempty"`
	DepartmentID int64 `json:"department_id,omitempty"`
	Page         int   `json:"page"`
	Limit        int   `json:"limit"`
}
