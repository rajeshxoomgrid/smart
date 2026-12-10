package userdeptdto

type CreateUserDeptDTO struct {
	UserID       int64 `json:"user_id" validate:"required,gt=0"`
	DepartmentID int64 `json:"department_id" validate:"required,gt=0"`

	CreatePerm           *bool `json:"create_perm,omitempty"`
	ReadPerm             *bool `json:"read_perm,omitempty"`
	UpdatePerm           *bool `json:"update_perm,omitempty"`
	DeletePerm           *bool `json:"delete_perm,omitempty"`
	View                 *bool `json:"view,omitempty"`
	TempUpdatePermission *bool `json:"temp_update_permission,omitempty"`
	SuperPermission      *bool `json:"super_permission,omitempty"`
}
