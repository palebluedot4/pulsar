-- A version for each Login Session (internal/login, #122), so that of two
-- requests that change one at once, only the first does.

-- +goose Up
-- How many times the session's data has changed, from 1 when an End-User
-- signs in. A request changes the data only if the version is still the
-- one it read. Moving the idle expiry leaves the version as it is, since it
-- leaves the data as it is.
ALTER TABLE login_sessions
ADD COLUMN version bigint NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE login_sessions
DROP COLUMN version;
