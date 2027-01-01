---
checked: 2026-12-23
decides:
  - internal/server/server.go
  - internal/login/login.go
---

# Browser security: the pages, their headers and the Login Session

Surveyed 2026-12-23. It asks whether the pages pulsar serves (login, consent,
logout and the `form_post` page), the headers on its responses and its Login
Session follow current guidance.

The answer: they do, after two fixes. #122 made a logout final, and #123 added
three headers. #126 wrote down the reasons for the lifetimes and who should
send HSTS. The rest was sound and stays as it is.

The code was read at commit `452d652`. The guidance is RFC 9700, OWASP ASVS
5.0.0 (tag `v5.0.0_release`), the OWASP Cheat Sheet Series at commit
`43afc3e6`, NIST SP 800-63B-4, the cookie specification at
`draft-ietf-httpbis-rfc6265bis-22`, CSP Level 3 (Working Draft of 8 December 2026) and Go 1.27.5's `net/http`. Four providers were read in source: Keycloak
26.8.4, Authelia v4.39.28, Dex v2.46.1 and Zitadel v4.23.2.

How much each source binds differs. RFC 9700 is pulsar's security baseline,
and nothing found broke a MUST of it. ASVS is not among the
specifications in scope; it is the most precise checklist for a web application, and
its levels say how far to go: L1 is the minimum, L3 the most. NIST's document
binds United States federal services.

## Logout is final

ASVS 7.4.1 (L1) requires that after logout "the application disallows any
further use of the session"
([V7](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x16-V7-Session-Management.md)).
OWASP's session cheat sheet names the case that breaks it: "This also applies
to IDs issued by renewal or session-save operations already in progress during
logout."
([Session Management](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Session_Management_Cheat_Sheet.md))

pulsar did not meet this. Every request that loaded a Login Session saved it
again with an `INSERT … ON CONFLICT DO UPDATE`, so a request in flight across
a logout restored the row the logout had deleted, and the same cookie signed
the End-User in again. A test written for this survey showed it.

Since #122 only a login inserts a Login Session. Any other request updates the
one it read, and if no row changes, the request is answered, or started again,
as from a browser that is signed out. The
`TestLoginSessionEndsDuring…` tests in `internal/server/` end a Login Session
while each of six requests uses it.

## The headers

These are from ASVS
[V3](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x12-V3-Web-Frontend-Security.md),
all L2. No RFC in scope requires them.

- **`base-uri 'none'`** (3.4.3). `default-src` does not cover it: it is the
  fallback of the directives that fetch, and `base-uri` is not one
  ([CSP3](https://www.w3.org/TR/2026/WD-CSP3-20261208/)).
- **`X-Content-Type-Options: nosniff`** on every response (3.4.4). Keycloak,
  Authelia and Zitadel send it.
- **A referrer policy** (3.4.5). RFC 9700 §4.2.4 also suggests one against
  leaks of codes and `state`, without a normative keyword
  ([RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html#section-4.2.4)).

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
[specification](https://www.w3.org/TR/referrer-policy/) do by default.
Authelia sends the same value; Keycloak sends `no-referrer`, and Zitadel
`same-origin`.

`X-Frame-Options` stays beside `frame-ancestors`: ASVS 3.4.6 calls it
obsolete, but RFC 9700 §4.16 has CSP combined with other defenses.

## HSTS belongs to whoever serves the host over TLS

ASVS 3.4.1 (L1) wants `Strict-Transport-Security` on all responses, for at
least a year. RFC 9700 does not mention it. RFC 6797 forbids sending it over
plain HTTP (§7.2) and applies it to the whole host, whatever the port (§8.3)
([RFC 6797](https://www.rfc-editor.org/rfc/rfc6797.html)).

pulsar can serve TLS itself or stand behind a proxy that does, and in the
second case it sees only HTTP. A year's policy sent by a reference
implementation run on `localhost` would also force every other local service
in that browser to HTTPS. The providers divide: Keycloak and Zitadel send it
by default, Dex only if configured, and none was found in Authelia's Go source.
So pulsar does not send it, and `docs/operations.md` says who should.

It matters beyond its own requirement. For a browser without `Sec-Fetch-Site`,
`CrossOriginProtection` compares only hosts, so it cannot tell `http://` from
`https://` on the same host, and Go's documentation names HSTS as the
mitigation ([net/http](https://pkg.go.dev/net/http#CrossOriginProtection)).

## Cross-origin protection by Fetch Metadata

OWASP's
[CSRF cheat sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.md)
accepts Fetch Metadata with a fallback to `Origin`, and names Go's type. It
meets ASVS 3.5.1 (L1). Its limits, from Go's documentation and source:

- It always allows GET, HEAD and OPTIONS, so those must change nothing that
  matters. pulsar's logout by GET only asks for confirmation.
- It allows a request with neither `Sec-Fetch-Site` nor `Origin`, taking it
  not to come from a browser.
- It refuses `same-site` as well as `cross-site`, which is what pulsar wants.

NIST §5.1 says a POST "SHALL contain a session identifier that the RP SHALL
verify to protect against cross-site request forgery (CSRF)"
([SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html)). pulsar does
not do that, and is not a federal service.

## The Login Session's cookie and limits

The cookie is `__Host-pulsar-session`, `Secure`, `HttpOnly`, `SameSite=Lax` and
`Path=/`, which meets every source (ASVS 3.3.1 to 3.3.4, NIST §5.1.1).
`SameSite=Strict` would withhold it from the navigation that brings an
authorization request from a Client on another site. The specification,
[rfc6265bis](https://datatracker.ietf.org/doc/draft-ietf-httpbis-rfc6265bis/),
was in the RFC Editor's final review and not yet an RFC.

It carries `Max-Age`, since #122 of 10 hours, and so survives closing the
browser, although the Login Session behind it still ends after 30 minutes
idle. NIST §5.1 says session secrets used as bearer tokens "SHOULD NOT be
persistent", and §5.1.1 that cookies "SHOULD be tagged to expire at or soon
after the session's validity period". The two pull apart. Keycloak and Dex set
no `Max-Age` unless the End-User asks to be remembered. Setting scs's
`Cookie.Persist` to false would follow them, and was left as optional: the
server enforces both limits either way.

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
that the number of concurrent sessions be too; `docs/behavior.md` does since
#126.

## Left out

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
  lets no origin frame it, which is stricter; REQ-BCP-28 records it as a
  departure.
- **CSP reporting** (3.4.7, L3). It needs a collector.
- **A button that shows the password.** NIST §3.1.1.2 says verifiers "SHOULD
  offer" it; it needs a script on a page whose policy allows none.
- **Screens where users and administrators see and end sessions** (7.4.5,
  7.5.2, L2). `docs/scope.md` rules out an admin UI.

**What would change this:** a real deployment, which would settle who sends
HSTS; CSP deciding that `form-action` ignores redirects; or adopting ASVS as an
authority, which would call for requirement IDs rather than this list.
