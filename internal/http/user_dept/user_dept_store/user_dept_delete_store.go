package userdeptstore

import (
	"context"
	"database/sql"
	"fmt"
)

// ============================================================
// DELETE USER DEPARTMENT
// Soft Delete
// ============================================================

func (s *UserDeptStore) Delete(
	ctx context.Context,
	tx *sql.Tx,
	tenantID int64,
	actorID int64,
	id int64,
) error {

	if tx == nil {
		return fmt.Errorf("transaction is nil")
	}

	query := `
		UPDATE public.user_department
		SET
			is_deleted = TRUE,
			deleted_by = $1,
			deleted_at = NOW(),
			updated_at = NOW()
		WHERE
			tenant_id = $2
			AND id = $3
			AND is_deleted = FALSE
	`

	result, err := tx.ExecContext(
		ctx,
		query,
		actorID,
		tenantID,
		id,
	)
	if err != nil {
		return fmt.Errorf("delete user department: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted rows: %w", err)
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
