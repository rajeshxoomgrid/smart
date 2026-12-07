package userdepartment

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/rajeshbond/smart/internal/auth"
)

func (m *UserDeptModule) Router() chi.Router {
	r := chi.NewRouter()
	r.Get("/test1", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("User Department route Test Ok"))
	})

	r.Group(func(r chi.Router) {
		r.Use(auth.Verifier(m.tokenAuth))
		r.Use(auth.Authenticator(m.tokenAuth))
		r.Use(auth.UserContextInjector)
		// r.Post("/createmold", m.Handler.BulkCreate)

	})

	return r
}
