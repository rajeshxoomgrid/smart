package userdeptstore

import (
	"context"
)

func (s *UserDeptStore) CreateUserDept(ctx context.Context, tenantID, userID, departmentID, createdBy int64) (int64, error) {
	var id int64

	err := s.db.QueryRowContext(ctx, `
        INSERT INTO user_department (
            tenant_id,
            user_id,
            department_id,
            created_by
        )
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `,
		tenantID,
		userID,
		departmentID,
		createdBy,
	).Scan(&id)

	return id, err
}
