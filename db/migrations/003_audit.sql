-- +goose Up
CREATE TABLE events (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    document_id BIGINT NOT NULL REFERENCES documents(id),
    action      TEXT NOT NULL,
    actor       TEXT NOT NULL,
    at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose StatementBegin
CREATE FUNCTION events_are_append_only() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit trail is append-only';
END $$;
-- +goose StatementEnd
CREATE TRIGGER events_no_change BEFORE UPDATE OR DELETE OR TRUNCATE ON events
    FOR EACH STATEMENT EXECUTE FUNCTION events_are_append_only();

-- Events are written by triggers, in the same transaction as the change.
-- +goose StatementBegin
CREATE FUNCTION log_document() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO events (document_id, action, actor)
    SELECT NEW.id, 'uploaded', email FROM users WHERE id = NEW.owner_id;
    RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER documents_log AFTER INSERT ON documents
    FOR EACH ROW EXECUTE FUNCTION log_document();

-- +goose StatementBegin
CREATE FUNCTION log_signer() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO events (document_id, action, actor) VALUES (NEW.document_id, 'signer added', NEW.email);
    ELSIF OLD.signed_at IS NULL AND NEW.signed_at IS NOT NULL THEN
        INSERT INTO events (document_id, action, actor) VALUES (NEW.document_id, 'signed', NEW.email);
    ELSIF NEW.token_hash <> OLD.token_hash THEN
        INSERT INTO events (document_id, action, actor) VALUES (NEW.document_id, 'link issued', NEW.email);
    END IF;
    RETURN NULL;
END $$;
-- +goose StatementEnd
CREATE TRIGGER signers_log AFTER INSERT OR UPDATE ON signers
    FOR EACH ROW EXECUTE FUNCTION log_signer();

-- +goose Down
DROP TRIGGER signers_log ON signers;
DROP TRIGGER documents_log ON documents;
DROP TABLE events;
DROP FUNCTION log_signer();
DROP FUNCTION log_document();
DROP FUNCTION events_are_append_only();
