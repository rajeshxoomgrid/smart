package userdeptservice

import (
	"context"
	"errors"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

func (s *UserDeptService) GetByIDUserDeptService(ctx context.Context, tenantID, id int64) (*userdeptdto.UserDeptResponseDTO, error) {
	if tenantID <= 0 || id <= 0 {
		return nil, errors.New("Invalid Tenant or ID")
	}

	return s.UserDeptStore.GetByIDStore(ctx, tenantID, id)
}
