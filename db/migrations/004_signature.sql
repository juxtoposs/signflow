-- +goose Up
ALTER TABLE signers ADD COLUMN signature TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE signers DROP COLUMN signature;
