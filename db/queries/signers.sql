-- name: AddSigner :execrows
INSERT INTO signers (document_id, email, position)
SELECT sqlc.arg(document_id)::bigint, sqlc.arg(email)::text, COALESCE(MAX(position), 0) + 1
FROM signers WHERE document_id = sqlc.arg(document_id)::bigint
ON CONFLICT (document_id, email) DO NOTHING;

-- name: ListSigners :many
SELECT email, signed_name, signed_at, signature FROM signers WHERE document_id = $1 ORDER BY position;

-- name: NextSigner :one
SELECT id, email, token_hash FROM signers
WHERE document_id = $1 AND signed_at IS NULL ORDER BY position LIMIT 1;

-- name: SetToken :exec
UPDATE signers SET token_hash = sqlc.arg(token_hash)::text, token_expires_at = now() + interval '14 days'
WHERE id = sqlc.arg(id)::bigint;

-- name: GetByToken :one
SELECT d.id AS document_id, d.title, d.storage_key, d.sha256, s.email, (s.signed_at IS NOT NULL)::boolean AS signed
FROM signers s JOIN documents d ON d.id = s.document_id
WHERE s.token_hash = sqlc.arg(token_hash)::text AND s.token_hash <> '' AND s.token_expires_at > now();

-- The order rule is inside the UPDATE, so no request can get around it.
-- name: Sign :execrows
UPDATE signers AS s SET signed_at = now(), signed_name = sqlc.arg(signed_name)::text,
  signature = sqlc.arg(signature)::text
WHERE s.token_hash = sqlc.arg(token_hash)::text AND s.token_hash <> ''
  AND s.token_expires_at > now() AND s.signed_at IS NULL
  AND NOT EXISTS (SELECT 1 FROM signers p
                  WHERE p.document_id = s.document_id AND p.position < s.position AND p.signed_at IS NULL);
