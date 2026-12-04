package userdeptstore

import (
	"context"
	"database/sql"
	"fmt"
)

func (s *UserDeptStore) ValidateActiveUserStore(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, userID int64,
) error {

	var exists bool

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM "user"
			WHERE tenant_id = $1
			  AND id = $2
			  AND is_deleted = FALSE
			  AND is_active = TRUE
		)
		`,
		tenantID,
		userID,
	).Scan(&exists)

	if err != nil {
		return fmt.Errorf("validate user: %w", err)
	}

	if !exists {
		return ErrUserNotFound
	}

	return nil
}

func (s *UserDeptStore) ValidateActiveDepartmentStore(
	ctx context.Context,
	tx *sql.Tx,
	tenantID, departmentID int64,
) error {

	var exists bool

	err := tx.QueryRowContext(
		ctx,
		`
		SELECT EXISTS (
			SELECT 1
			FROM department_master
			WHERE tenant_id = $1
			  AND id = $2
			  AND is_deleted = FALSE
		)
		`,
		tenantID,
		departmentID,
	).Scan(&exists)

	if err != nil {
		return fmt.Errorf("validate department: %w", err)
	}

	if !exists {
		return ErrDepartmentNotFound
	}

	return nil
}
