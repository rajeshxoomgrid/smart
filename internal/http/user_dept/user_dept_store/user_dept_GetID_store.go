package userdeptstore

import (
	"context"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// GET BY ID
// Uses *sql.DB
// ============================================================

func (s *UserDeptStore) GetByIDStore(ctx context.Context, tenantID int64, userID int64) (*userdeptdto.UserDeptResponseDTO, error) {

	query := `
        SELECT ` + selectColumns + `
        FROM public.user_department
        WHERE tenant_id = $1
          AND user_id = $2
          AND is_deleted = FALSE
    `

	return scanUserDept(
		s.db.QueryRowContext(
			ctx,
			query,
			tenantID,
			userID,
		),
	)
}
