package userdeptstore

import (
	"context"
	"database/sql"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// GET BY ID
// Uses *sql.DB
// ============================================================

func (s *UserDeptStore) GetByID(
	ctx context.Context,
	db *sql.DB,
	tenantID int64,
	id int64,
) (*userdeptdto.UserDeptResponseDTO, error) {

	query := `
        SELECT ` + selectColumns + `
        FROM public.user_department
        WHERE tenant_id = $1
          AND id = $2
          AND is_deleted = FALSE
    `

	return scanUserDept(
		db.QueryRowContext(
			ctx,
			query,
			tenantID,
			id,
		),
	)
}
