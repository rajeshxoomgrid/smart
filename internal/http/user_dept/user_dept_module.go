package userdept

import (
	"database/sql"

	"github.com/go-chi/jwtauth/v5"
	userdepthandler "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_handler"
	userdeptservice "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_service"
	userdeptstore "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_store"
)

type UserDeptModule struct {
	UserDeptStore   *userdeptstore.UserDeptStore
	UserDeptService *userdeptservice.UserDeptService
	UserDeptHandler *userdepthandler.UserDeptHandler
	tokenauth       *jwtauth.JWTAuth
}

func NewUserDeptModule(db *sql.DB, tokenAuth *jwtauth.JWTAuth) *UserDeptModule {
	userDeptStore := userdeptstore.NewUserDeptStore(db)
	userDeptService := userdeptservice.NewUserDeptServce(userDeptStore)
	userDeptHandler := userdepthandler.NewUserDeptHandler(userDeptService, tokenAuth)

	return &UserDeptModule{
		tokenauth:       tokenAuth,
		UserDeptStore:   userDeptStore,
		UserDeptService: userDeptService,
		UserDeptHandler: userDeptHandler,
	}
}
