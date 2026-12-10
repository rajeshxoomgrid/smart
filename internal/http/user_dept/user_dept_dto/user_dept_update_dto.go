package userdeptdto

type UpdateUserDeptDTO struct {
	CreatePerm           *bool `json:"create_perm,omitempty"`
	ReadPerm             *bool `json:"read_perm,omitempty"`
	UpdatePerm           *bool `json:"update_perm,omitempty"`
	DeletePerm           *bool `json:"delete_perm,omitempty"`
	View                 *bool `json:"view,omitempty"`
	TempUpdatePermission *bool `json:"temp_update_permission,omitempty"`
	SuperPermission      *bool `json:"super_permission,omitempty"`
}
