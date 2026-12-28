package userdepthandler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/rajeshbond/smart/internal/auth"
	"github.com/rajeshbond/smart/internal/common/response"
)

// ============================================================
// GET USER DEPARTMENT BY ID
// ============================================================

func (h *UserDeptHandler) GetByIDUserDeptHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// 1. Authentication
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

	// 2. Get ID from URL
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	fmt.Println("=======================================", id)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "Invalid user department ID")
		return
	}

	// 3. Service call
	result, err := h.UserDeptService.GetByIDUserDeptService(
		ctx,
		claims.TenantID,
		id,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			response.Error(w, http.StatusNotFound, "User department not found")
			return
		}

		response.Error(w, http.StatusInternalServerError, "Unable to get user department")
		return
	}

	// 4. Success response
	response.JSON(w, http.StatusOK, result)
}
