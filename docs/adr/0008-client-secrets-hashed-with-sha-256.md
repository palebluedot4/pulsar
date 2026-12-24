# Client secrets are hashed with SHA-256, and must have the form of a generated one

The registry holds a Client secret as its SHA-256 hash, without a salt, and
an End-User's password as an Argon2id hash. This supersedes the part of
[ADR 0001](0001-clients-and-end-users-from-a-static-file.md) that had one
hashing scheme serve both, the part of
[ADR 0005](0005-logins-throttled-per-end-user-by-delay.md) that had Client
secrets share the cap on verifications with logins, and what both said of
accepting a secret made elsewhere.

A slow hash makes each guess at a password that a person chose cost more. A
Client secret from `pulsar client-secret` is 256 random bits, so there is
nothing to guess however cheap a guess is, and Argon2id only made every token
request authenticated by a secret cost 19 MiB, and about 16 ms on the machine
it was measured on. NIST SP 800-63B-4 §3.1.2.2 and OWASP ASVS 5.0 6.5.2 ask for
a password hash only below 112 bits, and OWASP's Multi-Tenant Security Cheat
Sheet names SHA-256 as enough for a random key. The evidence is in
[docs/research/client-secrets.md](../research/client-secrets.md).

SHA-256 does not protect a secret that someone chose, so an operator must take
every Client secret from `pulsar client-secret`. The registry holds only
hashes, from which pulsar cannot tell whether they did. So pulsar checks the
secret when a Client sends it: one that is not of the form the command gives,
32 bytes in unpadded base64url, 43 characters, fails to authenticate, even if
its hash is registered.

## Considered options

- **Argon2id for both**, as before: one format, and it still slows guessing
  at a secret an operator chose, if the registry leaks. But it spends the
  memory on every authentication, right or wrong, and let token requests take
  the room logins need to verify a password. None of the twelve products
  whose source was read defaults to it for Client secrets.
- **PBKDF2 or bcrypt at a low work factor**, as Ory Hydra, OpenIddict and
  Zitadel use: below OWASP's minimums for passwords, and no gain at 256 bits.
- **A salt, or an HMAC under a key from `PULSAR_SECRET`**: a salt separates
  equal secrets and defeats precomputed tables, and random 256-bit secrets
  have neither problem. A key would tie the registry to one deployment's
  secret, so that replacing `PULSAR_SECRET` replaced every Client's too.
- **Accepting any secret, and asking for a strong one in the documentation**,
  as Duende IdentityServer does: a weak secret would then work, with nothing
  to show it.
- **The secret itself in the registry**, as Dex has it: whoever read the file
  could act as every Client. Only `client_secret_jwt` needs it, which pulsar
  does not offer.
- **The PHC string format**, as for passwords: it allows a hash only after a
  salt, and there is none.

## Consequences

- `client_secret_hash` is `sha256:` and 64 lowercase hexadecimal digits, the
  form of an OCI digest. It names its algorithm, so that another can be told
  apart if one is ever needed. pulsar refuses to start on any other form. One
  from before this decision is an Argon2id hash, from which the secret cannot
  be found, so the error says to make a new secret. pulsar has never been
  deployed, so it does not read both.
- The form check cannot tell random bits from others. An operator who shapes
  a value into 43 characters of base64url, and registers its hash, has a
  secret as weak as that value, and a leaked registry lets it be guessed
  quickly.
- A Client whose registered secret is not of the form is not found when
  pulsar starts, since the hash does not show it. Its requests get
  `invalid_client`.
- Authenticating a Client no longer waits for the room
  [ADR 0005](0005-logins-throttled-per-end-user-by-delay.md) keeps for
  Argon2id, which now bounds logins alone. A token or revocation request is no
  longer refused with 503 for want of it, and cannot take a login's room.
