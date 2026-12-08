package userdeptservice

import (
	"context"
	"errors"
	"fmt"

	"github.com/rajeshbond/smart/internal/auth"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

func (s *UserDeptService) CreateUserDeptService(ctx context.Context, req userdeptdto.CreateUserDeptDTO, claim *auth.UserClaims) (*userdeptdto.UserDeptResponseDTO, error) {

	if claim.TenantID <= 0 || claim.UserID <= 0 {
		return nil, errors.New("Invalid tenant or creator ID")
	}

	if req.UserID <= 0 || req.DepartmentID <= 0 {
		return nil, errors.New("Invalid user or department ID")
	}

	tx, err := s.UserDeptStore.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("Begin tranaction:%w", err)
	}

	defer tx.Rollback()

	result, err := s.UserDeptStore.CreateUserDeptStoreTx(ctx, tx, claim.TenantID, claim.UserID, req)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("Commot transaction:%w", err)
	}

	return result, nil
}
