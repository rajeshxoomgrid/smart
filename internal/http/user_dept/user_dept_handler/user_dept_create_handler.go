package userdepthandler

import (
	"encoding/json"
	"net/http"

	"github.com/rajeshbond/smart/internal/auth"
	"github.com/rajeshbond/smart/internal/common/response"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// CREATE
// POST
// ============================================================

func (h *UserDeptHandler) CreateUserDeptHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 1.Authenication

	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	//2. Validate

	role := claims.Role

	if !auth.IsTenatAdminRole(role) {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// 3. Decode Json
	var req userdeptdto.CreateUserDeptDTO

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// 4. Service cal'

	result, err := h.UserDeptService.CreateUserDeptService(ctx, req, claims)

	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// 4. sucess response

	response.JSON(w, http.StatusCreated, result)

}
