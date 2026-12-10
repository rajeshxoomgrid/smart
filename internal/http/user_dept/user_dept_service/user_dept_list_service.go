package userdeptservice

import (
	"context"
	"errors"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// LIST
// ============================================================

func (s *UserDeptService) List(
	ctx context.Context,
	tenantID int64,
	req userdeptdto.UserDeptListDTO,
) ([]userdeptdto.UserDeptResponseDTO, error) {

	if tenantID <= 0 {
		return nil, errors.New("invalid tenant ID")
	}

	if req.UserID != nil && *req.UserID <= 0 {
		return nil, errors.New("invalid user ID")
	}

	if req.DepartmentID != nil && *req.DepartmentID <= 0 {
		return nil, errors.New("invalid department ID")
	}

	if req.Limit <= 0 || req.Limit > 100 {
		req.Limit = 20
	}

	if req.Offset < 0 {
		req.Offset = 0
	}

	return s.UserDeptStore.List(
		ctx,
		tenantID,
		req,
	)
}
