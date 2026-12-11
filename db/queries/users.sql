-- name: CreateUser :one
INSERT INTO users (email, password_hash) VALUES ($1, $2)
ON CONFLICT (email) DO NOTHING RETURNING id;

-- name: GetUserByEmail :one
SELECT id, password_hash FROM users WHERE email = $1;

-- name: CreateSession :exec
INSERT INTO sessions (token_hash, user_id, csrf_token, expires_at)
VALUES (sqlc.arg(token_hash)::text, NULLIF(sqlc.arg(user_id)::bigint, 0), sqlc.arg(csrf_token)::text, now() + interval '7 days');

-- name: GetSession :one
SELECT COALESCE(u.id, 0)::bigint AS user_id, COALESCE(u.email, '')::text AS email, s.csrf_token
FROM sessions s LEFT JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;
