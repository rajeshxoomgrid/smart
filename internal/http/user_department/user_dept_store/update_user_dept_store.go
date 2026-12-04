package userdeptstore

import (
	"context"
	"database/sql"
)

// Update department assignment.
func (s *UserDeptStore) Update(
	ctx context.Context,
	tenantID, id, departmentID, updatedBy int64,
) error {

	result, err := s.db.ExecContext(ctx, `
        UPDATE user_department
        SET department_id = $1,
            updated_by = $2
        WHERE id = $3
          AND tenant_id = $4
          AND is_deleted = FALSE
    `, departmentID, updatedBy, id, tenantID)

	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
