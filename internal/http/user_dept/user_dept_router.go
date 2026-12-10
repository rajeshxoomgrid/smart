package userdept

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rajeshbond/smart/cmd/service"
	"github.com/rajeshbond/smart/internal/auth"
)

func (m *UserDeptModule) Router() chi.Router {
	r := chi.NewRouter()
	tokenAuth := service.GetTokenAuth()
	r.Get("/test1", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("User dept route Ok"))
	})
	// r.Post("/createtenant", m.Handler.CreateTenant)

	// private

	// Protected routes

	r.Group(func(r chi.Router) {
		r.Use(auth.Verifier(tokenAuth))
		r.Use(auth.Authenticator(tokenAuth))
		r.Use(auth.UserContextInjector)
		// Create User Tenant
		r.Post("/createdept", m.UserDeptHandler.CreateUserDeptHandler)
		r.Get("/list", m.UserDeptHandler.ListCreateUserHandler)
		r.Get("/{id}", m.UserDeptHandler.GetByIDUserDeptHandler)
		r.Put("/{id}", m.UserDeptHandler.UpdateUserDeptHandler)
		r.Delete("/{id}", m.UserDeptHandler.DeleteUserDeptHandler)

	})
	return r
}
