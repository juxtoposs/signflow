# SignFlow

## Локальный запуск
    docker compose up --build

http://localhost:8080. Ссылки для подписи без настроенной почты печатаются в логах приложения.

## Без Docker
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.27.0
    go install github.com/a-h/templ/cmd/templ@v0.3.857
    sqlc generate && templ generate && go mod tidy
    createdb signflow
    DATABASE_URL="postgres://USER:PASSWORD@localhost:5432/signflow" go run .

Миграции (goose) применяются сами при старте.

## Railway
1. Запушь репозиторий в GitHub, в Railway создай проект из него (соберёт по Dockerfile).
2. Добавь в проект PostgreSQL.
3. Переменные сервиса: `DATABASE_URL=${{Postgres.DATABASE_URL}}`, `COOKIE_SECURE=1`, `BASE_URL=https://твой-домен`.
4. Добавь Volume с путём `/data`, иначе файлы пропадут при новом деплое.
5. Сгенерируй домен, проверь `/health`.

Почта: `SMTP_ADDR`, `SMTP_USER`, `SMTP_PASSWORD`, `SMTP_FROM`. Проверь, разрешает ли твой тариф Railway исходящий SMTP.

## Где что (по неделям)
| Неделя | Где |
|---|---|
| 02 Chi | internal/handlers/router.go |
| 03 Templ | internal/web/ |
| 05–06 goose, sqlc | db/, internal/db/ |
| 07 bcrypt | internal/auth/ |
| 09–10 сессии, CSRF | internal/session/ |
| 11 загрузка | internal/storage/ |
| 12 HTMX | Panel в pages.templ |
| 13 ссылки и почта | handlers/signing.go, internal/email/ |
| 14 аудит | db/migrations/003_audit.sql |

Своя фича: очерёдность подписантов (db/queries/signers.sql, notify в handlers/documents.go).
