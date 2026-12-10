package users

import (
	"context"
	"database/sql"

	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

type UserDeptProvider interface {
	CreateUserDeptStoreTx(
		ctx context.Context,
		tx *sql.Tx,
		tenantID int64,
		actorID int64,
		req userdeptdto.CreateUserDeptDTO,
	) (*userdeptdto.UserDeptResponseDTO, error)
}
