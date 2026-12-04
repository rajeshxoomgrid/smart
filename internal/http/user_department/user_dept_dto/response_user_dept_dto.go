package userdeptdto

import "time"

type UserDepartmentResponseDTO struct {
	ID           int64 `json:"id"`
	TenantID     int64 `json:"tenant_id"`
	UserID       int64 `json:"user_id"`
	DepartmentID int64 `json:"department_id"`

	CreatedBy *int64 `json:"created_by,omitempty"`
	UpdatedBy *int64 `json:"updated_by,omitempty"`

	IsDeleted bool       `json:"is_deleted"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}
