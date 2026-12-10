package userdeptservice

import (
	"context"
	"errors"
	"fmt"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// UPDATE
// ============================================================

func (s *UserDeptService) Update(
	ctx context.Context,
	tenantID int64,
	actorID int64,
	id int64,
	req userdeptdto.UpdateUserDeptDTO,
) (*userdeptdto.UserDeptResponseDTO, error) {

	if tenantID <= 0 || actorID <= 0 || id <= 0 {
		return nil, errors.New("invalid tenant, actor or ID")
	}

	if !hasUpdatedFields(req) {
		return nil, errors.ErrUnsupported
	}

	tx, err := s.UserDeptStore.BeginTx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	result, err := s.UserDeptStore.UpdateUserDept(
		ctx,
		tx,
		tenantID,
		actorID,
		id,
		req,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit transaction: %w", err)
	}

	return result, nil
}
