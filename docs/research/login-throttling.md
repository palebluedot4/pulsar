---
checked: 2026-12-23
decides:
  - docs/adr/0005-logins-throttled-per-end-user-by-delay.md
  - internal/guessing/guessing.go
---

# Login throttling and concurrent password hashing

What the specifications in scope, security guidance and other providers
say about limiting online guessing of passwords and client secrets, and
about bounding the memory that concurrent Argon2id verifications take
(#35). Surveyed 2026-11-07, rechecked 2026-12-23, from specifications,
official documentation and official source code, on the second date at the
latest releases: Keycloak 26.8.4, Authelia v4.39.28, authentik
version/2026.11.1, Zitadel v4.23.2, Ory Kratos and Hydra v26.2.0 and Dex
v2.46.1. [ADR 0005](../adr/0005-logins-throttled-per-end-user-by-delay.md) is
the decision. Anything not confirmed is marked **UNVERIFIED**.

The answer: failed logins are counted per End-User in PostgreSQL, and a delay that grows
with each failure, at most 15 minutes, is answered with 429 before any password is
hashed. Lockout was rejected, since it lets anyone lock out a known account, and so was a
count per address alone, which proxy networks defeat. Client secrets are not throttled:
their entropy protects them. The reasons are under [Conclusion](#conclusion).

## Normative text

| Source                        | Clause                       | What it says                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| ----------------------------- | ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| RFC 6749                      | §10.10                       | "The authorization server MUST prevent attackers from guessing access tokens, authorization codes, refresh tokens, resource owner passwords, and client credentials." The 2^(-128) bound applies to "generated tokens (and other credentials not intended for handling by end-users)"; for the rest, it "MUST utilize other means to protect credentials intended for end-user usage."                                                                                                                           |
| RFC 6749                      | §2.3.1                       | For a client password: "the authorization server MUST protect any endpoint utilizing it against brute force attacks."                                                                                                                                                                                                                                                                                                                                                                                            |
| RFC 6749                      | §4.3.2                       | The same for the resource owner password grant, "e.g., using rate-limitation or generating alerts". pulsar has no such grant; RFC 9700 §2.4 says it "MUST NOT be used".                                                                                                                                                                                                                                                                                                                                          |
| RFC 6819 (informational)      | §5.1.4.2.3, §4.4.3.6         | Countermeasures to online guessing: lock accounts, "Note: This measure can be abused to lock down legitimate service users"; a tar pit, "delaying the response for a certain duration. This duration may increase with the number of failed attempts"; CAPTCHAs.                                                                                                                                                                                                                                                 |
| RFC 6819 (informational)      | §4.3.5, §5.1.4.2.2, §5.2.3.7 | Countermeasures to "Obtaining Client Secret by Online Guessing": "Use high entropy for secrets", "Lock accounts", "Use strong client authentication". A secret "not intended for usage by human users (e.g., client secrets or token handles)" should be ">=128 bits long and constructed from a cryptographically strong random or pseudo-random number sequence … generated by the authorization server". A client assertion means "the need to distribute a "client_secret" is eliminated".                   |
| RFC 9700                      | §2.5                         | "It is RECOMMENDED to use asymmetric cryptography for client authentication, such as mutual TLS for OAuth 2.0 [RFC8705] or signed JWTs ("Private Key JWT")".                                                                                                                                                                                                                                                                                                                                                     |
| RFC 9700                      | —                            | Otherwise nothing on brute force or lockout.                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
| OpenID Connect Core 1.0       | —                            | Nothing on guessing or throttling.                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
| NIST SP 800-63B-4 (July 2025) | §3.2.2                       | The verifier "SHALL limit consecutive failed authentication attempts using a specific authenticator on a single subscriber account to no more than 100 by disabling that authenticator". To spare the legitimate claimant a lockout, it may use bot detection, a wait "that increases as the subscriber account approaches its maximum allowance … (e.g., 30 seconds up to an hour)", or risk-based techniques such as the claimant's IP address. On success it "SHOULD disregard any previous failed attempts". |
| OWASP ASVS 5.0                | 6.1.1, 6.3.1                 | Document "rate limiting, anti-automation, and adaptive response" and "prevent malicious account lockout"; implement "controls to prevent attacks such as credential stuffing and password brute force".                                                                                                                                                                                                                                                                                                          |
| OWASP ASVS 5.0                | 15.1.3, 15.2.2               | Document "resource-demanding" functionality and defend against "loss of availability", naming "limiting parallel processes per user and per application". The only clause found that backs a cap on concurrent hashing.                                                                                                                                                                                                                                                                                          |
| OWASP ASVS 5.0                | 15.3.4                       | A client IP used for rate limiting must come from "trusted data fields that cannot be manipulated by the end user".                                                                                                                                                                                                                                                                                                                                                                                              |
| OWASP Authentication CS       | Login Throttling             | "The counter of failed logins should be associated with the account itself, rather than the source IP address, in order to prevent an attacker from making login attempts from a large number of different IP addresses." A lockout may start "as a very short period (e.g., one second)" and double after each failure; the design must not let attackers "cause a denial of service by locking out other users' accounts."                                                                                     |
| OWASP Credential Stuffing CS  | IP mitigation                | Blocking IP addresses "should not be used as the sole or primary defense"; proxy networks "may defeat both IP block-lists and rate limiting".                                                                                                                                                                                                                                                                                                                                                                    |
| OWASP Password Storage CS     | Work factors                 | A work factor set too high "could be used by an attacker to carry out a denial of service attack by exhausting the server's CPU". Argon2id minimum: 19 MiB, 2 iterations, parallelism 1.                                                                                                                                                                                                                                                                                                                         |
| libsodium                     | Password hashing             | "If multiple clients can simultaneously log in on a shared server, then the memory and computation requirements can exhaust the server's resources"; size for the "highest number of threads/processes evaluating the function simultaneously (ideally, no more than 1 per CPU core)".                                                                                                                                                                                                                           |
| RFC 9106                      | §4                           | Nothing on denial of service; parameter choice starts from "the maximum amount of memory that each call can afford".                                                                                                                                                                                                                                                                                                                                                                                             |

Sources: <https://www.rfc-editor.org/rfc/rfc6749#section-10.10>,
<https://www.rfc-editor.org/rfc/rfc6749#section-2.3.1>,
<https://www.rfc-editor.org/rfc/rfc6819#section-5.1.4.2.3>,
<https://www.rfc-editor.org/rfc/rfc9700>,
<https://openid.net/specs/openid-connect-core-1_0.html>,
<https://pages.nist.gov/800-63-4/sp800-63b.html#throttle>,
<https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x15-V6-Authentication.md>,
<https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x24-V15-Secure-Coding-and-Architecture.md>,
<https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html>,
<https://cheatsheetseries.owasp.org/cheatsheets/Credential_Stuffing_Prevention_Cheat_Sheet.html>,
<https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html>,
<https://doc.libsodium.org/password_hashing>,
<https://doc.libsodium.org/password_hashing/default_phf>,
<https://www.rfc-editor.org/rfc/rfc9106#section-4>.

## Responses

- 429 (RFC 6585 §4): "the user has sent too many requests in a given amount
  of time"; it "MAY include a Retry-After header" and "MUST NOT be stored by
  a cache".
- 503 (RFC 9110 §15.6.4): "temporary overload"; "The server MAY send a
  Retry-After header field" (§10.2.3).
- RFC 6749 §5.2 defines no error code for a throttled or overloaded token
  endpoint. `temporarily_unavailable`, "The authorization server is
  currently unable to handle the request due to a temporary overloading",
  is defined for the authorization endpoint (§4.1.2.1), because a 503
  "cannot be returned … via an HTTP redirect", and the IANA OAuth
  Extensions Error Registry lists it for that endpoint only.
- Authelia answers a throttled token request 429 with `Retry-After` and
  `temporarily_unavailable`, with the comment that "OAuth 2.0 has no
  canonical rate-limit error code" (`internal/middlewares/const.go`). Auth0
  answers a suspicious IP address 429; Ory answers a throttled login 429
  `login_throttled` with `Retry-After`.

Sources: <https://www.rfc-editor.org/rfc/rfc6585#section-4>,
<https://www.rfc-editor.org/rfc/rfc9110#section-15.6.4>,
<https://www.iana.org/assignments/oauth-parameters/oauth-parameters.xhtml#extensions-error>.

## Other providers

| Provider  | Counts per                                                                                        | On reaching the limit                                                                                                                   | Defaults                                                                                                                        | State                                                                        |
| --------- | ------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| Keycloak  | User, by internal identifier; IP blocking left to an intrusion prevention system reading its logs | Permanent or temporary lockout, or permanent after several temporary ones; a locked user sees the usual error message                   | Off; 30 failures; wait 1 minute, growing to 15; failures forgotten after 12 hours                                               | Its database by default since 26.8.0, before in an embedded Infinispan cache |
| Authelia  | User (default) or IP; its documentation recommends IP                                             | Temporary ban                                                                                                                           | 3 retries in 2 minutes, banned for 5 minutes                                                                                    | Failed attempts and bans in its SQL database, usernames as typed             |
| authentik | One score per pair of identifier and IP; a policy sums the scores for the IP or the identifier    | Below a threshold, typically a CAPTCHA                                                                                                  | Threshold −5                                                                                                                    | PostgreSQL rows keyed by identifier and IP as given                          |
| Zitadel   | User                                                                                              | A tarpit: the server holds the response to a failed attempt; and, separately, permanent lockout until an administrator unlocks the user | Tarpit on, from 5 failures, 1 second more for every 5, at most 10 seconds; lockout off                                          | The user's event stream in PostgreSQL                                        |
| Ory       | Identifier and IP, separately (Ory Network and enterprise license); none in open source           | Delay growing exponentially; "There is no account lockout"; unknown identifiers throttled like known ones                               | None; the documentation's example is 6 failures in 5 minutes per identifier, delays from 1 second to 15 minutes                 | **UNVERIFIED** (closed source)                                               |
| Auth0     | Pair of user identifier and IP; separately, failures per IP across accounts                       | Block with notification, of the IP for that user or of the user; 429 for a suspicious IP                                                | On; the count (10) and the lifting after 30 days that this survey first recorded are no longer on the page read: **UNVERIFIED** | Not applicable (hosted)                                                      |
| Dex       | Nothing built in; open issues #1970, #1869, #3509                                                 |                                                                                                                                         |                                                                                                                                 |                                                                              |

Sources:
<https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/server_admin/topics/threat/brute-force.adoc>,
<https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/upgrading/topics/changes/changes-26_8_0.adoc>,
<https://www.authelia.com/configuration/security/regulation/>,
<https://docs.goauthentik.io/customize/policies/types/reputation/>,
<https://zitadel.com/docs/guides/manage/console/default-settings>,
<https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml> (`Tarpit`),
<https://github.com/zitadel/zitadel/blob/v4.23.2/internal/config/systemdefaults/tarpit.go>,
<https://www.ory.com/docs/kratos/concepts/security>,
<https://auth0.com/docs/secure/attack-protection/brute-force-protection>,
<https://auth0.com/docs/secure/attack-protection/suspicious-ip-throttling>.

Keycloak's brute force detection applies "only to password, OTP and
recovery codes"; that it leaves client secrets unthrottled is inferred
from that sentence, not confirmed. Its count is keyed by realm and internal
user identifier (`LoginFailureKey`), so, by inference, a username no user
has is not counted. Zitadel skips its tarpit when the login policy hides
unknown usernames, "since this would leak the user existence"; pulsar avoids
that leak by counting unknown usernames alike, as Ory does.

Authelia limits its token endpoint by default, per client address: 30
requests a minute, 40 in two minutes, 50 in ten, 100 an hour. Ory Hydra
stores client secrets as PBKDF2 hashes by default; no throttle on client
authentication was found in its source at v26.2.0, only one on the device
flow.

## Concurrent hashing

Keycloak's `Argon2PasswordHashProviderFactory` creates a semaphore of as
many permits as there are CPU cores, with the comment that hashing more
values concurrently "only leads to an increased memory usage". It counts
hashes rather than weighing them by memory, and waits for a permit without a
limit; overload is shed separately, by `http-max-queued-requests`, with 503.
Ory Kratos's `hashers argon2` commands calibrate and load-test the
parameters against a set amount of dedicated memory, but no cap was found in
its server. No other surveyed provider was found to cap concurrent hashing.

`golang.org/x/sync/semaphore.Weighted` blocks in `Acquire` "until
resources are available or ctx is done". It serves waiters in order, so a
waiter whose weight does not fit holds back smaller ones behind it, and a
weight above the semaphore's size never fits. ASP.NET Core's concurrency
limiter rejects with 503 by default.

Sources: <https://pkg.go.dev/golang.org/x/sync/semaphore>,
<https://learn.microsoft.com/en-us/dotnet/api/microsoft.aspnetcore.ratelimiting.ratelimiteroptions.rejectionstatuscode>.

## Counting across replicas

`golang.org/x/time/rate` is a token bucket in one process; ASP.NET's
documentation warns that with per-instance limiters "the effective limit
is the configured limit multiplied by the number of instances". No
standard defines a limiter kept in PostgreSQL. Authelia counts failed
attempts newer than a window in a table; authentik upserts one row per
identifier and IP.

## Client addresses behind proxies

RFC 7239 §8.1: `Forwarded` "cannot be relied upon to be correct", and
before the first trusted proxy "the chain of IP addresses … cannot be
trusted". An address taken from `X-Forwarded-For` is safe only when added
by a proxy the server is configured to trust, read from the rightmost
entry. Keycloak (`proxy-trusted-addresses`) and authentik
(`listen.trusted_proxy_cidrs`) each have a setting for it.

Sources: <https://www.rfc-editor.org/rfc/rfc7239#section-8.1>,
<https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/X-Forwarded-For>.

## Storing what is counted

Authelia and authentik store the identifier as it was typed. pulsar
departs from them: a username field sometimes receives a password typed
into the wrong field, and OWASP's Logging Cheat Sheet lists authentication
passwords among what must not be recorded. That is a principle applied
here, not a practice observed among the providers surveyed.

Source:
<https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html>.

## Conclusion

- Every provider that throttles counts per account; OWASP puts the count
  on the account because counts per IP fall to proxy networks. Counting
  per account is also the only measure that bounds the guesses at one
  End-User's password whatever the attacker's addresses, which RFC 6749
  §10.10 requires.
- RFC 6819, OWASP and Ory warn that lockout lets anyone lock out a known
  account; a delay that grows with each failure, as Ory and NIST's
  optional technique use, limits guessing without ending the account.
  Keycloak's and Ory's 15 minutes is the common upper bound. Zitadel's
  tarpit, at most 10 seconds and spent holding a request open, is far
  weaker.
- Counting in the database is the common practice: Keycloak joined
  Authelia, authentik and Zitadel in it with 26.8.0, as pulsar does.
- Throttled requests are refused before any hash runs, with 429 and
  `Retry-After`.
- A cap on concurrent hashing traces to no clause of RFC 6749, RFC 9700 or
  OpenID Connect; it is an availability control, backed by ASVS 15.1.3
  and libsodium's guidance, and Keycloak implements one.
- For a Client secret, RFC 6819 §4.3.5 lists high entropy, lockout and
  client assertions. A count per Client would let anyone who knows a
  client_id, which is public, hold up that Client; high entropy does not.
  §5.1.4.2.2 has the authorization server generate the secret, as Keycloak
  and Auth0 do by default ([client secrets](client-secrets.md)), and as
  `pulsar client-secret` does. pulsar's registry holds only hashes, so
  pulsar cannot check the entropy of a secret made elsewhere.
- Client secrets shared the cap on concurrent hashing only because they were
  hashed with Argon2id. Since #128 they have a fast hash
  ([ADR 0008](../adr/0008-client-secrets-hashed-with-sha-256.md)), so the cap
  concerns logins alone, and token requests cannot fill it.

## What would change this

- A deployment that needs a measure against password spraying, which a count
  per End-User does not give: a count per address beside it, once pulsar has a
  trusted proxy setting to take the address from
  ([ADR 0005](../adr/0005-logins-throttled-per-end-user-by-delay.md)).
- Having to meet NIST SP 800-63B-4 §3.2.2, which pulsar does not claim to: it
  requires disabling an authenticator after at most 100 consecutive failures.
