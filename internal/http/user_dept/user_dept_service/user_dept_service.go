package userdeptservice

import userdeptstore "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_store"

type UserDeptService struct {
	UserDeptStore *userdeptstore.UserDeptStore
}

func NewUserDeptServce(userDeptStore *userdeptstore.UserDeptStore) *UserDeptService {
	return &UserDeptService{UserDeptStore: userDeptStore}
}
