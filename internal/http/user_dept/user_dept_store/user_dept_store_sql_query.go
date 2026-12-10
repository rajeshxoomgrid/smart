package userdeptstore

import userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"

// ============================================================
// COMMON SELECT COLUMNS
// ============================================================

const selectColumns = `
    id,
    tenant_id,
    user_id,
    department_id,
    create_perm,
    read_perm,
    update_perm,
    delete_perm,
    view,
    temp_update_permission,
    super_permission,
    created_by,
    updated_by,
    created_at,
    updated_at
`

// ============================================================
// SCAN
// ============================================================

func scanUserDept(
	row interface {
		Scan(...any) error
	},
) (*userdeptdto.UserDeptResponseDTO, error) {

	var data userdeptdto.UserDeptResponseDTO

	err := row.Scan(
		&data.ID,
		&data.TenantID,
		&data.UserID,
		&data.DepartmentID,
		&data.CreatePerm,
		&data.ReadPerm,
		&data.UpdatePerm,
		&data.DeletePerm,
		&data.View,
		&data.TempUpdatePermission,
		&data.SuperPermission,
		&data.CreatedBy,
		&data.UpdatedBy,
		&data.CreatedAt,
		&data.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &data, nil
}

// Create user

const createQuery = `
        INSERT INTO public.user_department (
            tenant_id,
            user_id,
            department_id,
            create_perm,
            read_perm,
            update_perm,
            delete_perm,
            view,
            temp_update_permission,
            super_permission,
            created_by
        )
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
        RETURNING `
