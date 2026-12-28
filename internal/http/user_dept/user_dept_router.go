package userdept

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rajeshbond/smart/cmd/service"
	"github.com/rajeshbond/smart/internal/auth"
)

func (m *UserDeptModule) Router() chi.Router {

	r := chi.NewRouter()

	// Initialize JWT authentication
	tokenAuth := service.GetTokenAuth()

	// =========================================
	// PUBLIC ROUTES
	// =========================================

	r.Get("/test1", func(w http.ResponseWriter, req *http.Request) {
		log.Println("========== USER DEPT TEST HIT ==========")

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("User dept route Ok"))
	})

	// =========================================
	// PRIVATE / PROTECTED ROUTES
	// =========================================

	r.Group(func(r chi.Router) {

		// Authentication middleware
		r.Use(auth.Verifier(tokenAuth))
		r.Use(auth.Authenticator(tokenAuth))
		r.Use(auth.UserContextInjector)

		// CREATE USER DEPARTMENT
		r.Post(
			"/createdept",
			m.UserDeptHandler.CreateUserDeptHandler,
		)

		// LIST USER DEPARTMENTS
		r.Get(
			"/list",
			m.UserDeptHandler.ListCreateUserHandler,
		)

		// GET USER DEPARTMENT BY ID
		r.Get(
			"/detail/{id}",
			m.UserDeptHandler.GetByIDUserDeptHandler,
		)

		// UPDATE USER DEPARTMENT
		r.Put(
			"/{id}",
			m.UserDeptHandler.UpdateUserDeptHandler,
		)

		// DELETE USER DEPARTMENT
		r.Delete(
			"/{id}",
			m.UserDeptHandler.DeleteUserDeptHandler,
		)
	})

	// =========================================
	// ROUTE DEBUGGING
	// =========================================

	if err := chi.Walk(r, func(
		method string,
		route string,
		handler http.Handler,
		middlewares ...func(http.Handler) http.Handler,
	) error {

		log.Printf(
			"USER DEPT ROUTE: %-6s %s",
			method,
			route,
		)

		return nil
	}); err != nil {

		log.Printf("USER DEPT ROUTE ERROR: %v", err)
	}

	return r
}
