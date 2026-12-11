// Package handlers holds the routes and request handlers.
package handlers

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"signflow/internal/db"
	"signflow/internal/email"
	"signflow/internal/session"
	"signflow/internal/storage"
	"signflow/internal/web"
)

const maxUpload = 10 << 20

type App struct {
	Q        *db.Queries
	Sessions *session.Manager
	Files    storage.Storage
	Mail     email.Sender
	BaseURL  string
}

func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	r.Group(func(r chi.Router) {
		r.Use(a.Sessions.Middleware(maxUpload))

		r.Get("/register", a.authPage)
		r.Post("/register", a.register)
		r.Get("/login", a.authPage)
		r.Post("/login", a.login)
		r.Post("/logout", a.logout)

		// Signing links work without an account. They are not logged: the URL is a secret.
		r.Get("/sign/{token}", a.signPage)
		r.Post("/sign/{token}", a.sign)
		r.Get("/sign/{token}/file", a.signFile)

		r.Group(func(r chi.Router) {
			r.Use(middleware.Logger, session.RequireLogin)
			r.Get("/", a.index)
			r.Post("/documents", a.upload)
			r.Get("/documents/{id}", a.show)
			r.Get("/documents/{id}/file", a.download)
			r.Post("/documents/{id}/signers", a.addSigner)
			r.Post("/documents/{id}/resend", a.resend)
		})
	})
	return r
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		log.Print(err)
	}
}

func page(r *http.Request, message string) web.Page {
	s := session.From(r)
	return web.Page{User: s.Email, CSRF: s.CSRF, Message: message}
}

func fail(w http.ResponseWriter, err error) {
	log.Print(err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
