package userdeptservice

import (
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

func hasUpdatedFields(req userdeptdto.UpdateUserDeptDTO) bool {

	return req.CreatePerm != nil ||
		req.ReadPerm != nil ||
		req.UpdatePerm != nil ||
		req.DeletePerm != nil ||
		req.View != nil ||
		req.TempUpdatePermission != nil ||
		req.SuperPermission != nil
}
