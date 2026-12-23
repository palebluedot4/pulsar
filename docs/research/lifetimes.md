# Lifetimes: what pulsar's are, and the reason for each

Surveyed 2026-12-23. It asks whether the lifetimes pulsar gives what it issues
and keeps are sound, and what reason should be recorded for each: OWASP ASVS
asks for some of those reasons, and `docs/behavior.md` gives values without
them. #126 decided what `docs/behavior.md` records, as recommended below, and
#123 what the consent page and `docs/requirements/` say.

The code was read at commit `452d652`; what #122 and #123 changed since is
noted where it applies. The guidance is RFC 6749, 6819, 7523, 9068 and 9700,
OpenID Connect Core 1.0, NIST SP 800-63B-4 and SP 800-57 Part 1 Rev. 5, and
OWASP ASVS 5.0.0. Providers were read in source at Keycloak 26.8.4, Ory Hydra
v26.2.0, Zitadel v4.23.2, Dex v2.46.1, Authelia v4.39.28 and authentik
2026.11.1, and in documentation for Auth0, Okta and Microsoft Entra ID. Values
are defaults; most can be configured. Anything not confirmed is marked
**UNVERIFIED**.

Not repeated here: the Login Session's cookie
([browser security](browser-security.md)), rotation and reuse of refresh
tokens ([refresh tokens](refresh-tokens.md)) and who rotates keys how
([signing keys](signing-keys.md)).

`docs/behavior.md` lists pulsar's values, and they match the code. It leaves
out three: a login or an answer of allow counts for 10 minutes, for the
request it was made for (`internal/login/interaction.go`); a Consent never
ends (`internal/login/consent.go`); and a new signing key signs 2 minutes
after it is stored, which it only links to.

## What other providers do by default

| Provider                                                                                                                         | Code           | Access token | ID token | Refresh token                                        | Login session                        |
| -------------------------------------------------------------------------------------------------------------------------------- | -------------- | ------------ | -------- | ---------------------------------------------------- | ------------------------------------ |
| pulsar                                                                                                                           | 60 s           | 10 min       | 10 min   | 30 days at most                                      | 30 min idle, 10 h at most            |
| [Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/server-spi-private/src/main/java/org/keycloak/models/Constants.java) | 60 s           | 5 min        | 5 min    | Offline: 30 days idle; a maximum exists but is off   | 30 min idle, 10 h at most            |
| [Hydra](https://github.com/ory/hydra/blob/v26.2.0/.schema/config.schema.json)                                                    | 10 min         | 1 h          | 1 h      | 30 days, counted again at each refresh               | Up to 30 days, if the login app asks |
| [Zitadel](https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml)                                                     | None found     | 12 h         | 12 h     | 30 days idle, 90 days at most                        | A password check counts for 240 h    |
| [Dex](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/serve.go)                                                               | 30 min         | 24 h         | 24 h     | No end unless configured                             | 1 h idle, 24 h at most               |
| [Authelia](https://github.com/authelia/authelia/blob/v4.39.28/internal/configuration/schema/identity_providers.go)               | 1 min          | 1 h          | 1 h      | 90 min                                               | 5 min idle, 1 h at most              |
| [authentik](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/providers/oauth2/models.py)                | 1 min          | 1 h          | 1 h      | 30 days, counted again at each refresh               | Until the browser session ends       |
| [Auth0](https://auth0.com/docs/secure/tokens/access-tokens/update-access-token-lifetime)                                         | **UNVERIFIED** | 24 h         | 10 h     | 30 days idle                                         | 7 days                               |
| [Okta](https://developer.okta.com/docs/api/openapi/okta-oauth/guides/overview/)                                                  | **UNVERIFIED** | 60 min       | 60 min   | 90 days                                              | 2 h                                  |
| [Entra ID](https://learn.microsoft.com/en-us/entra/identity-platform/configurable-token-lifetimes)                               | About 1 min    | 60 to 90 min | 1 h      | 90 days idle, no maximum; 24 h for a single-page app | 24 h idle, or 90 days if persistent  |

Each name links to where most of its values are set. The others are in:
Keycloak
[realm creation](https://github.com/keycloak/keycloak/blob/26.8.4/model/storage-private/src/main/java/org/keycloak/storage/datastore/DefaultExportImportManager.java),
which leaves the offline maximum off; Hydra
[`flow_refresh.go`](https://github.com/ory/hydra/blob/v26.2.0/fosite/handler/oauth2/flow_refresh.go);
Dex
[`response.go`](https://github.com/dexidp/dex/blob/v2.46.1/server/authflow/response.go)
and
[`refresh_strategy.go`](https://github.com/dexidp/dex/blob/v2.46.1/server/tokens/refresh_strategy.go);
Authelia
[`session.go`](https://github.com/authelia/authelia/blob/v4.39.28/internal/configuration/schema/session.go);
authentik
[`token.py`](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/providers/oauth2/views/token.py)
and
[login stage](https://github.com/goauthentik/authentik/blob/version/2026.11.1/website/docs/add-secure-apps/flows-stages/stages/user_login/index.mdx);
Auth0
[ID tokens](https://auth0.com/docs/secure/tokens/id-tokens/update-id-token-lifetime),
[refresh tokens](https://auth0.com/docs/secure/tokens/refresh-tokens/configure-refresh-token-expiration)
and [SSO session](https://auth0.com/docs/get-started/tenant-settings); Okta
[session](https://help.okta.com/en-us/content/topics/security/healthinsight/session-lifetime.htm);
Entra ID
[code](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-auth-code-flow)
and
[refresh tokens](https://learn.microsoft.com/en-us/entra/identity-platform/refresh-tokens).

## Each lifetime against its guidance

### Authorization code: 60 seconds

[RFC 6749 §4.1.2](https://www.rfc-editor.org/rfc/rfc6749.html#section-4.1.2)
says the code "MUST expire shortly after it is issued" and recommends 10
minutes at most.
[ASVS 10.4.3](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x19-V10-OAuth-and-OIDC.md)
allows 10 minutes at L1 and L2 and 1 minute at L3, so 60 seconds meets the
strictest level. Keycloak, Authelia, authentik and Entra ID chose the same.

### Access token: 10 minutes

[Core §16.18](https://openid.net/specs/openid-connect-core-1_0.html#TokenLifetime)
says that access tokens may not be revocable, so their lifetimes "SHOULD
therefore be kept to single use or very short lifetimes". That is pulsar's
case: a Resource Server verifies the JWT itself and never hears of a
revocation, so the lifetime is how long a stolen or revoked token still
works there.
[RFC 6819 §5.1.5.2](https://www.rfc-editor.org/rfc/rfc6819.html#section-5.1.5.2)
gives the range "a few minutes" to "hours" by risk. Only Keycloak is
shorter.

### ID token: 10 minutes

Core sets no value, and notes that the ID token's expiry is unrelated to the
session between the RP and the OP
([§2](https://openid.net/specs/openid-connect-core-1_0.html#IDToken)). A
Client checks it once, on receipt, so minutes are enough. Sharing the access
token's value also gives one figure for how long a replaced key must stay
published. Logout accepts an expired ID token as a hint, so the short life
costs nothing there.

### Refresh Token Family: 30 days, no idle limit

[RFC 9700 §4.14.2](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.14.2)
says refresh tokens "SHOULD expire if the client has been inactive for some
time", and that the time "is at the discretion of the authorization server".
ASVS 10.4.8 (L2) requires "an absolute expiration, including if sliding
refresh token expiration is applied".

pulsar has the absolute limit, which Keycloak, Hydra, Dex, authentik and
Entra ID do not by default. It has no separate idle limit, and
`docs/requirements/rfc9700.md` records that as a departure (REQ-BCP-10). In
effect the gap is small: a family nobody uses still ends within 30 days,
which is the idle limit of Keycloak, Zitadel and Auth0. A shorter one would
end an abandoned token sooner, at the cost of a column written on each
refresh and one more way for a Client to lose access.

### Login Session: 30 minutes idle, 10 hours at most

[NIST SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html) asks for
an overall limit of at most 30 days at AAL1, which a password alone reaches,
and 24 hours at AAL2 with at most an hour idle. pulsar is inside both, and
equal to Keycloak. ASVS 7.1.1 (L2) wants the two limits documented and any
deviation from NIST justified; there is none to justify.

### A login or answer made for a request: 10 minutes

No specification sets this. It bounds how long a submitted login or consent page
counts for the request it was shown for. Since #122 only an answer of allow is
kept for that; one of deny goes to the Client at once. It is not how long the
page may stay open, which is what the nearest values elsewhere limit: Hydra
allows 30 minutes for the whole login and consent, and Keycloak 30 minutes for a
login with 5 for each action. pulsar's value only needs to cover reading the
consent page after a login, and a longer one would let an old login pass for the
new one that `prompt=login` asks for.

### Consent: no end, and no way to withdraw it

| Provider                                                                                                                               | How long a consent lasts                          | How it is withdrawn                        |
| -------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------- | ------------------------------------------ |
| [Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/docs/documentation/server_admin/topics/account.adoc)                       | No expiry in its table                            | By the user, in the Account Console        |
| [Hydra](https://github.com/ory/hydra/blob/v26.2.0/flow/consent_types.go)                                                               | As the consent app says; `0` means indefinitely   | By an administrator's API, with the tokens |
| [Dex](https://github.com/dexidp/dex/blob/v2.46.1/storage/storage.go)                                                                   | No expiry in its record                           | None found                                 |
| [Authelia](https://github.com/authelia/authelia/blob/v4.39.28/docs/content/configuration/identity-providers/openid-connect/clients.md) | Asks every time; 1 week if configured to remember | It expires; no other way was looked for    |
| [authentik](https://github.com/goauthentik/authentik/blob/version/2026.11.1/authentik/stages/consent/models.py)                        | 4 weeks                                           | By an API that deletes it                  |

No expiry is ordinary. The missing withdrawal is a gap, and it is about
tokens as much as Consents:

- Core §16.18: "The Authorization Server SHOULD provide a mechanism for the
  End-User to revoke Access Tokens and Refresh Tokens granted to a Client."
  `docs/requirements/` did not quote this clause, so the departure was not
  recorded. Since #123 it is, as REQ-CORE-70.
- ASVS 10.7.3 (L2) wants the user able to "review, modify, and revoke
  consents", and 10.4.9 (L2) to revoke refresh tokens in the server's own
  interface.
- ASVS 10.7.2 (L2) wants the consent page to show "the lifetime of these
  authorizations". pulsar's line for offline access said what it allows, not
  that it lasts up to 30 days. Since #123 it says both.

What limits the harm is what a Consent does. It only spares a signed-in
End-User the consent page, for a confidential Client and scopes they allowed
before. It never covers `offline_access`, which is asked every time, and a
public Client is always asked. What outlives the End-User's presence is the
Refresh Token Family, and that ends in 30 days. Today only the Client can
end it sooner, through the revocation endpoint. The operator can block it,
by removing the End-User or the Client from the registry, or end it by
editing the database.

### Signing keys: 2 minutes to start, 11 to leave

[Core §10.1.1](https://openid.net/specs/openid-connect-core-1_0.html#RotateSigKeys)
asks only that replaced keys stay published "for a reasonable period of
time". Both delays follow from other values: a reload interval plus the JWK
Set's cache lifetime before signing, and the token lifetime plus a reload
interval after. They need changing only if one of those does.

How often to rotate is the operator's choice, and `docs/operations.md`
suggests nothing. NIST gives a private signature key 1 to 3 years
([signing keys](signing-keys.md#guidance)); Keycloak suggests new keys every
three to six months.

### Client assertions: an hour ahead at most, once each

[RFC 7523 §3](https://www.rfc-editor.org/rfc/rfc7523.html#section-3) lets
the server refuse an `exp` "unreasonably far in the future" and gives no
figure.

| Provider                                                                                                                                      | Longest `exp`                        | Clock skew                                                                                                                                                      |
| --------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| pulsar                                                                                                                                        | 1 hour ahead                         | None on `exp`, 1 minute on `nbf`                                                                                                                                |
| [Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/services/src/main/java/org/keycloak/protocol/oidc/OIDCAdvancedConfigWrapper.java) | 60 seconds, per Client               | [15 seconds](https://github.com/keycloak/keycloak/blob/26.8.4/services/src/main/java/org/keycloak/authentication/authenticators/client/JWTClientValidator.java) |
| [Hydra](https://github.com/ory/hydra/blob/v26.2.0/fosite/client_authentication.go)                                                            | No limit found                       | None found                                                                                                                                                      |
| [Zitadel](https://github.com/zitadel/zitadel/blob/v4.23.2/internal/api/oidc/client.go)                                                        | Issued at most 1 hour ago            | [Set per Client, 5 seconds at most](https://github.com/zitadel/zitadel/blob/v4.23.2/internal/domain/application_oidc.go)                                        |
| [Auth0](https://auth0.com/docs/get-started/authentication-and-authorization-flow/authenticate-with-private-key-jwt)                           | 5 minutes; it recommends 1           | 10 seconds on `iat` and `nbf`, none on `exp`                                                                                                                    |
| [Okta](https://developer.okta.com/docs/api/openapi/okta-oauth/guides/client-auth/)                                                            | 1 hour ahead                         | None stated                                                                                                                                                     |
| [Entra ID](https://learn.microsoft.com/en-us/entra/identity-platform/certificate-credentials)                                                 | No limit; it advises 5 to 10 minutes | None stated                                                                                                                                                     |

Because pulsar accepts each assertion once and only for its own issuer, the hour
matters for an assertion stolen before it is used, and for how long a `jti` is
kept, which since #122 is a minute past the assertion's `exp`. A shorter limit
would be stricter; the hour is Okta's and Zitadel's too.

RFC 7523 §3 and
[RFC 9068 §4](https://www.rfc-editor.org/rfc/rfc9068.html#section-4) allow a
leeway for clock skew and require none; RFC 9068 says "usually no more than
a few minutes". pulsar gives `exp` none, here and at UserInfo, where it
compares its own clocks, which the key schedule already needs to agree
([ADR 0003](../adr/0003-signing-keys-generated-and-stored-encrypted.md)).
The cost falls on a Client whose clock runs behind by more than the life it
gives an assertion. The minute on `nbf` serves one whose clock runs ahead.

## What this means for pulsar

These were recommendations for the maintainer, not decisions.

**Change no value.** Each is within its specification. The most generous is
the minute allowed on a Client assertion's `nbf`, where the providers that
state a figure allow 5 to 15 seconds; it only lets an assertion be used a
minute early, and once.

**Write the reasons down**, in `docs/behavior.md`, one line each:

| Lifetime                 | Reason to record                                                                                                                                             |
| ------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Code, 60 s               | Below RFC 6749's 10 minutes; ASVS 10.4.3's limit for L3                                                                                                      |
| Access token, 10 min     | A Resource Server cannot learn of a revocation, so this is how long one takes to act (Core §16.18)                                                           |
| ID token, 10 min         | Checked once on receipt; the same value keeps one figure for retiring keys                                                                                   |
| Refresh family, 30 days  | An absolute end, so offline access never outlasts one decision by more; also the usual idle limit                                                            |
| Login Session            | Within NIST's limits for AAL2, with no deviation to justify (ASVS 7.1.1); Keycloak's defaults                                                                |
| Login or answer of allow | Time to read the consent page, short enough that an old login cannot pass for a new one                                                                      |
| Consent, no end          | It only spares a signed-in End-User a page; offline access is always asked again                                                                             |
| Signing key schedule     | Derived from the reload interval, the JWK Set's cache lifetime and the token and session lifetimes                                                           |
| Client assertion, 1 h    | Bounds how long a `jti` is kept; each assertion is accepted once                                                                                             |
| Clock skew               | `exp` gets none, so a `jti` is needed only until its assertion expires, plus a margin for replicas whose clocks differ; `nbf` gets a minute for a fast clock |

Add the three missing rows to its table at the same time.

**Record the missing withdrawal, and do not build a page for it.** Quote Core
§16.18 in `docs/requirements/` with a departure note, and add a line to
`AGENTS.md`'s "Deliberately not doing": a page where an End-User reviews and
withdraws Consents and offline access, until a consumer needs one. Such a page
is an account console, close to the admin UI that table already rules out.
Done in #123.

**Say how long offline access lasts on the consent page**, by adding "for up
to 30 days" to the description of `offline_access` in
`internal/oidc/authorize.go`. It is one string and meets ASVS 10.7.2 for the
one authorization that outlives the session. Done in #123.

**Optional:** in `docs/operations.md`, suggest rotating the signing key at
least once a year, inside NIST's 1 to 3 years.

What would change this:

- A Client that keeps refresh tokens where they are often abandoned, such as
  on phones: add an idle limit, 14 days for instance, beside the 30 days.
- A Resource Server that cannot accept a 10-minute delay in revocation: that
  calls for introspection, not a shorter token.
- Clients refused for clock skew in practice: allow up to a minute on `exp`
  too, and keep each `jti` that much longer.
