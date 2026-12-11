-- name: CreateDocument :one
INSERT INTO documents (owner_id, title, storage_key, sha256)
VALUES ($1, $2, $3, $4) RETURNING id;

-- name: ListDocuments :many
SELECT id, title, created_at FROM documents WHERE owner_id = $1 ORDER BY id DESC;

-- name: GetDocument :one
SELECT id, title, storage_key, sha256 FROM documents WHERE id = $1 AND owner_id = $2;

-- name: ListEvents :many
SELECT action, actor, at FROM events WHERE document_id = $1 ORDER BY id;
