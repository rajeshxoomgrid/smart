package userdepthandler

import (
	"github.com/go-chi/jwtauth/v5"
	userdeptservice "github.com/rajeshbond/smart/internal/http/user_department/user_dept_service"
)

type UserDeptHandler struct {
	UserDeptService *userdeptservice.UserDeptService
	tokenAuth       *jwtauth.JWTAuth
}

func NewUserDeptHandler(userDeptService *userdeptservice.UserDeptService, tokenauth *jwtauth.JWTAuth) *UserDeptHandler {
	return &UserDeptHandler{
		tokenAuth:       tokenauth,
		UserDeptService: userDeptService,
	}
}
