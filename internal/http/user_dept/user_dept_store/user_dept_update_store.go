package userdeptstore

import (
	"context"
	"database/sql"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// UPDATE
// Uses *sql.Tx
// Only supplied fields are updated.
// ============================================================

func (s *UserDeptStore) UpdateUserDept(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, actorID, id int64,
	req userdeptdto.UpdateUserDeptDTO,
) (*userdeptdto.UserDeptResponseDTO, error) {

	query := `
        UPDATE public.user_department
        SET
            create_perm = COALESCE($1::BOOLEAN, create_perm),
            read_perm = COALESCE($2::BOOLEAN, read_perm),
            update_perm = COALESCE($3::BOOLEAN, update_perm),
            delete_perm = COALESCE($4::BOOLEAN, delete_perm),
            temp_update_permission = COALESCE($5::BOOLEAN, temp_update_permission),
            super_permission = COALESCE($6::BOOLEAN, super_permission),
            updated_by = $7
        WHERE tenant_id = $8
          AND id = $9
          AND is_deleted = FALSE
        RETURNING ` + selectColumns

	row := tx.QueryRowContext(
		ctx,
		query,
		req.CreatePerm,
		req.ReadPerm,
		req.UpdatePerm,
		req.DeletePerm,
		req.TempUpdatePermission,
		req.SuperPermission,
		actorID,
		tenantID,
		id,
	)

	data, err := scanUserDept(row)
	if err != nil {
		return nil, err
	}

	return data, nil
}
