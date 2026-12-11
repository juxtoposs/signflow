package handlers

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"signflow/internal/auth"
	"signflow/internal/db"
	"signflow/internal/web"
)

func (a *App) authPage(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, web.Auth(page(r, ""), r.URL.Path == "/register"))
}

func (a *App) register(w http.ResponseWriter, r *http.Request) {
	address, ok := auth.NormalEmail(r.PostFormValue("email"))
	password := r.PostFormValue("password")
	// bcrypt accepts at most 72 bytes.
	if !ok || len(password) < 8 || len(password) > 72 {
		render(w, r, http.StatusUnprocessableEntity, web.Auth(page(r, "Enter a valid email and a password of 8 to 72 characters."), true))
		return
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		fail(w, err)
		return
	}
	id, err := a.Q.CreateUser(r.Context(), db.CreateUserParams{Email: address, PasswordHash: hash})
	if errors.Is(err, pgx.ErrNoRows) {
		render(w, r, http.StatusUnprocessableEntity, web.Auth(page(r, "This email is already registered."), true))
		return
	}
	if err != nil {
		fail(w, err)
		return
	}
	a.signIn(w, r, id)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	address, _ := auth.NormalEmail(r.PostFormValue("email"))
	u, err := a.Q.GetUserByEmail(r.Context(), address)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		fail(w, err)
		return
	}
	if err != nil || !auth.CheckPassword(u.PasswordHash, r.PostFormValue("password")) {
		render(w, r, http.StatusUnauthorized, web.Auth(page(r, "Wrong email or password."), false))
		return
	}
	a.signIn(w, r, u.ID)
}

func (a *App) signIn(w http.ResponseWriter, r *http.Request, id int64) {
	if _, err := a.Sessions.Start(w, r, id); err != nil {
		fail(w, err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	if err := a.Sessions.End(r); err != nil {
		fail(w, err)
		return
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
