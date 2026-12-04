package userdeptservice

import userdeptstore "github.com/rajeshbond/smart/internal/http/user_department/user_dept_store"

type UserDeptService struct {
	UserDeptStore *userdeptstore.UserDeptStore
}

func NewUserDeptService(userDeptStore *userdeptstore.UserDeptStore) *UserDeptService {
	return &UserDeptService{UserDeptStore: userDeptStore}
}
