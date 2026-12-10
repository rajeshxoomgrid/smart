package userdeptstore

import (
	"context"
	"database/sql"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// CREATE
// Uses *sql.Tx
// ============================================================

func (s *UserDeptStore) CreateUserDeptStoreTx(
	ctx context.Context,
	tx *sql.Tx,
	tenantID int64,
	actorID int64,
	req userdeptdto.CreateUserDeptDTO,
) (*userdeptdto.UserDeptResponseDTO, error) {

	query := createQuery + selectColumns

	row := tx.QueryRowContext(
		ctx,
		query,
		tenantID,
		req.UserID,
		req.DepartmentID,
		boolValue(req.CreatePerm),
		boolValue(req.ReadPerm),
		boolValue(req.UpdatePerm),
		boolValue(req.DeletePerm),
		boolValue(req.View),
		boolValue(req.TempUpdatePermission),
		boolValue(req.SuperPermission),
		actorID,
	)

	response, err := scanUserDept(row)
	if err != nil {
		return nil, err
	}

	return response, nil
}
