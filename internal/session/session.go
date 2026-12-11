// Package session keeps server-side sessions and checks CSRF tokens.
package session

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"

	"signflow/internal/auth"
	"signflow/internal/db"
)

type Session struct {
	UserID int64
	Email  string
	CSRF   string
}

type Manager struct {
	Q      *db.Queries
	Secure bool
}

type key struct{}

func From(r *http.Request) Session {
	s, _ := r.Context().Value(key{}).(Session)
	return s
}

// Start replaces the current session. Use userID 0 for a visitor.
func (m *Manager) Start(w http.ResponseWriter, r *http.Request, userID int64) (Session, error) {
	if err := m.End(r); err != nil {
		return Session{}, err
	}
	token, s := rand.Text(), Session{UserID: userID, CSRF: rand.Text()}
	err := m.Q.CreateSession(r.Context(), db.CreateSessionParams{TokenHash: auth.HashToken(token), UserID: userID, CsrfToken: s.CSRF})
	if err != nil {
		return Session{}, err
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: token, Path: "/", MaxAge: 7 * 24 * 3600,
		HttpOnly: true, Secure: m.Secure, SameSite: http.SameSiteLaxMode})
	return s, nil
}

func (m *Manager) End(r *http.Request) error {
	c, err := r.Cookie("session")
	if err != nil {
		return nil
	}
	return m.Q.DeleteSession(r.Context(), auth.HashToken(c.Value))
}

// Middleware loads the session and rejects any POST without the right CSRF token.
func (m *Manager) Middleware(maxBody int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var s Session
			found := false
			if c, err := r.Cookie("session"); err == nil {
				row, err := m.Q.GetSession(r.Context(), auth.HashToken(c.Value))
				if err == nil {
					s, found = Session{row.UserID, row.Email, row.CsrfToken}, true
				} else if !errors.Is(err, pgx.ErrNoRows) {
					http.Error(w, "internal server error", http.StatusInternalServerError)
					return
				}
			}
			if r.Method == http.MethodPost {
				r.Body = http.MaxBytesReader(w, r.Body, maxBody)
				if !found || subtle.ConstantTimeCompare([]byte(r.FormValue("csrf")), []byte(s.CSRF)) != 1 {
					http.Error(w, "invalid CSRF token or file too large", http.StatusForbidden)
					return
				}
			} else if !found {
				var err error
				if s, err = m.Start(w, r, 0); err != nil {
					http.Error(w, "internal server error", http.StatusInternalServerError)
					return
				}
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, s)))
		})
	}
}

func RequireLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if From(r).UserID == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}
