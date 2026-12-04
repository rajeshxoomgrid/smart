package userdeptstore

import (
	"context"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_department/user_dept_dto"
)

// Get assignment by ID.
func (s *UserDeptStore) GetByID(
	ctx context.Context,
	tenantID, id int64,
) (*userdeptdto.UserDepartmentResponseDTO, error) {

	var item userdeptdto.UserDepartmentResponseDTO

	err := s.db.QueryRowContext(ctx, `
        SELECT
            id,
            tenant_id,
            user_id,
            department_id,
            created_by,
            updated_by,
            is_deleted,
            created_at,
            updated_at,
            deleted_at
        FROM user_department
        WHERE id = $1
          AND tenant_id = $2
          AND is_deleted = FALSE
    `, id, tenantID).Scan(
		&item.ID,
		&item.TenantID,
		&item.UserID,
		&item.DepartmentID,
		&item.CreatedBy,
		&item.UpdatedBy,
		&item.IsDeleted,
		&item.CreatedAt,
		&item.UpdatedAt,
		&item.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &item, nil
}

// Get users by department.
func (s *UserDeptStore) GetByDepartmentID(
	ctx context.Context,
	tenantID, departmentID int64,
) ([]userdeptdto.UserDepartmentResponseDTO, error) {

	rows, err := s.db.QueryContext(ctx, `
        SELECT
            id,
            tenant_id,
            user_id,
            department_id,
            created_by,
            updated_by,
            is_deleted,
            created_at,
            updated_at,
            deleted_at
        FROM user_department
        WHERE tenant_id = $1
          AND department_id = $2
          AND is_deleted = FALSE
        ORDER BY id DESC
    `, tenantID, departmentID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return scanAssignments(rows)
}
