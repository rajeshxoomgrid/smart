package users

/*
Handler Index
/////////////////////////////////
// 1. Create User
// 2. Login
// 3. Test Private route
// 4. Create Tenant User
// 5. Verify Tenant User
// 6. Delete Tenant User

*/

// Imports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/jwtauth/v5"
	"github.com/rajeshbond/smart/internal/auth"
	"github.com/rajeshbond/smart/internal/common/response"
)

// structs
type Handler struct {
	Service   *Service
	tokenAuth *jwtauth.JWTAuth
}

// Struct connstructor
func NewHandler(service *Service, tokenAuth *jwtauth.JWTAuth) *Handler {
	return &Handler{
		Service:   service,
		tokenAuth: tokenAuth,
	}
}

// 1. Create Tenant Admin
func (h *Handler) CreateTenantAdmin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	makeTenantAdmin := auth.IsSuper(claims.Role)

	// fmt.Println("makeTenantAdmin", makeTenantAdmin)

	if !makeTenantAdmin {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		fmt.Println("===============================================================================================================")
		return
	}

	var req UserCreateRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body ", http.StatusBadRequest)
		return
	}

	user, err := h.Service.CreateTenantAdmin(ctx, claims, req)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response.JSON(w, http.StatusCreated, user)

}

// 2. Login
func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {

	defer r.Body.Close()
	var req LoginRequest

	// decode request body

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body ", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	resp, err := h.Service.LoginUser(ctx, req)
	fmt.Println(resp)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response.JSON(w, http.StatusOK, resp)

}

// 3. Test Private route
func (h *Handler) Test1(w http.ResponseWriter, r *http.Request) {

	// Extract JWT claims from context
	claims, ok := auth.GetUserClaimsFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No JWT claims found in context")
		return
	}

	resp := map[string]interface{}{
		"user_id":     claims.UserID,
		"employee_id": claims.EmployeeID,
		"tenant_id":   claims.TenantID,
		"role_id":     claims.RoleID,
		"user_role":   claims.Role,
		"username":    claims.Username,
		"message":     "Private route working",
	}
	jsonData, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		log.Println("JSON marshal error:", err)
		return
	}

	// jsonData, err := json.Marshal(resp)
	// if err != nil {
	// 	log.Println("JSON marshal error:", err)
	// 	return
	// }

	log.Println(string(jsonData))

	// log.Println(resp)
	response.JSON(w, http.StatusOK, resp)
	// response.JSON(w, http.StatusOK, string(jsonData))
}

// 4. Create Tenant User (Users for Tenants)
func (h *Handler) CreateTenantUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()

	// Extrating claims (Only Here)
	claims, ok := auth.GetUserClaimsFromContext(ctx)

	if !auth.IsTenatAdminRole(claims.Role) {
		response.Error(w, http.StatusForbidden, "Permisson not allowed , only tenant Admin can perform operations...")
		return
	}
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// Parse Request
	var req CreateTenantUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.InvalidRequestBody)
		return
	}

	// if claims.TenantID != req.TenantID {
	// 	response.Error(w, http.StatusForbidden, "Not allowed for this tenant")
	// 	return
	// }

	// Call Service

	fmt.Println("Handler----->", req)
	//

	resp, err := h.Service.CreateTenantUser(ctx, claims, &req)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusCreated, resp)

}

// 5. Verify Tenant User
func (h *Handler) VerifyTenantUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()

	// Extraxt claims

	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	if !auth.IsTenatAdminRole(claims.Role) {
		response.Error(w, http.StatusForbidden, "Permisson not allowed , only tenant Admin can perform operations...")
		return
	}
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// Pasrse request
	var req VerifyTenantRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.ErrInvalidRequest)
		return
	}

	// call service

	err := h.Service.VerifyTenantUser(ctx, claims, req.EmployeeID, req.TenantID)

	// Better error handleing (optional but recommended)
	if err != nil {

		// 🔥 Better error handling (optional but recommended)
		switch err.Error() {
		case "user not found":
			response.JSON(w, http.StatusNotFound, err.Error())
		case "user already verified":
			response.JSON(w, http.StatusConflict, err.Error())
		default:
			response.JSON(w, http.StatusBadRequest, err.Error())
		}

		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"status": "user verified",

		"user": req.EmployeeID,
	})

}

// 6. Delete Tenant User
func (h *Handler) DeleteTenantUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Get params from URL

	employeeID := chi.URLParam(r, "employee_id")
	tenantIDStr := chi.URLParam(r, "tenant_id")

	// Validate tenant_id

	tenantID, err := strconv.ParseInt(tenantIDStr, 10, 64)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, map[string]interface{}{
			"error": "invalid tenant id",
		})
		return
	}

	// Get claims from conetxt

	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.JSON(w, http.StatusUnauthorized, map[string]interface{}{
			"error": "invalid tenant_id",
		})
		return
	}

	// call service

	err = h.Service.DeleteTenantUser(ctx, claims, employeeID, tenantID)

	if err != nil {

		switch err.Error() {
		case "employee_id is required", "tenant_id is required":
			response.JSON(w, http.StatusBadRequest, map[string]interface{}{
				"error": err.Error(),
			})
		case "user not found":
			response.JSON(w, http.StatusNotFound, map[string]interface{}{
				"error": err.Error(),
			})

		case "user already deleted":
			response.JSON(w, http.StatusConflict, map[string]interface{}{
				"error": err.Error(),
			})

		default:
			response.JSON(w, http.StatusInternalServerError, map[string]interface{}{
				"error": err.Error(),
			})

		}

		return

	}

	// ✅ Success
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "user deleted successfully",
	})

}

// Get Tenant All Unverified

func (h *Handler) GetUnVerifiedTenantUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// Extrating claims (Only Here)
	claims, ok := auth.GetUserClaimsFromContext(ctx)

	if !auth.IsTenatAdminRole(claims.Role) {
		response.Error(w, http.StatusForbidden, "Permisson not allowed , only tenant Admin can perform operations...")
		return
	}
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// Call Service
	resp, err := h.Service.GetUnVerifiedTenantUser(ctx, claims)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, resp)

}

// Get Tenant All Users

func (h *Handler) GetAllTenantUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// Extrating claims (Only Here)
	claims, ok := auth.GetUserClaimsFromContext(ctx)

	if !auth.IsTenatAdminRole(claims.Role) {
		response.Error(w, http.StatusForbidden, "Permisson not allowed , only tenant Admin can perform operations...")
		return
	}
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// Call Service
	resp, err := h.Service.GetAllTenantUsers(ctx, claims)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, resp)

}

// Reset the user Password

func (h *Handler) ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()

	var req ResetPasswordRequest

	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// Decode
	// decode request body
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	resp, err := h.Service.ResetPassword(ctx, req, claims)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response.JSON(w, http.StatusOK, resp)
}

func (h *Handler) CreateTenantUserHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	ctx := r.Context()
	defer r.Body.Close()

	// 1. Authentication
	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// 2. Authorization
	if !auth.IsTenatAdminRole(claims.Role) {
		response.Error(
			w,
			http.StatusForbidden,
			"Permission not allowed. Only Tenant Admin can create users.",
		)
		return
	}

	// 3. Content-Type check
	if r.Header.Get("Content-Type") != "application/json" {
		response.Error(w, http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		return
	}

	// 4. Decode request
	var req NewUserCreationRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.InvalidRequestBody)
		return
	}

	// 5. Debug (remove after testing)
	// fmt.Printf("USER: %+v\n", req.User)
	// fmt.Printf("USER DEPT: %+v\n", req.UserDept)
	// fmt.Printf("DEPARTMENT ID: %d\n", req.UserDept.DepartmentID)

	// 6. Validate department ID
	if req.UserDept.DepartmentID <= 0 {
		response.Error(w, http.StatusBadRequest, "department ID is required")
		return
	}

	// 7. Call service
	resp, err := h.Service.CreateTenantUserServiceTx(
		ctx,
		claims,
		&req,
	)

	if err != nil {
		response.JSON(w, http.StatusBadRequest, err.Error())
		return
	}

	// 8. Success
	response.JSON(w, http.StatusCreated, resp)
}

func (h *Handler) VerifyOnlyTenantUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	defer r.Body.Close()

	// Extraxt claims

	claims, ok := auth.GetUserClaimsFromContext(ctx)
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	if !auth.IsTenatAdminRole(claims.Role) {
		response.Error(w, http.StatusForbidden, "Permisson not allowed , only tenant Admin can perform operations...")
		return
	}
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.NotAuthorized)
		return
	}

	// Pasrse request
	var req VerifyOnlyTenantRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.JSON(w, http.StatusBadRequest, response.ErrInvalidRequest)
		return
	}

	// call service

	err := h.Service.VerifyTenantUser(ctx, claims, req.EmployeeID, claims.TenantID)

	// Better error handleing (optional but recommended)
	if err != nil {

		// 🔥 Better error handling (optional but recommended)
		switch err.Error() {
		case "user not found":
			response.JSON(w, http.StatusNotFound, err.Error())
		case "user already verified":
			response.JSON(w, http.StatusConflict, err.Error())
		default:
			response.JSON(w, http.StatusBadRequest, err.Error())
		}

		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"status": "user verified",

		"user": req.EmployeeID,
	})

}

func (h *Handler) GetOnlyUserDetails(
	w http.ResponseWriter,
	r *http.Request,
) {

	ctx := r.Context()

	// 1. Get authenticated claims
	claims, ok := auth.GetUserClaimsFromContext(ctx)

	if !ok || claims == nil {
		http.Error(
			w,
			"unauthorized user",
			http.StatusUnauthorized,
		)
		return
	}

	// 2. Call service
	user, err := h.Service.GetOnlyUserDetails(ctx, claims)

	if err != nil {
		fmt.Printf(
			"GetOnlyUserDetails SERVICE ERROR: %+v\n",
			err,
		)

		switch {
		case errors.Is(err, context.Canceled):
			http.Error(w, "request cancelled", http.StatusRequestTimeout)

		case err.Error() == "user not found",
			err.Error() == "user department not found",
			err.Error() == "department not found":
			http.Error(w, err.Error(), http.StatusNotFound)

		case err.Error() == "unauthorized user",
			err.Error() == "invalid user ID",
			err.Error() == "invalid tenant ID":
			http.Error(w, err.Error(), http.StatusUnauthorized)

		default:
			http.Error(
				w,
				"failed to fetch user details",
				http.StatusInternalServerError,
			)
		}

		return
	}

	// 3. Validate response
	if user == nil {
		http.Error(
			w,
			"user not found",
			http.StatusNotFound,
		)
		return
	}

	// 4. Return JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		fmt.Printf("JSON RESPONSE ERROR: %+v\n", err)
		return
	}
}
