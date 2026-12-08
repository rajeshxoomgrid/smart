package userdeptstore

import (
	"context"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

func (s *UserDeptStore) List(ctx context.Context, tenantID int64, req userdeptdto.UserDeptListDTO) ([]userdeptdto.UserDeptResponseDTO, error) {
	query := `
	SELECT` + selectColumns + `FROM public.user_department
	WHERE tenant_id = $1
	AND is_deleted = FALSE
	AND ($2::BIGINT IS BULL OR user_id =$2)
	AND ($3::BIGINT IS BULL OR department_id =$3)
	ORDER BY id DESC
	LIMIT $4 OFFSET $5
	`
	rows, err := s.db.QueryContext(
		ctx,
		query,
		tenantID,
		req.UserID,
		req.DepartmentID,
		req.Limit,
		req.Offset,
	)

	if err != nil {
		return nil, err
	}

	result := make([]userdeptdto.UserDeptResponseDTO, 0)
	for rows.Next() {
		data, err := scanUserDept(rows)
		if err != nil {
			return nil, err
		}

		result = append(result, *data)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return nil, err
}
