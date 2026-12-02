package permissiondto

type PermissionFullResponse struct {
	ID           int64 `json:"id"`
	UserID       int64 `json:"user_id"`
	RoleID       int64 `json:"role_id"`
	DepartmentID int64 `json:"department_id"`
	// AllPerm              bool  `json:"all_perm"`
	CreatePerm           bool `json:"create_perm"`
	ReadPerm             bool `json:"read_perm"`
	UpdatePerm           bool `json:"update_perm"`
	DeletePerm           bool `json:"delete_perm"`
	TempUpdatePermission bool `json:"temp_update_permission"`
}

type PermissionHODResponse struct {
	ID           int64 `json:"id"`
	UserID       int64 `json:"user_id"`
	RoleID       int64 `json:"role_id"`
	DepartmentID int64 `json:"department_id"`
	// AllPerm              bool  `json:"all_perm"`
	CreatePerm           bool `json:"create_perm"`
	ReadPerm             bool `json:"read_perm"`
	UpdatePerm           bool `json:"update_perm"`
	TempUpdatePermission bool `json:"temp_update_permission"`
}

type PermissionOtherResponse struct {
	ID           int64 `json:"id"`
	UserID       int64 `json:"user_id"`
	RoleID       int64 `json:"role_id"`
	DepartmentID int64 `json:"department_id"`
	// AllPerm              bool  `json:"all_perm"`
	CreatePerm           bool `json:"create_perm"`
	ReadPerm             bool `json:"read_perm"`
	TempUpdatePermission bool `json:"temp_update_permission"`
}
