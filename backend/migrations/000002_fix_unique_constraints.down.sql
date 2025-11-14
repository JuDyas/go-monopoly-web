BEGIN;

DROP INDEX IF EXISTS users_email_unique_idx;
DROP INDEX IF EXISTS users_username_unique_idx;

ALTER TABLE users ADD CONSTRAINT users_email_key UNIQUE (email);
ALTER TABLE users ADD CONSTRAINT users_username_key UNIQUE (username);

COMMIT;