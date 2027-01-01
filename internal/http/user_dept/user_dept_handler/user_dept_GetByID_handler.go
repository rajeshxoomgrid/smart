package userdepthandler

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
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
	//
	role := claims.Role

	if !auth.IsTenatAdminRole(role) {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// 2. Get ID from URL

	// idStr := chi.URLParam(r, "id")

	// fmt.Println("============Id from the url ===========================", idStr)

	// // Convert ID to int64
	// id, err := strconv.ParseInt(idStr, 10, 64)
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	fmt.Println("============Id from the url ===========================", id)

	if err != nil || id <= 0 {
		response.Error(
			w,
			http.StatusBadRequest,
			"invalid department id",
		)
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
