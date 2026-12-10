package userdeptdto

import "time"

type UserDeptResponseDTO struct {
	ID           int64 `json:"id"`
	TenantID     int64 `json:"tenant_id"`
	UserID       int64 `json:"user_id"`
	DepartmentID int64 `json:"department_id"`

	CreatePerm           bool `json:"create_perm"`
	ReadPerm             bool `json:"read_perm"`
	UpdatePerm           bool `json:"update_perm"`
	DeletePerm           bool `json:"delete_perm"`
	View                 bool `json:"view"`
	TempUpdatePermission bool `json:"temp_update_permission"`
	SuperPermission      bool `json:"super_permission"`

	CreatedBy *int64 `json:"created_by"`
	UpdatedBy *int64 `json:"updated_by"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
