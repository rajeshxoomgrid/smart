package users

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rajeshbond/smart/internal/auth"
)

func (m *Module) Router() chi.Router {

	r := chi.NewRouter()
	r.Get("/user-test", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("User Test Ok"))
	})

	// Public routes
	// r.Post("/createuser", m.Handler.CreateTenantAdmin)
	r.Post("/loginuser", m.Handler.LoginUser)

	// Private routes

	r.Group(func(r chi.Router) {
		r.Use(auth.Verifier(m.tokenAuth))
		r.Use(auth.Authenticator(m.tokenAuth))
		r.Use(auth.UserContextInjector)

		r.Get("/test", m.Handler.Test1)
		r.Post("/createadmin", m.Handler.CreateTenantAdmin)
		r.Post("/createuser", m.Handler.CreateTenantUser)
		r.Post("/createuserdept", m.Handler.CreateTenantUserHandler)
		r.Post("/resetpass", m.Handler.ResetUserPassword)
		r.Patch("/verifyuser", m.Handler.VerifyTenantUser)
		r.Patch("/verifytenantuser", m.Handler.VerifyOnlyTenantUser)
		r.Delete("/deleteuser/{tenant_id}/user/{employee_id}", m.Handler.DeleteTenantUser)
		r.Get("/unverifieduser", m.Handler.GetUnVerifiedTenantUser)
		r.Get("/allusers", m.Handler.GetAllTenantUsers)
		r.Get("/onlyuser", m.Handler.GetOnlyUserDetails)

	})
	return r
}
