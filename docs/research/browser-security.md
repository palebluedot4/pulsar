# Browser security: the pages, their headers and the Login Session

Surveyed 2026-12-23. It asks whether the pages pulsar serves (login, consent,
logout and the `form_post` page), the headers on its responses and its Login
Session follow current guidance, and what, if anything, should change. The
code decided these things in `internal/login/`, `internal/oidc/formpost.go`,
`internal/oidc/logout.go` and `internal/server/`, and no survey supported them
until now. #122 decided how a Login Session is stored, #123 decided the
headers, and #126 what the documentation says of the lifetimes and of HSTS.

The code was read at commit `452d652`; what #122 and #123 changed since is
noted where it applies. The guidance is RFC 9700, OWASP ASVS 5.0.0 (tag
`v5.0.0_release`, the latest stable version), the OWASP Cheat Sheet Series at
commit `43afc3e6`, NIST SP 800-63B-4, the cookie specification at
`draft-ietf-httpbis-rfc6265bis-22`, CSP Level 3 (Working Draft of 8 December 2026) and Go 1.27.5's `net/http`. Four providers were read in source: Keycloak
26.8.4, Authelia v4.39.28, Dex v2.46.1 and Zitadel v4.23.2. Anything not
confirmed is marked **UNVERIFIED**.

How much each source binds differs. RFC 9700 is pulsar's security baseline.
ASVS is not among the authorities `AGENTS.md` lists; it is the most precise
checklist for a web application, and its levels say how far to go: L1 is the
minimum, L3 the most. NIST's document binds United States federal services.

## What pulsar has today

| Matter               | Today                                                                                                                                                                                                                                                              |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Cookie               | `__Host-pulsar-session`, `Secure`, `HttpOnly`, `SameSite=Lax`, `Path=/`, with `Max-Age` and `Expires` of 10 hours, set only by a login; until #122, of 30 minutes, renewed by each request that loaded the session                                                 |
| Session              | In PostgreSQL, under a hash of the token; ends after 30 minutes idle and 10 hours at most; a new token at every login; the row deleted at logout                                                                                                                   |
| Page headers         | `Cache-Control: no-store`, `X-Frame-Options: DENY`, and a CSP of `default-src 'none'; frame-ancestors 'none'`, to which `form_post` adds the hash of its one script; since #123, also `base-uri 'none'`, a `Referrer-Policy` and `X-Content-Type-Options: nosniff` |
| Cross-origin posts   | Refused by `http.CrossOriginProtection` on the login, consent and logout forms                                                                                                                                                                                     |
| Redirects after post | 303                                                                                                                                                                                                                                                                |
| Token responses      | `Cache-Control: no-store`                                                                                                                                                                                                                                          |
| Login form           | `autocomplete="username"` and `autocomplete="current-password"`, a password field that allows pasting, one form that navigates when submitted                                                                                                                      |
| Not sent             | `Referrer-Policy`, `Strict-Transport-Security`, `Cross-Origin-Opener-Policy`, `Permissions-Policy`, CSP `base-uri`; `X-Content-Type-Options` except where `http.Error` sets it. Since #123 only the second to fourth are not                                       |

## Findings

### Logout could be undone by a request already in flight

Fixed in #122; this is what the survey found, and what changed.

ASVS 7.4.1 (L1) requires that after logout "the application disallows any
further use of the session"
([V7](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x16-V7-Session-Management.md)).
OWASP's session cheat sheet names the case that breaks it: "This also applies
to IDs issued by renewal or session-save operations already in progress during
logout."
([Session Management](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Session_Management_Cheat_Sheet.md))

pulsar did not meet this. Every request that loaded a Login Session saved it
again, to move its idle expiry, and `CommitLoginSession` in
`internal/login/queries.sql` was an `INSERT … ON CONFLICT DO UPDATE`. If a
logout deleted the row between another request's load and its save, the save
inserted it again.

A test written for this survey, in a copy of the repository, showed it. An
authorization request with `prompt=none` was held waiting on the `consents`
table while the same browser confirmed a logout. The logout page said "You are
signed out.", and the cookie then signed no one in. When the held request
finished, the same cookie signed the End-User in again. An attacker could not
cause this without the cookie; the harm was that an End-User told they were
signed out might not be, for up to 30 minutes idle or 10 hours in all.

Login deleted the old token's row the same way, so a request in flight should
have restored that one too, against ASVS 7.2.4 (L1). This was inferred from
the same query, not tested.

Since #122 only a login inserts a Login Session. Any other request updates the
one it read, and if no row changes, the request is answered, or started again,
as from a browser that is signed out. `TestLoginSessionEndsDuringRequest` in
`internal/server/` ends a Login Session while each of six requests uses it.

### Three headers ASVS asks for were missing

Added in #123, with the values recommended below.

These are from ASVS
[V3](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x12-V3-Web-Frontend-Security.md),
all L2. No RFC in scope requires them.

- **`base-uri 'none'`** (3.4.3). `default-src` does not cover it: it is the
  fallback of the directives that fetch, and `base-uri` is not one
  ([CSP3](https://www.w3.org/TR/2026/WD-CSP3-20261208/)). The requirement's
  `object-src 'none'` is covered.
- **`X-Content-Type-Options: nosniff`** on every response (3.4.4). Keycloak,
  Authelia and Zitadel send it.
- **A referrer policy** (3.4.5). RFC 9700 §4.2.4 also suggests one against
  leaks of codes and `state`, without a normative keyword
  ([RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.2.4)).
  Its SHOULD NOT, on third-party resources and external links, pulsar meets.

The value of the referrer policy matters, because it also decides the `Origin`
header. Under `no-referrer` a browser sends `Origin: null` with a form post
that is not a CORS request, and under `same-origin` it does so when the post
is cross-origin
([Fetch](https://fetch.spec.whatwg.org/#append-a-request-origin-header)). On
the `form_post` page either would hide pulsar's origin from the Client, which
could then not list it as trusted. On pulsar's own forms, `no-referrer` would
have `CrossOriginProtection` refuse a browser that sends no `Sec-Fetch-Site`.
`strict-origin-when-cross-origin` has neither effect, is what OWASP's
[HTTP Headers cheat sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/HTTP_Headers_Cheat_Sheet.md)
recommends, and is what browsers that follow the
[specification](https://www.w3.org/TR/referrer-policy/) do by default, so
sending it changes nothing but relying on that default. Authelia sends the
same value; Keycloak sends `no-referrer`, and Zitadel `same-origin`.

### HSTS belongs to whoever serves the host over TLS

ASVS 3.4.1 (L1) wants `Strict-Transport-Security` on all responses, for at
least a year. RFC 9700 does not mention it. RFC 6797 forbids sending it over
plain HTTP (§7.2) and applies it to the whole host, whatever the port (§8.3)
([RFC 6797](https://www.rfc-editor.org/rfc/rfc6797.html)).

pulsar can serve TLS itself or stand behind a proxy that does, and in the
second case it sees only HTTP. A year's policy sent by a reference
implementation run on `localhost` would also force every other local service
in that browser to HTTPS. The providers divide: Keycloak and Zitadel send it
by default, Dex only if configured, and none was found in Authelia's Go source.

It matters beyond its own requirement. For a browser without `Sec-Fetch-Site`,
`CrossOriginProtection` compares only hosts, so it cannot tell `http://` from
`https://` on the same host, and Go's documentation names HSTS as the
mitigation ([net/http](https://pkg.go.dev/net/http#CrossOriginProtection)).

### Cross-origin protection by Fetch Metadata is sound

OWASP's
[CSRF cheat sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.md)
accepts Fetch Metadata with a fallback to `Origin`, and names Go's type. It
meets ASVS 3.5.1 (L1). Its limits, from Go's documentation and source:

- It always allows GET, HEAD and OPTIONS, so those must change nothing that
  matters. pulsar's logout by GET only asks for confirmation.
- It allows a request with neither `Sec-Fetch-Site` nor `Origin`, taking it
  not to come from a browser.
- It refuses `same-site` as well as `cross-site`, which is what pulsar wants.
- CVE-2025-47910 concerned only bypass patterns, which pulsar does not use,
  and was fixed in Go 1.25.1 ([GO-2025-3955](https://pkg.go.dev/vuln/GO-2025-3955)).

NIST §5.1 says a POST "SHALL contain a session identifier that the RP SHALL
verify to protect against cross-site request forgery (CSRF)"
([SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html)). pulsar does
not do that, and is not a federal service.

### Lifetimes are conventional, but the reason is not written down

| Source                                    | Idle                    | Overall                  |
| ----------------------------------------- | ----------------------- | ------------------------ |
| pulsar                                    | 30 minutes              | 10 hours                 |
| NIST AAL1, which a password alone reaches | optional                | SHOULD, 30 days at most  |
| NIST AAL2                                 | SHOULD, 1 hour at most  | SHOULD, 24 hours at most |
| Keycloak                                  | 30 minutes              | 10 hours                 |
| Authelia, without "remember me"           | 5 minutes               | 1 hour                   |
| Dex                                       | 1 hour                  | 24 hours                 |
| Zitadel, how long a password check counts | not a session idle time | 240 hours                |

The sources are [NIST](https://pages.nist.gov/800-63-4/sp800-63b.html),
[Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/server-spi-private/src/main/java/org/keycloak/models/Constants.java),
[Authelia](https://github.com/authelia/authelia/blob/v4.39.28/internal/configuration/schema/session.go),
[Dex](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/config.go) and
[Zitadel](https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml).

pulsar is stricter than NIST asks even at AAL2, and equal to Keycloak. ASVS
7.1.1 and 7.1.2 (L2) ask that the limits be documented with their reasons, and
that the number of concurrent sessions be too. `docs/behavior.md` gives the
values without a reason, and nothing says that concurrent Login Sessions are
unlimited.

### The cookie outlives the browser

pulsar never sets scs's `Cookie.Persist`, whose default is true, so the cookie
carries `Max-Age` and survives closing the browser: for up to 30 minutes when
surveyed, and 10 hours since #122, although the Login Session behind it still
ends after 30 minutes idle. NIST
§5.1 says session secrets used as bearer tokens "SHOULD NOT be persistent",
and OWASP's session cheat sheet agrees where a login need not outlast the
browser. NIST §5.1.1 also says that cookies "SHOULD be tagged to expire at or
soon after the session's validity period", which `Max-Age` does. The two pull
apart. Keycloak and Dex set no `Max-Age` unless the End-User asks to be
remembered.

The rest of the cookie meets every source: `__Host-`, `Secure`, `HttpOnly` and
`Path=/` (ASVS 3.3.1 to 3.3.4, NIST §5.1.1). `SameSite=Strict` would withhold
it from the navigation that brings an authorization request from a Client on
another site. The specification,
[rfc6265bis](https://datatracker.ietf.org/doc/draft-ietf-httpbis-rfc6265bis/),
is in the RFC Editor's final review and not yet an RFC, so cite the draft.

### Headers and controls to leave out

- **`form-action`.** pulsar's forms post to pulsar, which redirects on to the
  Client. Whether `form-action` applies to that redirect is still open
  ([webappsec-csp#8](https://github.com/w3c/webappsec-csp/issues/8)), and
  [MDN's compatibility data](https://github.com/mdn/browser-compat-data/blob/main/http/headers/Content-Security-Policy.json)
  has Chrome and Safari blocking it and Firefox not. `'self'` could therefore
  break logins. Zitadel's default policy omits it too.
- **`Cross-Origin-Opener-Policy`** (ASVS 3.4.8, L3). It severs the link
  between a page and its opener
  ([MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cross-Origin-Opener-Policy)),
  which would break a Client that opens the authorization request in a popup.
- **`Permissions-Policy`.** ASVS has no requirement for it, and the pages load
  nothing that could use a browser feature.
- **Framing by chosen origins.** RFC 9700 §4.16 says servers "SHOULD allow
  administrators to configure allowed origins for particular clients". pulsar
  lets no origin frame it, which is stricter; no Client here needs a frame.
  #123 recorded this as a departure (REQ-BCP-28).
- **CSP reporting** (3.4.7, L3). It needs a collector.
- **A button that shows the password.** NIST §3.1.1.2 says verifiers "SHOULD
  offer" it; it needs a script on a page whose policy allows none.

## What this means for pulsar

These were recommendations for the maintainer, not decisions. Nothing here
breaks a MUST of RFC 9700: its §4.16 on clickjacking and §4.12 on 307
redirects are both met.

**Fix, because an ASVS requirement is not met:**

1. **Make logout final** (7.4.1, L1). Insert a Login Session only at login,
   when its token is new, and save an existing one with an `UPDATE`. If that
   changes no row, the session has ended: send no cookie. It touches
   `internal/login/store.go`, `queries.sql` and `login.go`, and wants a test
   that holds a request in flight across a logout, and across a login. Done
   in #122, which goes further: only a login sets the cookie, and only a
   logout removes it.
2. **Send the three headers** (3.4.3 to 3.4.5, L2): `base-uri 'none'` in both
   policies, `Referrer-Policy: strict-origin-when-cross-origin` on the pages,
   and `nosniff` on every response, from one wrapper in `internal/server/`.
   The tests there that compare whole policies change with them. Done in
   #123.
3. **Write down what is already decided** (7.1.1, 7.1.2, L2; 3.4.1, L1): in
   `docs/behavior.md`, why 30 minutes and 10 hours, and that concurrent Login
   Sessions are not limited; in `docs/operations.md`, that whoever terminates
   TLS should send HSTS, and that pulsar does not. Done in #126.

**Optional hardening:**

- Set `Cookie.Persist` to false. It is one line and follows Keycloak and Dex;
  the server enforces both limits either way. Closing the browser then ends
  the login, except where the browser restores its session.
- Link to logout from the "Signed in as" page (ASVS 7.4.4, L2).

**Leave as it is:** the cookie's name and attributes, the lifetimes, the new
token at login, `CrossOriginProtection` instead of tokens in forms,
`X-Frame-Options` beside `frame-ancestors` (ASVS 3.4.6 calls it obsolete, but
RFC 9700 §4.16 has CSP combined with other defenses), the caching headers and
the login form.

ASVS also asks for screens where users and administrators see and end sessions
(7.4.5, 7.5.2, L2). `AGENTS.md` rules out an admin UI, so these stay unmet by
choice.

**What would change this:** a real deployment, which would settle who sends
HSTS; CSP deciding that `form-action` ignores redirects; or adopting ASVS as an
authority, which would call for requirement IDs rather than this list.
