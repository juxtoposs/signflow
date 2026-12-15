package handlers

import (
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"signflow/internal/auth"
	"signflow/internal/db"
	"signflow/internal/web"
)

func newToken() (token, hash string) {
	token = rand.Text()
	return token, auth.HashToken(token)
}

func (a *App) invitation(w http.ResponseWriter, r *http.Request) (db.GetByTokenRow, bool) {
	row, err := a.Q.GetByToken(r.Context(), auth.HashToken(chi.URLParam(r, "token")))
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "this link is invalid or expired", http.StatusNotFound)
		return row, false
	}
	if err != nil {
		fail(w, err)
		return row, false
	}
	return row, true
}

func (a *App) signPage(w http.ResponseWriter, r *http.Request) {
	if row, ok := a.invitation(w, r); ok {
		render(w, r, http.StatusOK, web.Sign(page(r, ""), chi.URLParam(r, "token"), row))
	}
}

func (a *App) sign(w http.ResponseWriter, r *http.Request) {
	row, ok := a.invitation(w, r)
	if !ok {
		return
	}
	token := chi.URLParam(r, "token")
	name := strings.TrimSpace(r.PostFormValue("name"))
	if name == "" {
		render(w, r, http.StatusUnprocessableEntity, web.Sign(page(r, "Type your full name."), token, row))
		return
	}
	signature := r.PostFormValue("signature")
	if !validSignature(signature) {
		render(w, r, http.StatusUnprocessableEntity, web.Sign(page(r, "The drawing could not be read. Clear it and try again."), token, row))
		return
	}
	n, err := a.Q.Sign(r.Context(), db.SignParams{TokenHash: auth.HashToken(token), SignedName: name, Signature: signature})
	if err != nil {
		fail(w, err)
		return
	}
	if n == 1 {
		if err := a.notify(r, row.DocumentID, false); err != nil {
			log.Print("notify next signer: ", err)
		}
	}
	http.Redirect(w, r, "/sign/"+token, http.StatusSeeOther)
}

func (a *App) signFile(w http.ResponseWriter, r *http.Request) {
	if row, ok := a.invitation(w, r); ok {
		a.serve(w, r, row.Title, row.StorageKey)
	}
}
