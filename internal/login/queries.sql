-- Every time is pulsar's, passed in: no query reads the database's clock,
-- so that tests control it.

-- name: FindLoginSession :one
SELECT data, version
FROM login_sessions
WHERE token = @token AND expiry > @now;

-- name: InsertLoginSession :exec
INSERT INTO login_sessions (token, data, expiry)
VALUES (@token, @data, @expiry);

-- name: ChangeLoginSession :execrows
-- Replaces the Login Session's data, and affects no row if the Login
-- Session has ended, or its data changed, since the version given was read.
-- Under read committed, of two transactions changing one version at once,
-- the second waits for the first and then affects no row.
UPDATE login_sessions
SET data = @data, expiry = @expiry, version = version + 1
WHERE token = @token AND version = @version AND expiry > @now;

-- name: ExtendLoginSession :execrows
-- Moves the Login Session's expiry alone, so that it writes back no data
-- another request has changed, and affects no row if the Login Session has
-- ended.
UPDATE login_sessions
SET expiry = @expiry
WHERE token = @token AND expiry > @now;

-- name: DeleteLoginSession :execrows
DELETE FROM login_sessions
WHERE token = @token;

-- name: DeleteEndedLoginSessions :exec
-- Skips a row another transaction has locked, so that the deletion never
-- waits for one while it holds others; the next run deletes it, if it is
-- still due.
WITH due AS MATERIALIZED (
    SELECT d.token
    FROM login_sessions d
    WHERE d.expiry <= @now
    FOR UPDATE SKIP LOCKED
)
DELETE FROM login_sessions s
USING due
WHERE s.token = due.token;

-- name: FindConsent :one
SELECT scopes, resource_servers
FROM consents
WHERE subject = @subject AND client_id = @client_id;

-- name: AddToConsent :exec
-- Adds scopes and Resource Servers to the Consent of the End-User for the
-- Client, creating it if there is none, in one statement, so that two
-- additions at once both count.
INSERT INTO consents (subject, client_id, scopes, resource_servers)
VALUES (@subject, @client_id, @scopes, @resource_servers)
ON CONFLICT (subject, client_id) DO UPDATE
SET scopes = ARRAY(SELECT DISTINCT unnest(consents.scopes || excluded.scopes)),
    resource_servers = ARRAY(SELECT DISTINCT unnest(consents.resource_servers || excluded.resource_servers));
