package userdeptservice

import (
	"context"
	"fmt"

	"github.com/rajeshbond/smart/internal/auth"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_department/user_dept_dto"
)

func (ser *UserDeptService) CreateUserDepartmentServiceTx(ctx context.Context, req userdeptdto.CreateDepartmentDTO, claims *auth.UserClaims) (*userdeptdto.UserDepartmentResponseDTO, error) {
	tx, err := ser.UserDeptStore.BeginTx(ctx)

	if err != nil {
		return nil, fmt.Errorf("begian transaction: %w", err)
	}

	defer tx.Rollback()

	// Validate user

	if err := ser.UserDeptStore.ValidateActiveDepartmentStore(
		ctx,
		tx,
		claims.TenantID,
		req.DepartmentID,
	); err != nil {
		return nil, err
	}

	// Validate department

	if err := ser.UserDeptStore.ValidateActiveUserStore(
		ctx,
		tx,
		claims.TenantID,
		req.UserID,
	); err != nil {
		return nil, err
	}

	// create assigment

	result, err := ser.UserDeptStore.CreateUserDeptStoreTx(
		ctx,
		tx, req.UserID,
		claims.TenantID,
		req.DepartmentID,
	)
	if err != nil {
		return nil, err
	}

	// Commit transation

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transation %w", err)
	}

	return result, nil
}
