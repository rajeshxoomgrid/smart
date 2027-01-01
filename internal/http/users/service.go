package users

/*
///////////////////////////////////////
// Index - Service Layer
///////////////////////////////////////
// 1. Create User
// 2. Login
// 3. Create Super User
// 4. Create Tenant User
// 5. Check Employee
// 6. Check Tenant
// 7. Verify Tenant User
// 8. Delete Tenant User




///////////////////////////////////////
*/
import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/rajeshbond/smart/cmd/service"
	"github.com/rajeshbond/smart/internal/auth"
	"github.com/rajeshbond/smart/internal/common/utils"
	userdeptdto "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_dto"
)

type Service struct {
	Store            *Store
	RoleProvider     RoleProvider
	TenantProvider   TenantProvider
	DeptProvider     DeptProvider
	UserDeptProvider UserDeptProvider
}

func NewService(store *Store, roleProvider RoleProvider, tenantProvider TenantProvider, deptProvide DeptProvider, userDeptProvider UserDeptProvider) *Service {
	return &Service{
		Store:            store,
		RoleProvider:     roleProvider,
		TenantProvider:   tenantProvider,
		DeptProvider:     deptProvide,
		UserDeptProvider: userDeptProvider,
	}
}

// New Function for Creare Tenant Admin with Tx

// 1.01

// func (ser *Service) CreateNewTenantAdmin(ctx context.Context, claims *auth.UserClaims, req UserCreateRequest)

// 1. Create User - Corrected
func (ser *Service) CreateTenantAdmin(ctx context.Context, claims *auth.UserClaims, req UserCreateRequest) (*UserResponse, error) {

	// Auth check (who can create the Tenant Admin)

	// 1. Validate request
	if err := utils.Validate.Struct(req); err != nil {
		return nil, fmt.Errorf("%w,%v", ErrInvalidRequest, err)
	}
	// 2. Validate employee_id format (extra safety if needed)
	if !strings.Contains(req.EmployeeID, "@") {
		return nil, ErrInvalidRequest
	}
	// 1. Validate request

	if err := utils.Validate.Struct(req); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidRequest, err)
	}

	// 2.Validate empolyee_id format (extra saftey of needed)

	if !strings.Contains(req.EmployeeID, "@") {
		return nil, ErrInvalidRequest
	}

	tenandCode, err := auth.Tcode(req.EmployeeID)
	// 3. check Tenant status

	employeeTenantID, err := ser.TenantProvider.GetTenantIDByCode(ctx, tenandCode)
	if err != nil {
		return nil, err
	}

	if req.TenantID != employeeTenantID {
		return nil, ErrTenantIDMismatched
	}

	isVerified, isActive, isDeleted, err := ser.TenantProvider.GetTenantStatus(ctx, tenandCode)
	if err != nil {
		return nil, err
	}

	if isDeleted {
		return nil, ErrTenantDeleted
	}

	if !isActive {
		return nil, ErrTenantInActive
	}
	if !isVerified {
		return nil, ErrTenantVerified
	}

	reqRole, err := ser.RoleProvider.GetRoleNameByID(ctx, req.RoleID)
	if err != nil {
		return nil, err
	}

	// if reqRole != "tenantadmin" && reqRole != "tenantowner" {
	// 	return nil, ErrOnlyTenantAdminCreate
	// }

	if !auth.IsTenatAdminRole(reqRole) {
		return nil, ErrOnlyTenantAdminCreate
	}

	// continue normal flow

	// Asining the Created and updated by to struct
	req.CreatedBy = &claims.UserID
	req.UpdatedBy = &claims.UserID

	// Check the role is Present in the DB

	// 4. check User already exsits (options but recommended)
	exists, err := ser.Store.IsEmployeeExist(ctx, req.EmployeeID, req.TenantID)

	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrUserAlreadyExistForThisTenant
	}

	// 5. Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	req.Password = hashedPassword

	// Call store
	user, err := ser.Store.CreateUser(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("create user failed: %w", err)
	}

	// 🔹 7. Map to response
	res := &UserResponse{
		ID:         user.ID,
		TenantID:   user.TenantID,
		RoleID:     user.RoleID,
		EmployeeID: user.EmployeeID,
		UserName:   user.UserName,
		Phone:      utils.SafeString(user.Phone),
		Email:      utils.SafeString(user.Email),
		IsVerified: user.IsVerified,
		IsActive:   user.IsActive,
		CreatedBy:  utils.SafeInt(user.CreatedBy),
		UpdatedBy:  utils.SafeInt(user.UpdatedBy),
		CreatedAt:  user.CreatedAt,
		UpdatedAt:  user.UpdatedAt,
	}

	return res, nil

}

// 2. Login - Corrected
func (ser *Service) LoginUser(ctx context.Context, req LoginRequest) (*LoginResponse, error) {

	// validate request
	if err := utils.Validate.Struct(req); err != nil {
		return nil, err
	}

	tcode, err := auth.Tcode(req.EmployeeID)
	if err != nil {
		return nil, err
	}

	tenantID, err := ser.TenantProvider.GetTenantIDByCode(ctx, tcode)
	if err != nil {
		return nil, err
	}

	// ✅ Check status
	found, isVerified, err := ser.Store.GetVerificationStatus(ctx, req.EmployeeID, tenantID)
	if err != nil {
		return nil, err
	}

	if !found {
		return nil, errors.New("user not found")
	}

	if !isVerified {
		return nil, errors.New("User Not Verified please contact Admin")
	}

	// fetch user data + password
	tokenPayload, hashedPassword, err := ser.Store.GetPasswordHashbyEmplopeeID(ctx, req.EmployeeID)
	if err != nil {
		return nil, err
	}

	// compare password
	if err := utils.CompareHash(hashedPassword, req.Password); err != nil {
		return nil, err
	}

	role, err := ser.RoleProvider.GetRoleNameByID(ctx, tokenPayload.RoleID)
	if err != nil {
		return nil, err
	}

	// prepare jwt payload
	payload := service.TokenPayload{
		TenantID: tokenPayload.TenantID,
		UserID:   tokenPayload.UserID,
		Username: tokenPayload.Username,
		RoleID:   tokenPayload.RoleID,
		Role:     role,
	}

	tokenString, err := service.GenerateToken(payload, req.EmployeeID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		// UserID: tokenPayload.UserID,
		Token: tokenString}, nil
}

// 3. Create Super User - Corrected

// Create Super Admin User inside an existing transaction.
func (s *Service) CreateSuperUserTx(ctx context.Context, tx *sql.Tx, tenantID int64, roleID int64, dto UserSuperRequest) (int64, error) {

	if tx == nil {
		return 0, fmt.Errorf("transaction is required")
	}

	if tenantID <= 0 {
		return 0, fmt.Errorf("invalid tenant ID")
	}

	if roleID <= 0 {
		return 0, fmt.Errorf("invalid role ID")
	}

	createdBy := int64(1)

	hashedPassword, err := utils.HashPassword(dto.Password)
	if err != nil {
		return 0, fmt.Errorf("hash password: %w", err)
	}

	req := UserCreateRequest{
		TenantID:   tenantID,
		RoleID:     roleID,
		EmployeeID: dto.EmployeeID,
		UserName:   dto.UserName,
		Phone:      dto.Phone,
		Email:      dto.Email,
		Password:   hashedPassword,
		CreatedBy:  &createdBy,
		UpdatedBy:  &createdBy,
	}

	return s.Store.CreateSuperAdminTx(ctx, tx, req)
}

// 4. Create Tenant User
func (s *Service) CreateTenantUser(ctx context.Context, claims *auth.UserClaims, req *CreateTenantUserRequest) (*CreateUserResponse, error) {

	fmt.Println("User data----->", req)
	// Basic validation
	if strings.TrimSpace(req.EmployeeID) == "" {
		return nil, ErrEmployeeIDReqyured
	}

	// Authorization

	if err := auth.ValidateTenantAccess(
		claims.Role,
		claims.EmployeeID,
		req.EmployeeID,
	); err != nil {
		return nil, err
	}

	reqRole, err := s.RoleProvider.GetRoleNameByID(ctx, req.RoleID)

	if err != nil {
		return nil, err
	}

	fmt.Println("role check", reqRole)

	err = auth.TenantRoleCheck(reqRole)

	if err != nil {
		return nil, err
	}

	// Duplicate check

	exists, err := s.Store.IsEmployeeExist(ctx, req.EmployeeID, claims.TenantID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrUserAlreadyExistForThisTenant
	}

	// Create user

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	req.Password = hashedPassword

	req.CreatedBy = &claims.UserID
	req.UpdatedBy = &claims.UserID

	user, err := s.Store.CreateTenantUser(ctx, req, claims.TenantID)

	if err != nil {
		return nil, err
	}

	return user, nil

}

// 5. Check Employee
func (s *Service) CheckEmployeeExist(ctx context.Context, employeeID string, tenantID int64) error {
	// Basic Validation
	if strings.TrimSpace(employeeID) == "" {
		return ErrEmployeeIDRequired
	}

	// call Store

	exists, err := s.Store.IsEmployeeExist(ctx, employeeID, tenantID)
	if err != nil {
		return err
	}
	if exists {
		return ErrUserAlreadyExists
	}

	return nil

}

// 6. Check Tenant
func (ser *Service) CheckTenantExist(ctx context.Context, tenantCode string) error {
	exists, err := ser.Store.IsTenantExist(ctx, tenantCode)
	if err != nil {
		return err
	}

	if exists {
		return ErrAlreadyTenantPresent
	}

	return nil

}

// 7. Verify Tenant User
func (s *Service) VerifyTenantUser(ctx context.Context, claims *auth.UserClaims, employeeID string, tenantID int64) error {

	fmt.Println("Claims Role ", claims.Role)
	user, err := s.Store.GetUserbyEmploeeID(ctx, employeeID, tenantID)
	if err != nil {
		return err
	}
	// userRole, err := s.RoleProvider.GetRoleNameByID(ctx, user.RoleID)

	fmt.Println("===============================================================")
	fmt.Println("Service--------------------------")
	fmt.Println("===============================================================")

	if user.IsDeleted {
		return ErrUserDeleted
	}

	if user.IsVerified {
		return errors.New("user already verified")
	}

	// ✅ Auth check
	// if err := auth.ValidateTenantAccess(
	// 	claims.Role,
	// 	claims.EmployeeID,
	// 	employeeID,
	// ); err != nil {
	// 	return err
	// }

	// ✅ Basic validation

	if auth.IsTenatAdminRole(claims.Role) {
		updated, err := s.Store.VerifyTenantUser(ctx, employeeID, tenantID, claims.UserID)
		if err != nil {
			return err
		}

		if !updated {
			return errors.New("verification failed")
		}

		return nil

	}

	return ErrUnauthorized
	// return nil
}

// 8. Delete Tenant User
func (ser *Service) DeleteTenantUser(ctx context.Context, claims *auth.UserClaims, employeeID string, tenantID int64) error {

	// ✅ Basic validation
	if employeeID == "" {
		return errors.New("employee_id is required")
	}

	if tenantID == 0 {
		return errors.New("tenant_id is required")
	}

	user, err := ser.Store.GetUserbyEmploeeID(ctx, employeeID, tenantID)
	if err != nil {
		return err
	}
	userRole, err := ser.RoleProvider.GetRoleNameByID(ctx, user.RoleID)

	if err != nil {
		return err
	}

	if user.IsDeleted {
		return ErrUserDeleted
	}

	// ✅ Auth check
	if err := auth.ValidateTenantAccess(
		claims.Role,
		claims.EmployeeID,
		employeeID,
	); err != nil {
		return err
	}

	// ✅ Basic validation

	if (claims.Role == "superadmin" || claims.Role == "admin") && (userRole == "tenantadmin") {

		deleted, err := ser.Store.DeleteTenantUser(ctx, employeeID, tenantID, claims.UserID)
		if err != nil {
			return err
		}

		if !deleted {
			return errors.New("failed to delete user")
		}

		return nil
	}

	if claims.Role == "tenantadmin" {

		if claims.TenantID != user.TenantID {
			return ErrTenantIDMismatched
		}

		deleted, err := ser.Store.DeleteTenantUser(ctx, employeeID, tenantID, claims.UserID)
		if err != nil {
			return err
		}

		if !deleted {
			return errors.New("failed to delete user")
		}

		return nil
	}

	return ErrUnauthorized

}

// 9. Get UnVerified Tenant User
func (ser *Service) GetUnVerifiedTenantUser(ctx context.Context, claims *auth.UserClaims) ([]User, error) {

	if claims.TenantID == 0 {
		return nil, errors.New("tenant_id is required")
	}

	return ser.Store.GetUnVerifiedUsersByTenantID(ctx, claims.TenantID)

}

// Get All Tenant Users
func (ser *Service) GetAllTenantUsers(ctx context.Context, claims *auth.UserClaims) ([]User, error) {

	if claims.TenantID == 0 {
		return nil, errors.New("tenant_id is required")
	}

	return ser.Store.GetUsersByTenantID(ctx, claims.TenantID)
}

func (ser *Service) GetUserByEmployeeID(ctx context.Context, employeeID string, tenantID int64) (*UserResponse, error) {
	if employeeID == "" {
		return nil, errors.New("employee_id is required")
	}

	if tenantID == 0 {
		return nil, errors.New("tenant_id is required")

	}

	user, err := ser.Store.GetUserbyEmploeeID(ctx, employeeID, tenantID)
	if err != nil {
		return nil, err
	}

	return &UserResponse{
		ID:         user.ID,
		EmployeeID: user.EmployeeID,
		TenantID:   user.TenantID,
		RoleID:     user.RoleID,
	}, nil
}

// ResetPassword

func (ser *Service) ResetPassword(ctx context.Context, req ResetPasswordRequest, claims *auth.UserClaims) (*ResetPasswordResponse, error) {

	// validate request

	if err := utils.Validate.Struct(req); err != nil {
		return nil, err
	}

	// get hashed password

	_, currentHassedPassword, err := ser.Store.GetPasswordHashbyEmplopeeID(ctx, claims.EmployeeID)
	if err != nil {
		return nil, err
	}
	// Compare old password
	if err := utils.CompareHash(currentHassedPassword, req.OldPassword); err != nil {
		return nil, errors.New("old password is incorrect")
	}

	// Check new password
	if req.OldPassword == req.NewPassword {
		return nil, errors.New("new password must be different from old password")
	}

	// Hash new password
	newHashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return nil, err
	}

	// Update password
	err = ser.Store.UpdatePassword(
		ctx,
		claims.EmployeeID,
		claims.TenantID,
		newHashedPassword,
	)
	if err != nil {
		return nil, err
	}

	return &ResetPasswordResponse{
		Message: "password reset successfully",
	}, nil

}

// ============================================================
// CREATE TENANT USER WITH DEPARTMENT PERMISSIONS
// ============================================================

func (s *Service) CreateTenantUserServiceTx(ctx context.Context, claims *auth.UserClaims, req *NewUserCreationRequest) (*NewUserResponse, error) {
	// ------------------------------------------------
	// 1. Basic validation
	// ------------------------------------------------

	if claims == nil {
		return nil, errors.New("unauthorized user")
	}

	if req == nil {
		return nil, errors.New("invalid request")
	}

	if strings.TrimSpace(req.User.EmployeeID) == "" {
		return nil, ErrEmployeeIDReqyured
	}

	if strings.TrimSpace(req.User.UserName) == "" {
		return nil, errors.New("user name is required")
	}

	if strings.TrimSpace(req.User.Password) == "" {
		return nil, errors.New("password is required")
	}

	if req.User.RoleID <= 0 {
		return nil, errors.New("invalid role ID")
	}

	if req.UserDept.DepartmentID <= 0 {
		return nil, errors.New("department ID is required")
	}

	exists, err := s.Store.IsEmployeeExist(
		ctx,
		req.User.EmployeeID,
		claims.TenantID,
	)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrUserAlreadyExistForThisTenant
	}

	// ------------------------------------------------
	// 2. Password hashing
	// ------------------------------------------------

	hashedPassword, err := utils.HashPassword(req.User.Password)
	if err != nil {
		return nil, err
	}

	// Never store the original password.
	req.User.Password = hashedPassword

	// ------------------------------------------------
	// 3. Set tenant and audit information from claims
	// ------------------------------------------------

	actorID := claims.UserID

	// req.User.TenantID = claims.TenantID
	req.User.CreatedBy = &actorID
	req.User.UpdatedBy = &actorID

	// ------------------------------------------------
	// 4. Begin transaction
	// ------------------------------------------------

	tx, err := s.Store.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback()

	// ------------------------------------------------
	// 5. Convert UserCreateRequest into User
	// ------------------------------------------------

	user := User{
		TenantID:   claims.TenantID,
		RoleID:     req.User.RoleID,
		EmployeeID: req.User.EmployeeID,
		UserName:   req.User.UserName,
		Phone:      req.User.Phone,
		Email:      req.User.Email,
		Password:   hashedPassword,
		CreatedBy:  &actorID,
		UpdatedBy:  &actorID,
	}

	userResponse, err := s.Store.CreateTenantUserStoreTx(
		ctx,
		tx,
		user,
		claims.TenantID,
		claims.UserID,
	)
	if err != nil {
		return nil, err
	}

	// ------------------------------------------------
	// 6. Assign generated user ID
	// ------------------------------------------------

	req.UserDept.UserID = userResponse.ID

	userDeptRequest := userdeptdto.CreateUserDeptDTO{
		UserID:               userResponse.ID,
		DepartmentID:         req.UserDept.DepartmentID,
		CreatePerm:           req.UserDept.CreatePerm,
		ReadPerm:             req.UserDept.ReadPerm,
		UpdatePerm:           req.UserDept.UpdatePerm,
		DeletePerm:           req.UserDept.DeletePerm,
		View:                 req.UserDept.View,
		TempUpdatePermission: req.UserDept.TempUpdatePermission,
		SuperPermission:      req.UserDept.SuperPermission,
	}

	userDeptResponse, err := s.UserDeptProvider.CreateUserDeptStoreTx(ctx, tx, claims.TenantID, claims.UserID, userDeptRequest)

	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	// ------------------------------------------------
	// 7. Return combined response
	// ------------------------------------------------

	return &NewUserResponse{
		User:             *userResponse,
		UserDeptResponse: *userDeptResponse,
	}, nil

}

func (s *Service) GetOnlyUserDetails(
	ctx context.Context,
	claims *auth.UserClaims,
) (*OnlyUserDetailResponse, error) {

	// 1. Validate JWT claims
	if claims == nil {
		return nil, errors.New("unauthorized user")
	}

	if claims.UserID <= 0 {
		return nil, errors.New("invalid user ID")
	}

	if claims.TenantID <= 0 {
		return nil, errors.New("invalid tenant ID")
	}

	fmt.Println("========== GET ONLY USER DETAILS ==========")
	fmt.Printf(
		"Claims UserID: %d, TenantID: %d\n",
		claims.UserID,
		claims.TenantID,
	)

	// 2. Fetch user details
	user, err := s.Store.GetUserDetailByID(ctx, claims.UserID)
	if err != nil {
		fmt.Printf("USER LOOKUP ERROR: %+v\n", err)
		return nil, fmt.Errorf("failed to fetch user details: %w", err)
	}

	if user == nil {
		fmt.Println("USER LOOKUP: User not found")
		return nil, errors.New("user not found")
	}

	fmt.Printf("STEP 1 SUCCESS - USER: %+v\n", user)

	// 3. Fetch user department
	userDept, err := s.UserDeptProvider.GetByIDStore(
		ctx,
		claims.TenantID,
		claims.UserID,
	)

	fmt.Println("=================================User Department=============================================")
	fmt.Println(userDept)
	fmt.Println("=============================================================================================")
	if err != nil {
		fmt.Printf("USER DEPARTMENT LOOKUP ERROR: %+v\n", err)
		return nil, fmt.Errorf("failed to fetch user department: %w", err)
	}

	if userDept == nil {
		fmt.Println("USER DEPARTMENT: Record not found")
		return nil, errors.New("user department not found")
	}

	fmt.Printf("STEP 2 SUCCESS - USER DEPARTMENT: %+v\n", userDept)

	// Validate department ID
	if userDept.DepartmentID <= 0 {
		return nil, errors.New("invalid department ID")
	}

	// 4. Fetch department details
	dept, err := s.DeptProvider.GetDeptByIDService(
		ctx,
		userDept.DepartmentID,
	)
	if err != nil {
		fmt.Printf("DEPARTMENT LOOKUP ERROR: %+v\n", err)
		return nil, fmt.Errorf("failed to fetch department details: %w", err)
	}

	if dept == nil {
		fmt.Println("DEPARTMENT: Record not found")
		return nil, errors.New("department not found")
	}

	fmt.Printf("STEP 3 SUCCESS - DEPARTMENT: %+v\n", dept)

	// 5. Prepare user response
	resp := &CreateUserResponse{
		ID:         user.ID,
		TenantID:   user.TenantID,
		RoleID:     user.RoleID,
		EmployeeID: user.EmployeeID,
		UserName:   user.UserName,
		Phone:      user.Phone,
		Email:      user.Email,
		IsVerified: user.IsVerified,
		IsActive:   user.IsActive,
		DeptID:     user.DeptID,
		IsDeleted:  user.IsDeleted,
		DeletedBy:  user.DeletedBy,
		CreatedBy:  user.CreatedBy,
		UpdatedBy:  user.UpdatedBy,
	}

	// 6. Final response
	response := &OnlyUserDetailResponse{
		User:       *resp,
		Role:       claims.Role,
		Department: dept.Department,
	}

	fmt.Println("STEP 4 SUCCESS - RESPONSE PREPARED")
	fmt.Println("==========================================")

	return response, nil
}
