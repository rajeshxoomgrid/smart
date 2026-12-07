package userdepartment

import (
	"database/sql"

	"github.com/go-chi/jwtauth/v5"
	userdepthandler "github.com/rajeshbond/smart/internal/http/user_department/user_dept_handler"
	userdeptservice "github.com/rajeshbond/smart/internal/http/user_department/user_dept_service"
	userdeptstore "github.com/rajeshbond/smart/internal/http/user_department/user_dept_store"
)

type UserDeptModule struct {
	UserDeptStore   *userdeptstore.UserDeptStore
	UserDeptService *userdeptservice.UserDeptService
	UserDeptHandler *userdepthandler.UserDeptHandler
	tokenAuth       *jwtauth.JWTAuth
}

func NewUserDeptModule(
	db *sql.DB,
	tokenauth *jwtauth.JWTAuth,
) *UserDeptModule {

	userDeptStore := userdeptstore.NewUserDeptStore(db)

	userDeptService := userdeptservice.NewUserDeptService(
		userDeptStore,
	)

	userDeptHandler := userdepthandler.NewUserDeptHandler(
		userDeptService,
		tokenauth,
	)

	return &UserDeptModule{
		tokenAuth:       tokenauth,
		UserDeptStore:   userDeptStore,
		UserDeptService: userDeptService,
		UserDeptHandler: userDeptHandler,
	}
}
