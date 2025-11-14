BEGIN;

ALTER TABLE users DROP CONSTRAINT users_email_key;
ALTER TABLE users DROP CONSTRAINT users_username_key;

CREATE UNIQUE INDEX users_email_unique_idx
ON USERS (email)
WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX users_username_unique_idx
ON USERS (username)
WHERE deleted_at IS NULL;

COMMIT;