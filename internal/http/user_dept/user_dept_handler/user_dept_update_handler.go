package userdepthandler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/rajeshbond/smart/internal/auth"
	"github.com/rajeshbond/smart/internal/common/response"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

// ============================================================
// UPDATE USER DEPARTMENT PERMISSIONS
// ============================================================

func (h *UserDeptHandler) UpdateUserDeptHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 1. Authentication
	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	//2. Validate

	role := claims.Role

	if auth.IsTenatAdminRole(role) {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// 2. Get ID from URL
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "Invalid user department ID")
		return
	}

	// 3. Decode JSON
	var req userdeptdto.UpdateUserDeptDTO

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// 4. Service call
	result, err := h.UserDeptService.Update(
		ctx,
		claims.TenantID,
		claims.UserID,
		id,
		req,
	)

	if err != nil {

		// if err == userdeptservice.ErrNoPermissionFields {
		// 	response.Error(w, http.StatusBadRequest, err.Error())
		// 	return
		// }

		if err == sql.ErrNoRows {
			response.Error(w, http.StatusNotFound, "User department not found")
			return
		}

		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	// 5. Success response
	response.JSON(w, http.StatusOK, result)

}
