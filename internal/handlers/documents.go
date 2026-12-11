package handlers

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"signflow/internal/auth"
	"signflow/internal/db"
	"signflow/internal/session"
	"signflow/internal/web"
)

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, http.StatusOK, "")
}

func (a *App) list(w http.ResponseWriter, r *http.Request, status int, message string) {
	docs, err := a.Q.ListDocuments(r.Context(), session.From(r).UserID)
	if err != nil {
		fail(w, err)
		return
	}
	render(w, r, status, web.Index(page(r, message), docs))
}

func (a *App) upload(w http.ResponseWriter, r *http.Request) {
	title := strings.TrimSpace(r.PostFormValue("title"))
	file, _, err := r.FormFile("file")
	if err != nil || title == "" {
		a.list(w, r, http.StatusUnprocessableEntity, "Title and PDF file are required.")
		return
	}
	defer file.Close()
	magic := make([]byte, 5)
	if _, err := io.ReadFull(file, magic); err != nil || !bytes.Equal(magic, []byte("%PDF-")) {
		a.list(w, r, http.StatusUnprocessableEntity, "Only PDF files are accepted.")
		return
	}
	key, hash, err := a.Files.Save(io.MultiReader(bytes.NewReader(magic), file))
	if err != nil {
		fail(w, err)
		return
	}
	id, err := a.Q.CreateDocument(r.Context(), db.CreateDocumentParams{
		OwnerID: session.From(r).UserID, Title: title, StorageKey: key, Sha256: hash})
	if err != nil {
		fail(w, err)
		return
	}
	http.Redirect(w, r, "/documents/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// owned returns the document only to its owner.
func (a *App) owned(w http.ResponseWriter, r *http.Request) (db.GetDocumentRow, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return db.GetDocumentRow{}, false
	}
	doc, err := a.Q.GetDocument(r.Context(), db.GetDocumentParams{ID: id, OwnerID: session.From(r).UserID})
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
		return doc, false
	}
	if err != nil {
		fail(w, err)
		return doc, false
	}
	return doc, true
}

func (a *App) show(w http.ResponseWriter, r *http.Request) {
	doc, ok := a.owned(w, r)
	if !ok {
		return
	}
	signers, events, err := a.details(r, doc.ID)
	if err != nil {
		fail(w, err)
		return
	}
	render(w, r, http.StatusOK, web.Document(page(r, ""), doc, signers, events))
}

func (a *App) details(r *http.Request, id int64) ([]db.ListSignersRow, []db.ListEventsRow, error) {
	signers, err := a.Q.ListSigners(r.Context(), id)
	if err != nil {
		return nil, nil, err
	}
	events, err := a.Q.ListEvents(r.Context(), id)
	return signers, events, err
}

// panel answers HTMX with the updated block only.
func (a *App) panel(w http.ResponseWriter, r *http.Request, doc db.GetDocumentRow, message string) {
	signers, events, err := a.details(r, doc.ID)
	if err != nil {
		fail(w, err)
		return
	}
	p := page(r, message)
	if r.Header.Get("HX-Request") == "true" {
		render(w, r, http.StatusOK, web.Panel(p, doc, signers, events))
		return
	}
	render(w, r, http.StatusOK, web.Document(p, doc, signers, events))
}

// notify emails a link to the signer whose turn it is. Others get nothing yet.
func (a *App) notify(r *http.Request, documentID int64, again bool) error {
	next, err := a.Q.NextSigner(r.Context(), documentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || (next.TokenHash != "" && !again) {
		return err
	}
	token, hash := newToken()
	if err := a.Q.SetToken(r.Context(), db.SetTokenParams{ID: next.ID, TokenHash: hash}); err != nil {
		return err
	}
	return a.Mail.Send(next.Email, "Please sign a document", "Sign here: "+a.BaseURL+"/sign/"+token)
}

func (a *App) addSigner(w http.ResponseWriter, r *http.Request) {
	doc, ok := a.owned(w, r)
	if !ok {
		return
	}
	address, valid := auth.NormalEmail(r.PostFormValue("email"))
	if !valid {
		a.panel(w, r, doc, "Enter a valid email.")
		return
	}
	n, err := a.Q.AddSigner(r.Context(), db.AddSignerParams{DocumentID: doc.ID, Email: address})
	if err != nil {
		fail(w, err)
		return
	}
	message := ""
	if n == 0 {
		message = "This signer is already on the list."
	} else if err := a.notify(r, doc.ID, false); err != nil {
		message = "Signer added, but the email failed. Use resend."
	}
	a.panel(w, r, doc, message)
}

func (a *App) resend(w http.ResponseWriter, r *http.Request) {
	doc, ok := a.owned(w, r)
	if !ok {
		return
	}
	message := "Link sent to the current signer."
	if err := a.notify(r, doc.ID, true); err != nil {
		message = "The email failed."
	}
	a.panel(w, r, doc, message)
}

func (a *App) serve(w http.ResponseWriter, r *http.Request, title, key string) {
	f, err := a.Files.Open(key)
	if err != nil {
		fail(w, err)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": title + ".pdf"}))
	http.ServeContent(w, r, "", time.Time{}, f)
}

func (a *App) download(w http.ResponseWriter, r *http.Request) {
	if doc, ok := a.owned(w, r); ok {
		a.serve(w, r, doc.Title, doc.StorageKey)
	}
}
