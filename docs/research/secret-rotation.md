# Replacing PULSAR_SECRET

Surveyed 2026-12-23. It asks what happens when `PULSAR_SECRET` must be
replaced, because it leaked or because a policy says so, and what pulsar
should offer for it. #126 decided, as recommended below; the text describes
pulsar before it.
[ADR 0003](../adr/0003-signing-keys-generated-and-stored-encrypted.md) says
what losing the secret costs, and nothing says how to replace it.

The code was read, and the procedure tried, at commit `452d652`. Providers
were read in source at Ory Hydra v26.2.0, Zitadel v4.23.2, Authelia
v4.39.28, Keycloak 26.8.4 and authentik 2026.11.1; Ory's documentation at
commit `4a8e1bb6`, OWASP's Cheat Sheet Series at `43afc3e6`, and HashiCorp's
and AWS's documentation as published. Anything not confirmed is marked
**UNVERIFIED**.

How the signing keys themselves are stored and rotated is in
[signing keys](signing-keys.md).

## What depends on the secret

Two keys are derived from it, by HKDF-SHA256 with a label each, and nothing
else uses it:

| Derived key                    | Used for                                                               | In                              |
| ------------------------------ | ---------------------------------------------------------------------- | ------------------------------- |
| Signing key encryption         | AES-256-GCM over each private key in `signing_keys`                    | `internal/signing/signing.go`   |
| Naming login attempts' targets | HMAC-SHA256 of an End-User's Subject or a username in `login_attempts` | `internal/guessing/guessing.go` |

Codes, refresh tokens, Login Sessions, Consents and Client secrets do not
depend on it: they are stored as plain hashes, Argon2id hashes or data.

## What happens today

**If only the setting is changed**, pulsar does not start: it cannot decrypt
the stored key, and exits. `pulsar keys rotate` refuses for the same reason,
so it cannot be used to move to the new secret. `docs/configuration.md` and
`docs/operations.md` both say so. Neither says what to do instead, and
`docs/configuration.md` names only the first of the two derived keys.

**Deleting the stored keys works.** Tried on 2026-12-23 with one pulsar, on
a scratch database since dropped (PostgreSQL shared with the tests): stop
pulsar, run `DELETE FROM signing_keys`, start it with the new secret.

| What                                     | Seen after the change                                           |
| ---------------------------------------- | --------------------------------------------------------------- |
| Start                                    | Ready in 0.2 seconds, with one new key in the JWK Set           |
| Access token issued before               | Refused by UserInfo, 401                                        |
| Refresh token issued before              | Redeemed; the new access token works at UserInfo                |
| Login Session and Consent                | Kept: `prompt=none` returned a code                             |
| ID token issued before, as a logout hint | Refused with the error page; one issued after is accepted       |
| A username being made to wait            | Its count starts again; the old row stays until its day is over |

So ADR 0003's "every token already issued stops validating" holds for the
signed tokens. Refresh tokens, which are random strings, go on working, and
a Client that has one recovers by itself.

**Every pulsar must be stopped first.** One left running while its rows were
deleted logged an error at its next reload, stayed ready, and went on
publishing and signing with the deleted key, by the design that keeps it
serving when a reload fails. An old and a new replica would then publish
different JWK Sets; that was not tried.

**Verifiers may remember the old key.** The JWK Set may be cached for a
minute. Some libraries keep keys longer: `go-oidc`, at v3.21.0, which the
examples used then, and at v3.22.0, which they use since #121, fetches the
JWK Set again only when no key it holds verifies a token
([`jwks.go`](https://github.com/coreos/go-oidc/blob/v3.22.0/oidc/jwks.go)).
A Resource Server so accepts the old key until it sees a token signed by the
new one, or restarts.

## What others do

| Product   | What the secret protects                                        | How it is replaced                                                                                       |
| --------- | --------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| Hydra     | Signing keys and other stored data; HMAC signatures             | `secrets.system` is a list: the first encrypts, all decrypt. Old data is not encrypted again             |
| Authelia  | One-time codes, TOTP and WebAuthn data, OpenID Connect sessions | `authelia storage encryption change-key` encrypts everything again, in one transaction                   |
| Zitadel   | The keys that encrypt its other secrets                         | No way found; an [open request](https://github.com/zitadel/zitadel/issues/6768) asks for one             |
| authentik | Session cookies and "several other cryptographic operations"    | Change it: this "invalidates every active session, so change it if it leaks, not as routine maintenance" |
| Keycloak  | No such secret found; private keys are in the database as PEM   | Not applicable                                                                                           |
| Vault     | Whatever is sent to its transit engine                          | Rotating adds a key version; old versions still decrypt; a rewrap call moves a ciphertext to the new one |
| AWS KMS   | Data keys, or data sent to it                                   | Rotation keeps the old material for decrypting, and encrypts nothing again                               |

Sources: Hydra
[`config.schema.json`](https://github.com/ory/hydra/blob/v26.2.0/.schema/config.schema.json),
[`aesgcm.go`](https://github.com/ory/hydra/blob/v26.2.0/aead/aesgcm.go) and
[Ory's rotation page](https://github.com/ory/docs/blob/4a8e1bb690e9538235095595eabd3fa72a82d571/docs/hydra/self-hosted/secrets-key-rotation.mdx);
Authelia
[`sql_provider_encryption.go`](https://github.com/authelia/authelia/blob/v4.39.28/internal/storage/sql_provider_encryption.go);
Zitadel
[`configure.mdx`](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/docs/content/self-hosting/manage/configure/configure.mdx)
and [`cmd/key`](https://github.com/zitadel/zitadel/tree/v4.23.2/cmd/key);
authentik
[`security-hardening.mdx`](https://github.com/goauthentik/authentik/blob/version/2026.11.1/website/docs/security/security-hardening.mdx);
[Vault](https://developer.hashicorp.com/vault/docs/secrets/transit);
[AWS KMS](https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html).

Hydra's list and Authelia's re-encryption command keep the protected
data and change what protects it. That suits a routine change. It does not
repair a leak: AWS says of its own rotation that it "will not mitigate the
effect of a compromised data key".

## What the guidance says

- [NIST SP 800-57 Part 1 Rev. 5](https://doi.org/10.6028/NIST.SP.800-57pt1r5)
  §5.5: "all use of the key to apply cryptographic protection to information
  [...] shall cease" once it is compromised. §5.5.2: a compromise-recovery
  plan "shall be documented and easily accessible", and names the method for
  re-keying.
- §5.3.6 suggests a year for a symmetric master key from which others are
  derived, and up to two years for a key that wraps few keys. pulsar's
  secret is the first and the key derived from it the second.
- OWASP's
  [Key Management Cheat Sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e61edbd454d7ac72597a95602bd13d16f0/cheatsheets/Key_Management_Cheat_Sheet.md):
  "Destroying a wrapping key does not erase plaintext copies of the keys it
  protected." Its
  [Secrets Management Cheat Sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e61edbd454d7ac72597a95602bd13d16f0/cheatsheets/Secrets_Management_Cheat_Sheet.md)
  puts revoking the exposed secret first, then replacing it.
- ASVS 5.0.0
  [11.1.1](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x20-V11-Cryptography.md)
  (L2) wants a documented policy for managing keys;
  [13.1.4 and 13.3.4](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x22-V13-Configuration.md)
  (L3) want a rotation schedule for secrets, and secrets that are rotated by
  it.

After a leak, then, the question is whether the signing keys leaked too.
Whoever has the secret and any copy of the `signing_keys` table, a backup
included, has the private keys. Encrypting the same keys again under a new
secret leaves that copy readable, so the keys must be replaced, not only
their encryption.

## What this means for pulsar

This is a recommendation for the maintainer, not a decision.

**Document the procedure in `docs/operations.md`; add no list and no
command.** Replacing the signing keys with the secret is what a leak calls
for, and it is three steps with what exists:

1. Stop every pulsar that uses the database.
2. Run `DELETE FROM signing_keys;`.
3. Start pulsar with a new `PULSAR_SECRET`. It generates a key.

The text should also say:

- **What it costs.** Access tokens and ID tokens issued before stop working,
  at most ten minutes before they would have expired. Login Sessions,
  Consents and refresh tokens are kept. Until a Client has a new ID token,
  its logout requests that carry an old one as a hint get an error page.
  Counts of failed logins start again.
- **After a leak,** restart the Resource Servers and Clients too, so that
  none goes on accepting the old key, and change the database password if
  the environment is what leaked, since `PULSAR_DATABASE_URL` is in it.
  Backups still hold the old keys, which nothing should trust anymore.
- **The same steps, with the secret unchanged, remove a leaked signing key
  at once.** `pulsar keys rotate` leaves it published for at least 13
  minutes, as `docs/operations.md` already warns.
- **By policy,** the same steps serve, once a year for example, at a time
  when a restart is acceptable.

Two corrections belong with it: `docs/configuration.md` should name both
derived keys, and link to the procedure where it says that pulsar exits; and
`docs/operations.md` should say that refresh tokens survive, which ADR
0003's sentence can be read to deny.

Why not more:

- **A list of secrets**, as in Hydra, is the smallest way to replace the
  secret with no token lost. Judging from the code, it would need no
  re-encryption: `keys rotate` would store the next key under the new
  secret, and pulsar stops decrypting the replaced one 10 hours and 3
  minutes later, when the old secret could go. It costs a setting, a second
  key to try in `internal/signing`, an order in which replicas must be
  changed, and tests, to save tokens that live ten minutes.
- **A re-encryption command**, as in Authelia, protects data that cannot be
  made again, such as TOTP secrets. pulsar stores nothing like that under
  the secret.
- **A vault or KMS** moves the problem to a service this reference
  implementation does not run. ADR 0003 leaves room for a KMS key behind
  `crypto.Signer`, which would remove the encryption key altogether.

What would change this: a deployment that must replace the secret on a
schedule with no restart of all replicas at once, or anything stored under
the secret that pulsar cannot generate again. Either calls for the list.
