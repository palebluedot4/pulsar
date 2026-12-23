# Rechecking the UNVERIFIED claims that something rests on

Surveyed 2026-12-03, and kept as the record of that day; what has been
settled since is listed under [Rechecked 2026-12-23](#rechecked-2026-12-23).
Line numbers and counts below are those of 2026-12-03. The surveys in this
directory, written 2026-11-04 to 2026-11-11, carry 112 lines marked
UNVERIFIED (`grep -n UNVERIFIED docs/research/*.md`). This survey triages
the 87 outside `code-review-tools.md`, which is covered separately with
Claude Code's bundled `/code-review` and `/security-review`, and rechecks at
a primary source each claim that an ADR, a decision recorded in a survey
("Decided", "What pulsar takes from this", "What this means for pulsar",
"Conclusion"), a user-facing document, a requirement note or the code relies
on. Sources were read on 2026-12-03:

- Keycloak at tag `26.8.2`, commit
  `e514445f9dcdabc5bdcf67cab56c1e49655de067`, the release the earlier
  surveys read; its release blog for 26.0.0 and its caching guide.
- The OpenID conformance suite's `pom.xml` at `release-v5.3.4`, commit
  `23353b36957d6466010de767c812d2c91ed37638`; the `spring-boot-dependencies`
  4.0.7 POM, which manages the versions of the `spring-boot-starter-parent`
  4.0.7 that `pom.xml` names as parent; and the HtmlUnit 4.17.0 source JAR,
  the last two from Maven Central.
- Zitadel at tag `v4.20.2`, commit
  `dce17d591309b1c0cdfb6c6718ec6cfada05eb7d`: its API definitions under
  `proto/zitadel/` and `internal/command/project_application_oidc.go`.
- Ory's and Dex's storage documentation; Auth0's Management API
  reference; the MCP authorization specification, revision 2026-07-28;
  Claude Code's headless and Agent SDK TypeScript documentation, which
  carry no version, as served on 2026-12-03.

Paths in a source column are relative to that repository at the commit
above. GitHub's raw file host, GitLab and Maven Central were reached through
the proxy once each was declared for the command; nothing was refused.

"Corrected" below means that the survey's text has to change, including
where it left a question open that the source now answers. "Still
UNVERIFIED" means that the source narrowed the claim without settling it.

## Load-bearing claims

| Where                                                                   | Claim                                                                                                                                  | What rests on it                                                                                                                                                                                                                                   | Result                      | What the source shows                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | Source                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
| ----------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `shared-state.md:11`                                                    | Keycloak uses no Redis; user sessions are persisted in its database by default since Keycloak 26, with embedded Infinispan as a cache. | The survey's Conclusion, "No surveyed provider requires Redis", and through it ADR 0004.                                                                                                                                                           | Confirmed                   | The 26.0.0 release post: "In Keycloak 26, this feature is enabled by default. This means that all user sessions are persisted in the database by default." The caching guide: Keycloak's cache is "built on top of Infinispan"; "User sessions, client sessions, offline user sessions, and offline client sessions are stored in the database", and the embedded caches "are used to cache this data in memory". Neither page mentions Redis.                                                                                                                                                                                                                                                                                                                 | <https://www.keycloak.org/2024/10/keycloak-2600-released>, <https://www.keycloak.org/server/caching>                                                                                                                                                                                                                                                                                                                                                                                        |
| `shared-state.md:12`                                                    | Ory Hydra and Dex use no Redis.                                                                                                        | The same Conclusion and ADR 0004.                                                                                                                                                                                                                  | Confirmed                   | Ory's storage section lists PostgreSQL, MySQL and CockroachDB as "fully supported", YugabyteDB in Ory Enterprise License images, and SQLite, which "must not be used in a production deployment". Dex's storage page lists etcd, Kubernetes custom resources, and SQLite3, Postgres and MySQL. Neither page mentions Redis.                                                                                                                                                                                                                                                                                                                                                                                                                                    | <https://www.ory.com/docs/self-hosted/deployment>, <https://dexidp.io/docs/configuration/storage/>                                                                                                                                                                                                                                                                                                                                                                                          |
| `userinfo-and-claims.md:86`                                             | That Keycloak's detaching of the client session, on a code redeemed twice, invalidates its tokens is inferred, not traced.             | The survey's "Every open-source provider revokes, by keying the tokens a code issues to one identifier taken from the code" (lines 93 and 94), and the note on REQ-OAUTH-29 in `docs/requirements/rfc6749.md`, lines 166 to 168, which repeats it. | Confirmed                   | On an illegal code, `AuthorizationCodeGrantType.java` calls `detachFromUserSession()` on the code's client session, after rollback, then answers `invalid_grant` "Code not valid". The adapter removes the client session (`AuthenticatedClientSessionAdapter.java`, `detachFromUserSession`). Afterwards UserInfo finds no session: `UserSessionUtil.findValidSessionForAccessToken` looks the session up with `getUserSessionIfClientExists`, which `UserSessionProvider.java` defines as requiring `getAuthenticatedClientSessionByClient(clientUUID) != null`. A refresh fails in `TokenManager.validateToken` with `invalid_grant`, "Session doesn't have required client". A JWT that a Resource Server verifies itself is not affected, as with pulsar. | `https://github.com/keycloak/keycloak/blob/26.8.2/` + `services/src/main/java/org/keycloak/protocol/oidc/grants/AuthorizationCodeGrantType.java`, `model/infinispan/src/main/java/org/keycloak/models/sessions/infinispan/AuthenticatedClientSessionAdapter.java`, `services/src/main/java/org/keycloak/services/util/UserSessionUtil.java`, `server-spi/src/main/java/org/keycloak/models/UserSessionProvider.java`, `services/src/main/java/org/keycloak/protocol/oidc/TokenManager.java` |
| `logout-revocation-resources.md:58`                                     | Whether HtmlUnit enforces CSP is unknown.                                                                                              | The Form Post decision (lines 471 to 475), which says it is unknown; `conformance/README.md`, lines 48 to 50, which says the page's script submits the form under the suite's HtmlUnit.                                                            | Corrected                   | The suite's `pom.xml` takes `org.htmlunit:htmlunit` without a version and has `spring-boot-starter-parent` 4.0.7 as parent, whose dependencies POM sets `htmlunit.version` to 4.17.0. In HtmlUnit 4.17.0, `Content-Security-Policy` is read in one place, `WebClient.java`, to refuse a page loaded into a frame whose `frame-ancestors` forbids it; no other file reads the header or the CSP library. So HtmlUnit does not apply `script-src`, and the page's script runs whatever the policy says.                                                                                                                                                                                                                                                          | `https://gitlab.com/openid/conformance-suite/-/raw/release-v5.3.4/pom.xml`, `https://repo1.maven.org/maven2/org/springframework/boot/spring-boot-dependencies/4.0.7/spring-boot-dependencies-4.0.7.pom`, `https://repo1.maven.org/maven2/org/htmlunit/htmlunit/4.17.0/htmlunit-4.17.0-sources.jar` (`org/htmlunit/WebClient.java`, `org/htmlunit/HttpHeader.java`)                                                                                                                          |
| `logout-revocation-resources.md:454`                                    | That MCP clients never send two `resource` values is unverified.                                                                       | The Resource Indicators decision, "A request carries at most one `resource`" (line 556), and README.md's "One `resource` per request" for RFC 8707, beside AGENTS.md's scope of "MCP authorization beyond RFC 8707".                               | Still UNVERIFIED (narrowed) | The specification has the client send one value: the `resource` parameter "**MUST** identify the MCP server that the client intends to use the token with" and "**MUST** use the canonical URI of the MCP server", in both authorization and token requests. Whether every MCP client implementation keeps to that cannot be settled from a specification.                                                                                                                                                                                                                                                                                                                                                                                                     | <https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization> ("Resource Parameter Implementation")                                                                                                                                                                                                                                                                                                                                                                        |
| `evals.md:412`                                                          | Whether `claude -p --output-format json` reports `num_turns` is unverified.                                                            | The run ledger proposed under "Issue #4" in "What pulsar takes from this", adopted in part, and the "Turns" field of an ExecPlan's Outcomes (`docs/exec-plans/PLANS.md`).                                                                          | Still UNVERIFIED (narrowed) | The Agent SDK's `SDKResultMessage` has `num_turns: number` beside `total_cost_usd` and `session_id`. The headless page links `stream-json` output's result message to that type, but describes `json` output only as "structured JSON with result, session ID, and metadata" and names `total_cost_usd`, not `num_turns`. That `json` output is the same object is not stated.                                                                                                                                                                                                                                                                                                                                                                                 | <https://code.claude.com/docs/en/headless>, <https://code.claude.com/docs/en/agent-sdk/typescript> (`SDKResultMessage`)                                                                                                                                                                                                                                                                                                                                                                     |
| `login-throttling.md:166`                                               | RFC 6819 §5.1.4.2.2 has the authorization server generate the secret, "as Keycloak and Auth0 do".                                      | The survey's Conclusion on Client secrets, which ADR 0005's consequence on Client secrets restates without the providers.                                                                                                                          | Confirmed                   | Keycloak's administration guide: "A random secret is generated automatically, but you can override it with a specific value if needed." Auth0's Create a client: "We recommend leaving the `client_secret` parameter unspecified to allow the generation of a safe secret."                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | `https://github.com/keycloak/keycloak/blob/26.8.2/docs/documentation/server_admin/topics/clients/oidc/con-confidential-client-credentials.adoc`, <https://auth0.com/docs/api/management/v2/clients/post-clients>                                                                                                                                                                                                                                                                            |
| `client-secrets.md:101`, `client-secrets.md:304` (one claim, two marks) | Whether Zitadel accepts a Client secret the operator chose is unverified.                                                              | "What this means for pulsar", Generation: "four of them also accept a secret the operator chose (Zitadel: UNVERIFIED)".                                                                                                                            | Still UNVERIFIED (narrowed) | No request in `admin.proto`, `management.proto` or `application/v2/application_service.proto` carries an application's secret; it appears only in responses. `CreateOIDCApplicationResponse` says "the client_secret is generated and returned", and `AddOIDCAppCommand`, `pushOIDCApplication` and `ChangeOIDCApplicationSecret` call `newHashedSecret`. Where the "imported or pre-encoded secret hashes" of `cmd/defaults.yaml` come from was not traced, so an imported hash for a secret the operator chose is not ruled out.                                                                                                                                                                                                                             | `https://github.com/zitadel/zitadel/blob/v4.20.2/` + `proto/zitadel/admin.proto`, `proto/zitadel/management.proto` (`AddOIDCAppRequest`, `AddOIDCAppResponse`), `proto/zitadel/application/v2/application_service.proto`, `internal/command/project_application_oidc.go`, `cmd/defaults.yaml`                                                                                                                                                                                               |

Eight claims, marked on nine lines: four confirmed, one corrected, three
still UNVERIFIED.

## Skipped markers

Of the 112 lines, 25 are in `code-review-tools.md` and not triaged here.
The other 87:

- **The definition of the marker** in a survey's opening (17):
  `ai-development.md`, `client-assertion-audience.md`,
  `client-credentials.md`, `client-secrets.md`, `cors.md`,
  `go-and-terraform.md`, `login-throttling.md`,
  `logout-revocation-resources.md`, `oidc.md`, `readme-conventions.md`,
  `refresh-tokens.md`, `shared-state.md`, `signing-algorithms.md`,
  `signing-keys.md` and `userinfo-and-claims.md` one each, `evals.md` two.
- **An unconfirmed absence nothing rests on** (10): `ai-development.md` 2,
  `evals.md` 5, `go-and-terraform.md` 1, `logout-revocation-resources.md`
  1 (that a specification requires `none` among the revocation
  endpoint's methods; pulsar lists it as its own choice, REQ-ASMETA-2),
  `userinfo-and-claims.md` 1 (Keycloak's `sub` check, established by a
  search that found none).
- **A blanket caveat that development heads may behave unlike releases**
  (2): `client-credentials.md` 1, `logout-revocation-resources.md` 1. Each
  covers many claims at once and names none to recheck.
- **About the bundled `/security-review`** (1): `evals.md` 1, covered with
  `code-review-tools.md`.
- **A detail no decision, document or code relies on** (48):
  `client-assertion-audience.md` 2, `ai-development.md` 1,
  `client-secrets.md` 13 (hosted providers' generation, storage and
  prefixes, and GitLab's token storage), `client-credentials.md` 5,
  `cors.md` 1, `login-throttling.md` 5, `logout-revocation-resources.md`
  4, `oidc.md` 4, `mutation-testing-tools.md` 1, `readme-conventions.md`
  2, `refresh-tokens.md` 3, `signing-keys.md` 3 (among them Zitadel's
  AES mode; ADR 0003 relies on the key being encrypted, not on the mode),
  `userinfo-and-claims.md` 4.

None concerns the maintainer's machine, plugin cache or transcripts.

## What changes

No ADR and no decision flips. One survey sentence and one decision's
wording change; the other edits narrow a marker.

- `logout-revocation-resources.md:56-59`. Current: "So that policy blocks
  an inline script, an `onload` handler among them, but not the form's
  submission. Whether HtmlUnit enforces CSP is **UNVERIFIED**; an
  auto-submitting page that works under pulsar's CSP needs a nonce or a
  hash for its script, or a visible submit button as a fallback."
  Corrected: "So that policy blocks an inline script, an `onload` handler
  among them, but not the form's submission. HtmlUnit 4.17.0, the version
  the suite's Spring Boot 4.0.7 parent manages, reads CSP only for
  `frame-ancestors` when a page loads into a frame, so the suite runs a
  page's script whatever its `script-src` ([recheck](unverified-recheck.md)).
  A browser applies it, so an auto-submitting page that works under
  pulsar's CSP needs a nonce or a hash for its script, or a visible
  submit button as a fallback." The decision stands: the hash and the
  button are for browsers.
- `logout-revocation-resources.md:473-475`, in "What pulsar takes from
  this". Current: "`default-src 'none'` blocks an inline script but not
  the submission, and whether the suite's HtmlUnit enforces CSP is
  unknown." Corrected: "`default-src 'none'` blocks an inline script but
  not the submission, and the suite's HtmlUnit does not apply
  `script-src`." `conformance/README.md:48-50` stays true as written.
- `logout-revocation-resources.md:454`. Current: "that MCP clients never
  send two is **UNVERIFIED**." Narrowed: "the specification has a client
  send one, the canonical URI of the MCP server it will use the token
  with; whether every client implementation does is **UNVERIFIED**." The
  decision of one `resource` per request matches the specification.
- `evals.md:410-412`. Current: "Whether it reports `num_turns` is still
  **UNVERIFIED**, as #4 says." Narrowed: "The Agent SDK's result message,
  which `stream-json` output ends with, has `num_turns`; that `json`
  output carries it is still **UNVERIFIED**."
- `client-secrets.md:101` and `client-secrets.md:304`. Current:
  "Whether a chosen secret is accepted: **UNVERIFIED** (its config
  comments mention "imported or pre-encoded secret hashes")" and
  "(Zitadel: UNVERIFIED)". Narrowed: "Its application APIs take no
  secret and return a generated one; whether an imported hash can stand
  in for a chosen secret is **UNVERIFIED**", and "(Zitadel's APIs: no;
  imported hashes: UNVERIFIED)". The count of four providers is
  unchanged.
- `userinfo-and-claims.md:86`. Current: "That this invalidates its
  tokens is inferred, not traced (**UNVERIFIED**)." Confirmed: "UserInfo
  and refresh then fail, since both look the session up by the Client
  (`services/util/UserSessionUtil.java`, `TokenManager.java`)." The note
  on REQ-OAUTH-29 stays true.
- `shared-state.md:11-12` and `login-throttling.md:166` can drop their
  markers, citing the sources above. ADR 0004 and ADR 0005 are unchanged.

## Rechecked 2026-12-23

The surveys rechecked on this date say so in a section of their own, with
their sources. Items left open or skipped above that are settled there:

- Whether a hashed Client secret can be imported into Zitadel: its API
  definitions at v4.23.2 have a field for an imported hash only for
  passwords and recovery codes ([client secrets](client-secrets.md)).
- GitLab's storage of tokens: SHA-512 for OAuth tokens and application
  secrets, SHA-256 with an instance-wide secret for personal access tokens
  ([client secrets](client-secrets.md)).
- Zitadel's AES mode: CFB ([signing keys](signing-keys.md)).
- Where Keycloak and Zitadel keep login failures, and what Keycloak keys
  them by: their databases, and the internal user identifier ([login
  throttling](login-throttling.md)).

Not looked at again here: the findings on HtmlUnit, on Keycloak's client
sessions, on MCP clients and on `num_turns`, which belong to the surveys
that cite them.
