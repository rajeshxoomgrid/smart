package userdeptstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_department/user_dept_dto"
)

func (s *UserDeptStore) CreateUserDeptStoreTx(ctx context.Context, tx *sql.Tx, userID, tenantID, departmentID int64) (*userdeptdto.UserDepartmentResponseDTO, error) {
	var result userdeptdto.UserDepartmentResponseDTO

	err := tx.QueryRowContext(
		ctx,
		queryCreateUserDepartment,
		tenantID,
		userID,
		departmentID,
		userID,
		userID,
	).Scan(
		&result.ID,
		result.TenantID,
		&result.UserID,
		&result.DepartmentID,
		&result.CreatedBy,
		&result.UpdatedBy,
		&result.IsDeleted,
		&result.CreatedAt,
		&result.UpdatedAt,
		&result.DeletedAt,
	)

	if err != nil {
		if isDuplicateError(err) {
			return nil, ErrDuplicate
		}

		return nil, fmt.Errorf(
			"create user department: %w",
			err,
		)
	}

	return &result, nil
}

func isDuplicateError(err error) bool {
	var pqErr *pq.Error

	if errors.As(err, &pqErr) {
		return pqErr.Code == "23505"
	}

	return false
}
