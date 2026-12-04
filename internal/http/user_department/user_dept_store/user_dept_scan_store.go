package userdeptstore

import (
	"context"
	"database/sql"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_department/user_dept_dto"
)

func scanAssignments(
	rows *sql.Rows,
) ([]userdeptdto.UserDepartmentResponseDTO, error) {

	var assignments []userdeptdto.UserDepartmentResponseDTO

	for rows.Next() {
		var item userdeptdto.UserDepartmentResponseDTO

		err := rows.Scan(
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

		assignments = append(assignments, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return assignments, nil
}

// List assignments with optional filters.
func (s *UserDeptStore) List(
	ctx context.Context,
	tenantID int64,
	userID, departmentID int64,
	limit, offset int,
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
          AND is_deleted = FALSE
          AND ($2 = 0 OR user_id = $2)
          AND ($3 = 0 OR department_id = $3)
        ORDER BY id DESC
        LIMIT $4 OFFSET $5
    `, tenantID, userID, departmentID, limit, offset)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	return scanAssignments(rows)
}
