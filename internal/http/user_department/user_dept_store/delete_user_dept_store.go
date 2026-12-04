package userdeptstore

import (
	"context"
	"database/sql"
)

// Soft delete.
func (s *UserDeptStore) Delete(
	ctx context.Context,
	tenantID, id, deletedBy int64,
) error {

	result, err := s.db.ExecContext(ctx, `
        UPDATE user_department
        SET is_deleted = TRUE,
            deleted_at = NOW(),
            deleted_by = $1
        WHERE id = $2
          AND tenant_id = $3
          AND is_deleted = FALSE
    `, deletedBy, id, tenantID)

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
