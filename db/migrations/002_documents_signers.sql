-- +goose Up
CREATE TABLE documents (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id    BIGINT NOT NULL REFERENCES users(id),
    title       TEXT NOT NULL CHECK (title <> ''),
    storage_key TEXT NOT NULL,
    sha256      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Own feature: signers sign strictly in the order of position.
CREATE TABLE signers (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id      BIGINT NOT NULL REFERENCES documents(id),
    email            TEXT NOT NULL,
    position         INT  NOT NULL,
    token_hash       TEXT NOT NULL DEFAULT '',
    token_expires_at TIMESTAMPTZ,
    signed_name      TEXT NOT NULL DEFAULT '',
    signed_at        TIMESTAMPTZ,
    UNIQUE (document_id, email),
    UNIQUE (document_id, position)
);
CREATE UNIQUE INDEX signers_token ON signers (token_hash) WHERE token_hash <> '';

-- +goose Down
DROP TABLE signers;
DROP TABLE documents;
