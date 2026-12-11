package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	migrations "signflow/db"
	"signflow/internal/db"
	"signflow/internal/email"
	"signflow/internal/handlers"
	"signflow/internal/session"
	"signflow/internal/storage"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	pool, err := pgxpool.New(context.Background(), env("DATABASE_URL", ""))
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	goose.SetBaseFS(migrations.Migrations)
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatal(err)
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	if err := goose.Up(sqlDB, "migrations"); err != nil {
		log.Fatal(err)
	}

	dir := env("UPLOAD_DIR", "uploads")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		log.Fatal(err)
	}
	var mail email.Sender = email.Log{}
	if addr := os.Getenv("SMTP_ADDR"); addr != "" {
		mail = email.SMTP{Addr: addr, User: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASSWORD"), From: os.Getenv("SMTP_FROM")}
	}
	q := db.New(pool)
	app := &handlers.App{
		Q:        q,
		Sessions: &session.Manager{Q: q, Secure: env("COOKIE_SECURE", "") == "1"},
		Files:    storage.Disk{Dir: dir},
		Mail:     mail,
		BaseURL:  env("BASE_URL", "http://localhost:8080"),
	}
	// Railway passes the port in PORT.
	server := &http.Server{Addr: ":" + env("PORT", "8080"), Handler: app.Router(), ReadTimeout: 30 * time.Second}
	log.Print("listening on ", server.Addr)
	log.Fatal(server.ListenAndServe())
}
