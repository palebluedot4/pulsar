---
checked: 2026-12-23
decides:
  - internal/securitylog/securitylog.go
  - docs/operations.md
  - docs/scope.md
---

# Logging: what pulsar records, and what an OpenID Provider should

Surveyed 2026-12-23. It asks what pulsar logs, whether that is safe, which
security events an OpenID Provider should record, and whether metrics or
tracing belong in a reference implementation that is not deployed. No survey
had asked: the log calls were written as the code needed them.

The answer: log a short, fixed list of security events with `log/slog`, test
that no secret is logged, and leave out an access log, request IDs, the remote
address, metrics and tracing. #127 did all of it, and
[operations.md](../operations.md#logs) lists what pulsar logs now. What this
survey says of pulsar is of commit `452d652`, before that.

The guidance is RFC 6749, RFC 9700 and RFC 6819, OWASP ASVS 5.0.0 (tag
`v5.0.0_release`), OWASP's Logging and Logging Vocabulary cheat sheets at
commit `43afc3e6`, NIST SP 800-63B-4 and SP 800-92, and Go's `log/slog`. Five
providers were read in source: Keycloak 26.8.4, Ory Hydra v26.2.0, Zitadel
v4.23.2, Authelia v4.39.28 and Dex v2.46.1. Anything not confirmed is marked
**UNVERIFIED**.

## What pulsar logged

`cmd/pulsar/main.go` made one `slog.JSONHandler` on standard output, at Info,
for lifecycle lines, failures of pulsar's own and `net/http`'s errors. No
security event was logged, not even a code or a refresh token presented twice,
on which `internal/oidc/token.go` revoked every token that descends from the
code, silently.

No call passed a code, token, password, secret, cookie or URL query, but no
test checked that. A PostgreSQL error prints its severity, message and
SQLSTATE, not the detail that holds a row's values
([pgx](https://github.com/jackc/pgx/blob/v5.13.0/pgconn/errors.go)).

## Findings

### The OAuth specifications ask for care, not for logs

Neither RFC 6749 nor RFC 9700 requires a server to log anything. Where they
mention logs, it is as a place secrets leak from: RFC 9700 §3 has an attacker
who reads URLs "stored/logged by browsers (history), proxy servers, and
operating systems"
([RFC 9700](https://www.rfc-editor.org/rfc/rfc9700.html#section-3)). RFC 6819,
which is informational, says the same of the token (§4.6.7) and warns in
§4.4.1.1 that "Web server request logs commonly include query parameters on
requests" ([RFC 6819](https://www.rfc-editor.org/rfc/rfc6819.html)). So an
access log that records URLs is a hazard here: authorization requests carry
`state`, `nonce` and `login_hint`, and redirects to the Client carry the code.

### ASVS does ask, at level 2

From [V16](https://github.com/OWASP/ASVS/blob/v5.0.0_release/5.0/en/0x25-V16-Security-Logging-and-Error-Handling.md).
All of these are L2; the chapter has no L1 requirement.

| Requirement                                                          | pulsar then                                               |
| -------------------------------------------------------------------- | --------------------------------------------------------- |
| 16.1.1 an inventory of what is logged                                | Not met: nothing in `docs/` lists it                      |
| 16.2.1 when, where, who and what in each entry                       | Partly: no Client or End-User on an error                 |
| 16.2.2 UTC or an explicit offset; 16.2.4 a common format             | Met: RFC 3339 times, JSON                                 |
| 16.2.5 no credentials; session tokens only hashed or masked          | Met; tested only for `PULSAR_SECRET`                      |
| 16.3.1 "all authentication operations are logged", successful or not | **Not met**, for End-Users and Clients                    |
| 16.3.2 failed authorization attempts                                 | **Not met**                                               |
| 16.3.3 attempts to bypass controls                                   | **Not met**: replay, throttling and cross-origin refusals |
| 16.3.4 unexpected errors; 16.5.1 a generic message to the user       | Met                                                       |
| 16.4.1 encoding against log injection                                | Met: `JSONHandler` escapes what it writes                 |
| 16.4.2, 16.4.3 protecting logs and sending them elsewhere            | The operator's                                            |

ASVS is not among the specifications in scope, so an unmet requirement
here is a gap against good practice, not against pulsar's own rules.

OWASP's
[Logging cheat sheet](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Logging_Cheat_Sheet.md)
names the same events, and adds key rotation and consent. It excludes session
identifiers, access tokens, passwords and secrets, and warns that "a blind
checklist approach can lead to unnecessary "alarm fog"". Its
[vocabulary](https://github.com/OWASP/CheatSheetSeries/blob/43afc3e6/cheatsheets/Logging_Vocabulary_Cheat_Sheet.md)
offers event names, `authn_token_reuse` among them.

NIST adds little. SP 800-63B-4 sets no logging requirement for these events.
[SP 800-92](https://csrc.nist.gov/pubs/sp/800/92/final) (2006) is about an
organization's log management, and its revision is still
[a draft of October 2023](https://csrc.nist.gov/pubs/sp/800/92/r1/ipd).

### What five providers record

| Provider | Login                                                            | Codes and tokens                                                                                | Metrics and tracing         |
| -------- | ---------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | --------------------------- |
| Keycloak | Event for each; failures logged at `warn`, successes at `debug`  | Events for code exchange, refresh, Client login, consent and logout, each with an error variant | Not read                    |
| Dex      | Success at Info with user, email and groups                      | Refresh token claimed twice at Error; a replayed code not logged                                | Separate telemetry listener |
| Authelia | Failure at Error with the username; success at Debug             | Failures at Error, successes at Debug with the Client                                           | Optional metrics            |
| Hydra    | Login and consent, accepted or rejected, as OpenTelemetry events | Issue, exchange error and revocation, as OpenTelemetry events                                   | The events are trace events |
| Zitadel  | Password check succeeded or failed, stored as domain events      | Tokens added, renewed and revoked, stored as domain events                                      | Exporters default to none   |

Sources:
[Keycloak](https://github.com/keycloak/keycloak/blob/26.8.4/services/src/main/java/org/keycloak/events/log/JBossLoggingEventListenerProviderFactory.java),
Dex ([login](https://github.com/dexidp/dex/blob/v2.46.1/server/authflow/finalize.go),
[refresh](https://github.com/dexidp/dex/blob/v2.46.1/server/tokens/refresh_lookup.go)),
[Authelia](https://github.com/authelia/authelia/blob/v4.39.28/internal/handlers/response.go),
[Hydra](https://github.com/ory/hydra/blob/v26.2.0/x/events/events.go), and
Zitadel
([passwords](https://github.com/zitadel/zitadel/blob/v4.23.2/internal/repository/user/human_password.go),
[tokens](https://github.com/zitadel/zitadel/blob/v4.23.2/internal/repository/oidcsession/oidc_session.go),
[defaults](https://github.com/zitadel/zitadel/blob/v4.23.2/cmd/defaults.yaml)).

All five record logins and refused or revoked tokens somewhere. They disagree
on the level of a success, and on personal data: Dex writes the email address
and groups, and has an option to leave fields out. Hydra redacts the query and
sensitive headers of the requests it logs unless `log.leak_sensitive_values`
is set
([helper.go](https://github.com/ory/hydra/blob/v26.2.0/oryx/logrusx/helper.go)).

### What must never be logged

From the sources above, applied to what pulsar handles: authorization codes,
access, refresh and ID tokens (an `id_token_hint` too), Client secrets and
assertions, passwords, the session cookie, `code_verifier`, `state`, `nonce`,
and the raw query or body of any request.

Two values need more thought.

- **The username as typed.** People type passwords into that field. pulsar
  already stores login attempts only under an HMAC for that reason
  ([login-throttling.md](login-throttling.md)); a log line with the username
  would undo it. Log the Subject if the username belongs to an End-User, and
  otherwise only that it belongs to none.
- **The remote address.** It is personal data in some jurisdictions, and
  behind a proxy it is the proxy's. pulsar has no trusted proxy setting
  ([ADR 0005](../adr/0005-logins-throttled-per-end-user-by-delay.md)), so
  only the TCP peer is known, and a forwarded header must not be believed.

A `client_id` is safe once it is known to be registered. Before that it is the
caller's text; JSON keeps it from forging a line, but it says nothing useful.

### log/slog is enough

It has levels, typed attributes, JSON that escapes, and `LogValuer`, which its
documentation offers to redact secrets ([log/slog](https://pkg.go.dev/log/slog)).
Constant messages with the variable parts as attributes keep events countable.
Dex uses it too, and adds a request ID with a small `slog.Handler` that reads
the request's context
([logger.go](https://github.com/dexidp/dex/blob/v2.46.1/cmd/dex/logger.go)).

A request ID would tie several lines of one request together. A failed request
logged one line, so there was nothing to tie. If one is added, pulsar should
make it, not accept one from the caller.

### Metrics and tracing are out of proportion

ASVS's logging chapter asks for neither. Zitadel's exporters are off by
default, Authelia's metrics are optional, and Dex keeps its own on a separate
listener. They answer questions about load, latency and calls between services,
and pulsar has no load, no operator and one dependency, PostgreSQL. OpenTelemetry would add
several modules to a program that prefers the standard library. An event logged
as JSON can be counted later without changing pulsar.

## What was recommended

No clause of a specification in scope was broken; the gaps were against ASVS
16.1.1 and 16.3.1 to 16.3.3, all L2.

**Log a short, fixed list of security events**, most useful first: reuse of a
code or a refresh token, failed Client authentication, failed and throttled
logins and refused cross-origin forms, at Warn; logins, logouts, consents,
tokens issued and revoked and a changed signing key, at Info. The first two
matter most: they are the only evidence that a credential was stolen. A
legitimate Client that retries causes them too, which is a reason for Warn and
not Error. An access token is named by its `jti`, an identifier and not the
token.

**Test that no secret is logged**, by running the flows and their failures and
looking for every value they used. This guards 16.2.5 whatever is logged.

**Rejected:**

- An access log: it would repeat the proxy's, and invites the query in.
- A request ID, until an operator needs to tie the lines of one request
  together.
- The remote address, until there is a trusted proxy setting.
- Metrics and tracing, until pulsar is deployed or an operator needs them.

**What would change this:** a deployment would make the events necessary rather
than advisable, and bring back the address and the request ID.
