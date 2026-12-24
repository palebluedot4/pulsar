-- pulsar's whole schema. It was 15 migrations until #129 combined them,
-- before any deployment. Once pulsar is deployed, a change to the schema is
-- a new migration, never an edit of this one, which goose does not apply
-- again to a database that has it.
--
-- There is no Down section: no test would run it, and going back means
-- restoring a backup (docs/research/database.md, "Migrations").
--
-- A column has a default only where pulsar's own INSERT relies on it.

-- +goose Up

-- Signing keys (internal/signing, ADR 0003). A row is never updated: a
-- rotation adds a key. When a key leaves the JWK Set is not stored, since
-- it follows from when the next key starts signing.
CREATE TABLE signing_keys (
    -- The key's RFC 7638 JWK Thumbprint, SHA-256, base64url-encoded.
    kid text PRIMARY KEY,
    -- The private key in PKCS #8 DER, sealed with AES-256-GCM under a key
    -- derived from PULSAR_SECRET, with kid as additional data. The
    -- public key is derived from it, so no row holds a key in the clear.
    sealed_private_key bytea NOT NULL,
    -- When the key was generated, by pulsar's clock.
    created_at timestamptz NOT NULL,
    -- When the key starts signing, by pulsar's clock: at once for the first
    -- key; for one stored by `pulsar keys rotate` only after a delay, so
    -- that every replica and every cached JWK Set has it first.
    activates_at timestamptz NOT NULL
);

-- Login Sessions (internal/login), kept through scs. A row is written when
-- an End-User signs in and updated on each request that uses it, which
-- moves its idle expiry.
CREATE TABLE login_sessions (
    -- The SHA-256 of the session token, in unpadded base64url (scs's
    -- HashTokenInStore), so that no row holds a token a browser could
    -- present.
    token text PRIMARY KEY,
    -- scs's encoding of the session: its absolute deadline and its values.
    data bytea NOT NULL,
    -- Counts the changes to data, from 1 when the End-User signs in, so
    -- that of two requests that change the Login Session at once, only the
    -- first does: a request changes data only if the version is still the
    -- one it read. Moving the idle expiry leaves the version as it is,
    -- since it leaves data as it is.
    version bigint NOT NULL DEFAULT 1,
    -- When the Login Session ends, by pulsar's clock: 30 minutes after its
    -- last request or 10 hours after login, whichever comes first.
    expiry timestamptz NOT NULL
);

-- For deleting the Login Sessions that have ended.
CREATE INDEX login_sessions_expiry_idx ON login_sessions (expiry);

-- The attempts to sign in, counted per End-User and per username no
-- End-User has (internal/guessing), so that every replica refuses an
-- attempt that comes too soon after the last (RFC 6749 §10.10;
-- docs/adr/0005-logins-throttled-per-end-user-by-delay.md). A row is
-- written by the first attempt at either, updated by each later one, and
-- deleted by a success, or by pulsar's periodic deletion a day after the
-- last attempt (cmd/pulsar).
CREATE TABLE login_attempts (
    -- What attempts are counted against, as an HMAC of its kind and name
    -- under a key derived from PULSAR_SECRET: an End-User's Subject, or a
    -- username no End-User has. A username is never stored as typed, since
    -- one may be a password typed into the wrong field.
    target bytea PRIMARY KEY,
    -- The attempts made since the last success, or since the count was
    -- forgotten.
    attempts integer NOT NULL,
    -- When the next attempt may be made, by pulsar's clock.
    next_attempt timestamptz NOT NULL,
    -- When the count is forgotten and the row may be deleted, by pulsar's
    -- clock: a day after the last attempt.
    delete_after timestamptz NOT NULL
);

-- For deleting the counts forgotten.
CREATE INDEX login_attempts_delete_after_idx ON login_attempts (delete_after);

-- Consents (internal/login): what each End-User has allowed each Client to
-- receive. A row is written when an End-User first allows a Client's
-- request on the consent page, and widened each time they allow a scope
-- or a Resource Server it did not yet hold.
CREATE TABLE consents (
    -- The End-User's Subject and the Client's client_id.
    subject text NOT NULL,
    client_id text NOT NULL,
    -- The scope values the End-User has allowed the Client, in no
    -- particular order.
    scopes text[] NOT NULL,
    -- The identifiers of the Resource Servers the End-User has allowed the
    -- Client access to, in no particular order, so that a Consent to a
    -- scope covers it only for a Resource Server the End-User saw it under.
    resource_servers text[] NOT NULL,
    PRIMARY KEY (subject, client_id)
);

-- Authorization codes (internal/oidc). A code is written when the
-- authorization endpoint issues it, updated when the token endpoint redeems
-- it or revokes its tokens, and deleted once delete_after has passed.
CREATE TABLE authorization_codes (
    -- The SHA-256 of the code, so that no row holds a code a Client could
    -- redeem.
    code_hash bytea PRIMARY KEY,
    -- The Client the code was issued to, and the redirect URI of its
    -- authorization request: a token request must present both.
    client_id text NOT NULL,
    redirect_uri text NOT NULL,
    -- The End-User's Subject.
    subject text NOT NULL,
    -- The scope values granted, in the order the Client requested them.
    scopes text[] NOT NULL,
    -- The authorization request's nonce, or '' if it had none.
    nonce text NOT NULL,
    -- The authorization request's PKCE code_challenge, which the token
    -- endpoint verifies the code_verifier against (RFC 7636 §4.6), or '' if
    -- it had none. S256 is the only method pulsar accepts, so the method is
    -- not stored.
    code_challenge text NOT NULL,
    -- The claims the authorization request's claims parameter asked for
    -- (OpenID Connect Core 1.0 §5.5), as pulsar keeps them: a JSON object
    -- whose id_token and userinfo members, each present only if it requests
    -- a claim, map each claim pulsar can release to the values it may be
    -- released with. '{}' if the request had no claims parameter, or one
    -- that requested no such claim.
    claims jsonb NOT NULL,
    -- The identifier of the Resource Server the request's resource parameter
    -- named (RFC 8707 §2.1), as registered and as the request sent it, which
    -- the access tokens issued from the code name as their audience; or ''
    -- for none: they are then for pulsar itself.
    resource text NOT NULL,
    -- When the End-User authenticated.
    auth_time timestamptz NOT NULL,
    -- When the code expires, by pulsar's clock: 60 seconds after issue.
    expiry timestamptz NOT NULL,
    -- Whether a token request has redeemed the code. A redeemed code is
    -- kept while the tokens issued from it may still be revoked, until
    -- delete_after. A valid second redemption revokes them, found by its
    -- code_hash; it needs this row to show that its parameters are the
    -- code's.
    redeemed boolean NOT NULL DEFAULT false,
    -- When the row may be deleted, by pulsar's clock: at the code's expiry
    -- if it is not redeemed; once redeemed, when the access token issued
    -- from it expires, or, if it started a Refresh Token Family, when the
    -- family ends; and once its tokens are revoked, at once. It is recorded
    -- here, rather than worked out from the tokens, so that deleting
    -- compares it alone, by an index (docs/research/refresh-tokens.md,
    -- "Keeping and deleting used codes, used refresh tokens and grants").
    delete_after timestamptz NOT NULL
);

-- For deleting the codes due.
CREATE INDEX authorization_codes_delete_after_idx
ON authorization_codes (delete_after);

-- Refresh Token Families (internal/oidc). A family is written when a code
-- issued with offline access is redeemed, together with its first refresh
-- token.
CREATE TABLE refresh_token_families (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- The SHA-256 of the authorization code whose redemption started the
    -- family. A code starts at most one.
    code_hash bytea NOT NULL UNIQUE,
    -- The Client the code was issued to, which alone may use the family's
    -- refresh tokens (RFC 6749 §10.4).
    client_id text NOT NULL,
    -- The End-User's Subject.
    subject text NOT NULL,
    -- The scope values granted, offline_access among them, in the order the
    -- Client requested them.
    scopes text[] NOT NULL,
    -- The claims the authorization request's claims parameter asked for,
    -- in the form of authorization_codes.claims, and when the End-User
    -- authenticated for it: a refreshed ID token carries both.
    claims jsonb NOT NULL,
    auth_time timestamptz NOT NULL,
    -- The Resource Server the family's access tokens are for, in the form
    -- of authorization_codes.resource.
    resource text NOT NULL,
    -- When the family ends, by pulsar's clock: 30 days after the code was
    -- redeemed, however often it is refreshed.
    expiry timestamptz NOT NULL,
    -- Whether the family has been revoked, as a whole: by a refresh token
    -- of it presented again, by its code presented again, or at the
    -- revocation endpoint.
    revoked boolean NOT NULL DEFAULT false
);

-- For deleting the families that have ended.
CREATE INDEX refresh_token_families_expiry_idx
ON refresh_token_families (expiry);

-- Each refresh token issued. It expires with its family, and its row is
-- deleted with it.
CREATE TABLE refresh_tokens (
    -- The SHA-256 of the refresh token, so that no row holds one a Client
    -- could redeem.
    token_hash bytea PRIMARY KEY,
    family_id bigint NOT NULL
    REFERENCES refresh_token_families (id) ON DELETE CASCADE,
    -- Whether a token request has redeemed the refresh token, which may be
    -- redeemed once.
    used boolean NOT NULL DEFAULT false
);

-- For deleting a family's refresh tokens with it.
CREATE INDEX refresh_tokens_family_id_idx ON refresh_tokens (family_id);

-- Each access token issued to a Client for an End-User (internal/oidc), so
-- that UserInfo can refuse one that has been revoked. A row is deleted when
-- its token is revoked, or once it has expired.
CREATE TABLE access_tokens (
    -- The access token's jti claim.
    jti text PRIMARY KEY,
    -- The SHA-256 of the code the token was issued from, directly or in its
    -- Refresh Token Family. It has no foreign key, so that a code's row and
    -- its tokens' are deleted each in its own time.
    code_hash bytea NOT NULL,
    -- The claims the claims parameter requested from UserInfo, in the form
    -- of the userinfo member of authorization_codes.claims: '{}' if none.
    userinfo_claims jsonb NOT NULL,
    -- When the token expires, by pulsar's clock: its exp claim.
    expiry timestamptz NOT NULL
);

-- For finding the access tokens issued from a code, to revoke them: by a
-- valid second redemption of the code (RFC 6749 §4.1.2), or with its
-- Refresh Token Family.
CREATE INDEX access_tokens_code_hash_idx ON access_tokens (code_hash);

-- For deleting the access tokens that have expired.
CREATE INDEX access_tokens_expiry_idx ON access_tokens (expiry);

-- The client assertions that have authenticated a Client at the token
-- endpoint (internal/oidc), so that none authenticates twice (OpenID Connect
-- Core 1.0 §9). A row is written when an assertion is accepted. Once the
-- assertion has expired, the assertion is refused for its expiry alone, and
-- the row no longer refuses its jti: the next assertion with that jti
-- replaces it, and pulsar's periodic deletion deletes it (cmd/pulsar).
CREATE TABLE client_assertions (
    -- The Client the assertion authenticated, and the SHA-256 of its jti
    -- claim, so that a jti of any length fits the index. A jti is unique
    -- only among the JWTs of one issuer (RFC 7519 §4.1.7), and a client
    -- assertion's issuer is its Client.
    client_id text NOT NULL,
    jti_hash bytea NOT NULL,
    -- When the assertion expires, by pulsar's clock: its exp claim.
    expiry timestamptz NOT NULL,
    PRIMARY KEY (client_id, jti_hash)
);

-- For deleting the assertions that have expired.
CREATE INDEX client_assertions_expiry_idx ON client_assertions (expiry);
