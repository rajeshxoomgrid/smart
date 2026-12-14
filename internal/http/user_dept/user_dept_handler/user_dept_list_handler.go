package userdepthandler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/rajeshbond/smart/internal/auth"
	"github.com/rajeshbond/smart/internal/common/response"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

func (h *UserDeptHandler) ListCreateUserHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 1. Authentication
	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	//2. Validate

	role := claims.Role

	fmt.Println("==============================================================")
	fmt.Println(claims.Role)
	fmt.Println("==============================================================")

	if !auth.IsTenatAdminRole(role) {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		fmt.Println("==============================================================")
		return
	}

	// 2. Read query parameters
	var req userdeptdto.UserDeptListDTO

	if value := r.URL.Query().Get("user_id"); value != "" {

		userID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || userID <= 0 {
			response.Error(w, http.StatusBadRequest, "Invalid user ID")
			return
		}

		req.UserID = &userID
	}

	if value := r.URL.Query().Get("department_id"); value != "" {

		departmentID, err := strconv.ParseInt(value, 10, 64)
		if err != nil || departmentID <= 0 {
			response.Error(w, http.StatusBadRequest, "Invalid department ID")
			return
		}

		req.DepartmentID = &departmentID
	}

	if value := r.URL.Query().Get("limit"); value != "" {

		limit, err := strconv.Atoi(value)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid limit")
			return
		}

		req.Limit = limit
	}

	if value := r.URL.Query().Get("offset"); value != "" {

		offset, err := strconv.Atoi(value)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid offset")
			return
		}

		req.Offset = offset
	}

	// 3. Service call
	result, err := h.UserDeptService.List(
		ctx,
		claims.TenantID,
		req,
	)

	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// 4. Success response
	response.JSON(w, http.StatusOK, result)

}
