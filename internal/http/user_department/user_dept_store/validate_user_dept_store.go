package userdeptstore

import (
	"context"
	"errors"
)

// Check user belong to tenant and active

func (s *UserDeptStore) ValidateUser(ctx context.Context, tenantID, userID int64) error {
	var exists bool

	err := s.db.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM "user"
            WHERE id = $1
              AND tenant_id = $2
              AND is_deleted = FALSE
              AND is_active = TRUE
        )
    `, userID, tenantID).Scan(&exists)

	if err != nil {
		return err
	}

	if !exists {
		return errors.New("user not found or inactive in this tenant")
	}

	return nil

}

// Check department belongs to tenant.
func (s *UserDeptStore) ValidateDepartment(
	ctx context.Context,
	tenantID, departmentID int64,
) error {

	var exists bool

	err := s.db.QueryRowContext(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM department_master
            WHERE id = $1
              AND tenant_id = $2
              AND is_deleted = FALSE
        )
    `, departmentID, tenantID).Scan(&exists)

	if err != nil {
		return err
	}

	if !exists {
		return errors.New("department not found in this tenant")
	}

	return nil
}
