package internalsetup

import (
	"database/sql"

	deptservice "github.com/rajeshbond/smart/internal/http/department_master/dept_service"
	deptstore "github.com/rajeshbond/smart/internal/http/department_master/dept_store"
	"github.com/rajeshbond/smart/internal/http/tenant"
	userdeptservice "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_service"
	userdeptstore "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_store"
	userrole "github.com/rajeshbond/smart/internal/http/user_role"
	"github.com/rajeshbond/smart/internal/http/users"
)

type Module struct {
	Service *Service
}

func NewModule(db *sql.DB) *Module {

	// ============================================================
	// 1. INITIALIZE STORES
	// ============================================================

	roleStore := userrole.NewStore(db)
	tenantStore := tenant.NewStore(db)
	deptStore := deptstore.NewDeptStore(db)
	userStore := users.NewStore(db)
	userDeptStore := userdeptstore.NewUserDeptStore(db)

	// ============================================================
	// 2. INITIALIZE SERVICES
	// ============================================================

	roleService := userrole.NewService(roleStore)
	tenantService := tenant.NewService(tenantStore)
	deptService := deptservice.NewDeptService(deptStore)

	userDeptService := userdeptservice.NewUserDeptServce(userDeptStore)

	// ============================================================
	// 3. INITIALIZE USER SERVICE
	// ============================================================

	userService := users.NewService(
		userStore,
		users.RoleProvider(roleService),
		tenantStore,
		deptStore,
		userDeptStore,
	)

	// ============================================================
	// 4. INITIALIZE INTERNAL SETUP SERVICE
	// ============================================================

	setupService := NewService(
		db,
		tenantService,
		deptService,
		roleService,
		userService,
		userDeptService,
	)

	return &Module{
		Service: setupService,
	}
}

// package internalsetup

// import (
// 	"database/sql"

// 	deptservice "github.com/rajeshbond/smart/internal/http/department_master/dept_service"
// 	deptstore "github.com/rajeshbond/smart/internal/http/department_master/dept_store"
// 	"github.com/rajeshbond/smart/internal/http/tenant"
// 	userdeptservice "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_service"
// 	userdeptstore "github.com/rajeshbond/smart/internal/http/user_dept/user_dept_store"
// 	userrole "github.com/rajeshbond/smart/internal/http/user_role"
// 	"github.com/rajeshbond/smart/internal/http/users"
// )

// type Module struct {
// 	Service *Service
// }

// func NewModule(db *sql.DB) *Module {

// 	// Initialize stores
// 	roleStore := userrole.NewStore(db)
// 	tenantStore := tenant.NewStore(db)
// 	deptStore := deptstore.NewDeptStore(db)
// 	userStore := users.NewStore(db)
// 	userDeptStore := userdeptstore.NewUserDeptStore(db)

// 	// Initialize services
// 	roleService := userrole.NewService(roleStore)
// 	tenantService := tenant.NewService(tenantStore)
// 	deptService := deptservice.NewDeptService(deptStore)
// 	userDeptService:=userdeptservice.NewUserDeptServce(userDeptStore)

// 	userService := users.NewService(
// 		userStore,
// 		users.RoleProvider(roleService),
// 		tenantStore,
// 		deptStore,
// 		userDeptStore,
// 	)

// 	// Initialize setup service
// 	setupService := NewService(
// 		db,
// 		tenantService,
// 		deptService,
// 		roleService,
// 		userService,
// 		userDeptService,
// 	)

// 	return &Module{
// 		Service: setupService,
// 	}
// }

// func NewModule(db *sql.DB) *Module {

// 	// Initialize stores
// 	roleStore := userrole.NewStore(db)
// 	tenantStore := tenant.NewStore(db)
// 	deptStore := deptstore.NewDeptStore(db)
// 	userStore := users.NewStore(db)

// 	// Initialize services
// 	roleService := userrole.NewService(roleStore)
// 	tenantService := tenant.NewService(tenantStore)
// 	deptService := deptservice.NewDeptService(deptStore)
// 	userService := users.NewService(userStore, users.RoleProvider(roleService), tenantStore, deptService)

// 	// Initialize setup service
// 	setupService := NewService(db, tenantService, roleService, userService)

// 	return &Module{
// 		Service: setupService,
// 	}
// }
