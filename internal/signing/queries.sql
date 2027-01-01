-- name: ListSigningKeys :many
-- Returns the keys in the order they start signing, so that the key signing
-- now is the last whose activates_at has passed.
SELECT kid, sealed_private_key, activates_at
FROM signing_keys
ORDER BY activates_at, kid;

-- name: HasSigningKey :one
SELECT EXISTS (SELECT FROM signing_keys);

-- name: LockSigningKeyGeneration :exec
-- Takes the lock that lets one transaction at a time create a signing key,
-- and holds it until the transaction ends.
SELECT pg_advisory_xact_lock(@lock_id::bigint);

-- name: InsertSigningKey :exec
INSERT INTO signing_keys (kid, sealed_private_key, created_at, activates_at)
VALUES (@kid, @sealed_private_key, @created_at, @activates_at);
