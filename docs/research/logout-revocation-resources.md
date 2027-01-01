---
checked: 2026-12-23
decides:
  - internal/oidc/logout.go
  - internal/oidc/revocation.go
  - internal/oidc/formpost.go
  - internal/registry/registry.go
---

# Form Post, RP-Initiated Logout, token revocation and Resource Indicators

Surveyed 2026-11-09 for #69, the specification of form_post, RP-Initiated
Logout and token revocation, and #70, that of Resource Indicators; extended
2026-11-10 for #81, and rechecked 2026-12-23. It asked what the conformance
suite's Form Post and RP-Initiated Logout plans expect; what the four
specifications require of an OP; whether logout should end refresh tokens and
access tokens; what revoking one token should revoke with it, and for which
Clients; what CORS the revocation endpoint answers with; and how a `resource`
is registered, validated and turned into an audience.

The OpenID conformance suite was read at `release-v5.3.6`, commit
`20a8e959e9502c3a48a04c895b06f17afcf9c02e` (2026-12-22), with paths under
`src/main/java/net/openid/conformance/`. Open-source providers were read from
their source, and none was run, at:

- node-oidc-provider v9.16.3, `0fdac2eed8f37e3d6f1efee384a4b036ddcf6b8b`
  (2026-12-23)
- Keycloak 26.8.4, `25276dfef2cd63ca74882346ba44a4d90cf31488` (2026-12-21)
- Spring Authorization Server, now in Spring Security 7.2.1,
  `04d776c5399fdb94c6150572a1d7adfb33f272d3`, module
  `oauth2/oauth2-authorization-server`, with paths under
  `src/main/java/org/springframework/security/oauth2/server/authorization/`
- Ory Hydra `master`, `4174065ffb052799890f7480f5360a877a67ffc1`
  (2026-07-29), which vendors fosite as `fosite/`. Its latest release is
  v26.2.0 (2026-03-20), from which the logout and CORS code of `master`
  differs; a deployed release may behave differently.

Paths are relative to each repository at its commit. OAuth 2.1 was read as
draft-ietf-oauth-v2-1-18 (2026-12-11), which is still a draft. Anything not
confirmed is marked **UNVERIFIED**.

## What pulsar takes from this

Decided on 2026-11-09, but where a later date is given.

### Form Post

- Every response, errors included, uses form_post when it is requested. The
  response mode is determined before other parameters are validated. The
  Form Post plan reads errors from the POST body, and Core §3.1.2.6 sends
  errors by the requested Response Mode.
- The auto-submitting page works under the login package's CSP, by a hash
  for its script, and a visible button submits it when scripts are off.
  `default-src 'none'` blocks an inline script but not the submission, and
  the suite's HtmlUnit does not apply `script-src`.

### RP-Initiated Logout

- The End-User is always asked to confirm before their Login Session ends.
  §2 makes this a SHOULD, and a MUST without a hint or with one that does
  not belong to the current session. The modules that expect no redirect
  allow a confirmation, the suite's automation can click through one, and
  node-oidc-provider always asks.
- `id_token_hint` is optional, as it is in §2. Its signature, issuer and
  audience are checked, which the two forged-hint modules exercise. Its
  `exp` is not checked, as Spring does not check it: this goes beyond §2's
  SHOULD, which asks only that a hint be accepted after its expiry when its
  RP has a current or recent session.
- Since 2026-11-10 (#81), a hint signed by a key that a rotation replaced is
  accepted until every Login Session in which that key signed could have
  ended, although the key has left the JWK Set, as node-oidc-provider and
  Spring [accept such hints](#client_id-and-hints-signed-by-rotated-keys).
- Since 2026-11-10 (#81), a `client_id` that disagrees with the hint gets an
  error page, as §4 allows and every provider that reads it
  [answers](#client_id-and-hints-signed-by-rotated-keys).
- Without a redirect that §3 allows, the OP shows a signed-out page, as §4
  allows and the modules that expect no redirect accept.

### Logout and tokens

- Logout revokes no Refresh Token Family. All four providers keep offline
  tokens through logout, and pulsar issues refresh tokens only for offline
  access.
- Logout deletes no access token. They expire within ten minutes, no
  specification surveyed requires it, and the providers split 2–2.
- The SHOULD of RFC 10017 §6.3.2.3 and OAuth 2.1 §9.3.2, to tie a
  browser-based application's refresh token to the session, is not followed,
  since no provider surveyed does it by default. The departure is recorded
  at [REQ-BROWSER-2](../requirements/rfc10017.md).

### Revoking tokens

- Revoking a refresh token revokes its whole Refresh Token Family and the
  access tokens issued from it, as RFC 7009 §1 and §2.1 describe and all
  four providers do.
- Revoking an access token revokes only that token, as Keycloak and Spring
  do. It takes effect at UserInfo; a Resource Server that verifies the JWT
  itself accepts it until it expires, at most ten minutes later, the case
  RFC 7009 §3 and §5 describe.
- Public Clients authenticate with `client_id` alone (RFC 7009 §5), as 3 of
  4 providers allow.
- Another Client's token is refused with 400 `invalid_request`, since
  RFC 7009 §2.1 requires the request be refused and names no error code;
  Keycloak and node-oidc-provider use that code for confidential Clients.
- CORS follows the token endpoint's policy, as node-oidc-provider's does;
  RFC 7009 §2.3 allows CORS, and OAuth 2.1 §3.2 requires it for
  browser-based applications.

### Resource Indicators

- The registry lists Resource Servers, each with an identifier, an absolute
  URI without a fragment (RFC 8707 §2), and the scopes it accepts, as
  node-oidc-provider's `getResourceServerInfo` returns them.
- Each Client lists the Resource Servers it may request, as
  node-oidc-provider's documentation advises and Hydra's Client `audience`
  does, and as RFC 9700 §4.10.2 allows of a server that knows every
  resource server.
- A request carries at most one `resource`, as RFC 8707 §3 encourages and
  Keycloak enforces. More than one, or an unregistered or unpermitted one,
  gets `invalid_target`.
- Without `resource`, an authorization request's audience is the issuer
  (REQ-AT-5), as RFC 8707 §2.1 and
  [RFC 9068 §3](https://www.rfc-editor.org/rfc/rfc9068) allow.
- An access token for a Resource Server names it as `aud` and carries only
  its scopes, the audience restriction RFC 8707 §2 and RFC 9700 §2.3 ask
  for. A Refresh Token Family keeps its Resource Server, and a token request
  naming another one gets `invalid_target`.
- A Resource Server's scopes are its own, apart from OpenID Connect's,
  as node-oidc-provider keeps each resource's scopes apart.

## The conformance suite at release-v5.3.6

**The Form Post Basic plan,** `oidcc-formpost-basic-certification-test-plan`,
is the Basic OP plan's modules with `response_mode=form_post` on every
authorization request. At the callback each of these is a FAILURE: a method
other than `POST`, a media type other than
`application/x-www-form-urlencoded`, or a `code` or an `error` in the URL
query. Errors must come by form_post too, since every module that expects one
shares `processCallback` (`openid/AbstractOIDCCServerTest.java`).

pulsar's login pages are served with `Content-Security-Policy: default-src
'none'; frame-ancestors 'none'` (`internal/login/login.go`), to which #123 has
since added `base-uri 'none'`, which changes nothing here. In CSP Level 3
(<https://www.w3.org/TR/CSP3/>), "The default-src directive serves as a
fallback for the other fetch directives" (§6.1.3), and `form-action` is a
navigation directive (§6.4.1), not a fetch directive. So that policy blocks an
inline script, an `onload` handler among them, but not the form's submission.
HtmlUnit 5.6.0, the version the suite's `pom.xml` sets, reads CSP only for
`frame-ancestors` when a page loads into a frame
(`org/htmlunit/WebClient.java`, read at 4.17.0 on 2026-12-03 and again at
5.6.0), so the suite runs a page's script whatever its `script-src`. A browser
applies it.

**The RP-Initiated Logout plan,**
`oidcc-rp-initiated-logout-certification-test-plan`, sends a request built
from `id_token_hint`, `post_logout_redirect_uri` and `state` alone, by GET
(`openid/AbstractOIDCCRpInitiatedLogout.java`). It never sends `client_id`,
`logout_hint` or `ui_locales`, a POST, or an expired hint.

| Modules, after `oidcc-rp-initiated-logout`                                                                                                                | Expected                                                                                                                                                                  |
| --------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| (no suffix), `-no-state`                                                                                                                                  | A redirect with `state`, 128 characters long, unchanged, or with none; any other parameter is a WARNING; then `prompt=none` must fail, so the Login Session must be ended |
| `-bad-post-logout-redirect-uri`, `-query-added-to-post-logout-redirect-uri`                                                                               | "The OP must not redirect back and must either show an error screen or confirm with the user if they want to logout"                                                      |
| `-modified-id-token-hint` (`alg` `none`), `-bad-id-token-hint` (forged by the suite, signed HS256 with a key from the client secret), `-no-id-token-hint` | No redirect; an error page or a confirmation                                                                                                                              |
| `-no-post-logout-redirect-uri`, `-only-state`, `-no-params`                                                                                               | "the OP must log the user out, a screenshot of the 'you are logged out' screen should be uploaded"                                                                        |

The modules that expect no redirect end in REVIEW, and do not check by
`prompt=none` that the logout happened. The browser automation can click
through a confirmation page (`frontchannel/BrowserControl.java`).

**No plan tests RFC 7009.** A search of `src/main` for `revocation_endpoint`,
`RFC7009` and `token_type_hint` finds only the RFC 8414 metadata schema and a
condition for introspection.

Source: <https://gitlab.com/openid/conformance-suite/-/tree/release-v5.3.6/src/main/java/net/openid/conformance/>.

## What the specifications say

`docs/requirements/` quotes most of the clauses the answers above cite. This is
what else they rest on.

**RP-Initiated Logout 1.0** (Final, 2022-09-12) states no rule for validating a
hint beyond "MUST validate that it was the issuer" and the SHOULD on expired
ones (§2). On an error, "the OP MUST not perform post-logout redirection to an
RP"; beyond that, "It MAY display an error message. It MAY ask the End-User
whether to log out of the OP." (§4)
(<https://openid.net/specs/openid-connect-rpinitiated-1_0.html>)

**The Form Post Response Mode** (Final, 2015-04-27) says nothing of error
responses
(<https://openid.net/specs/oauth-v2-form-post-response-mode-1_0.html>); OpenID
Connect Core 1.0 §3.1.2.6 does
(<https://openid.net/specs/openid-connect-core-1_0.html>).

**RFC 7009** (<https://www.rfc-editor.org/rfc/rfc7009>) names no error code for
a token that belongs to another Client; §2.1 says only that the request is
refused. For self-contained access tokens, §3 offers "some (currently
non-standardized) backend interaction" or to "issue short-lived access tokens".

**Refresh tokens at logout:** RFC 9700 §4.14.2 says servers "MAY revoke" them,
and RFC 10017 §6.3.2.3, a Best Current Practice (BCP 212, August 2026):
"Authorization servers SHOULD link the lifetime of the refresh token to the
user's authenticated session with the authorization server. Doing so ensures
that when a user logs out, previously issued refresh tokens to browser-based
applications become invalid, mimicking a single-logout scenario." OAuth 2.1
draft -18 §9.3.2 has the same SHOULD.
(<https://www.rfc-editor.org/rfc/rfc9700>,
<https://www.rfc-editor.org/rfc/rfc10017>,
<https://www.ietf.org/archive/id/draft-ietf-oauth-v2-1-18.txt>)

## Resource Indicators and audience restriction

- RFC 8707 §3 (<https://www.rfc-editor.org/rfc/rfc8707>): "using only a single
  "resource" parameter is encouraged. If a bearer token has multiple intended
  recipients (audiences), then the token is valid at more than one protected
  resource and can be used by any one of those resources to access any of the
  others."
- RFC 9700 §2.3: "access tokens SHOULD be audience-restricted to a specific
  resource server or, if that is not feasible, to a small set of resource
  servers." §4.10.2: "In deployments where the authorization server knows the
  URLs of all resource servers, the authorization server may just refuse to
  issue access tokens for unknown resource server URLs".

## What other providers do

### Logout and refresh tokens

| Provider           | Confirmation                                                                                                                                                             | Refresh tokens at logout                                                                                                                        | Access tokens at logout                                                                                                                               | Source                                                                                                                             |
| ------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| node-oidc-provider | Always, when the session has an account.                                                                                                                                 | Each Client's grant in the session is revoked unless, by default, it has `offline_access`, without which no refresh token is issued by default. | Revoked with their grant, unless the grant has `offline_access`.                                                                                      | `lib/actions/end_session.js`, `lib/helpers/defaults.js` (`expiresWithSession`, `issueRefreshToken`), `lib/helpers/revoke.js`       |
| Keycloak           | Asked, unless a valid hint identifies the Client and its session is not another than the browser's; also skipped with no session, no hint and a registered redirect URI. | Online ones end with the user session; "The offline token is valid after a user logout."                                                        | Refused at UserInfo and introspection for an online session, whose [session is looked up first](refresh-tokens.md#an-end-user-removed-after-a-grant). | `docs/documentation/server_admin/topics/sessions/offline.adoc`, `protocol/oidc/endpoints/LogoutEndpoint.java`                      |
| Ory Hydra          | Left to the operator's logout page.                                                                                                                                      | Kept, regardless of `offline_access` or Client type.                                                                                            | Kept.                                                                                                                                                 | `consent/strategy_default.go`, `persistence/sql/persister_consent.go`                                                              |
| Spring AS          | None. `id_token_hint` is required, and "Expired ID Token should be accepted".                                                                                            | Kept: nothing in the logout path touches `OAuth2AuthorizationService`.                                                                          | Kept.                                                                                                                                                 | `oidc/authentication/OidcLogoutAuthenticationProvider.java`, `oidc/web/authentication/OidcLogoutAuthenticationSuccessHandler.java` |

All four keep offline tokens through logout. On access tokens they split 2–2:
node-oidc-provider and Keycloak end those of the online grant or session,
Hydra and Spring keep them all. None of the four ends a browser-based
application's offline refresh token at logout by default, so none follows the
SHOULD of RFC 10017 §6.3.2.3 and OAuth 2.1 §9.3.2 for it.

### `client_id` and hints signed by rotated keys

| Provider           | `client_id` that disagrees with the hint                    | Hint signed by a rotated key                                                                                                                                                        | Source                                                                                                                |
| ------------------ | ----------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| node-oidc-provider | Refused before the hint is verified, with `InvalidRequest`. | Verified against the provider's whole keystore, with `ignoreExpiration: true`, for as long as the operator keeps the key configured.                                                | `lib/actions/end_session.js`, `lib/models/id_token.js` (`validate`)                                                   |
| Keycloak           | An error page. It compares with the hint's `azp`.           | Its documentation: "The active key pair is used to create new signatures, while the passive key pair can be used to verify previous signatures", until an operator removes the key. | `services/.../protocol/oidc/endpoints/LogoutEndpoint.java`, `docs/documentation/server_admin/topics/realms/keys.adoc` |
| Ory Hydra          | Not applicable: its logout handler reads no `client_id`.    | **UNVERIFIED**: its [JWKS documentation](https://github.com/ory/docs/blob/master/docs/hydra/jwks.mdx) says nothing of when a rotated key stops verifying.                           | `consent/strategy_default.go`                                                                                         |
| Spring AS          | Refused with `INVALID_REQUEST`.                             | No key is involved: the hint is looked up in the authorization store, so it is accepted for as long as its authorization is kept.                                                   | `oidc/authentication/OidcLogoutAuthenticationProvider.java`                                                           |

Every provider that reads `client_id` at logout refuses one that disagrees
with the hint, rather than ignoring it. None of the three whose behavior was
confirmed stops accepting a hint when its signing key leaves the published
JWK Set.

### Revocation

| Provider           | Refresh token revoked: its access tokens?                          | Access token revoked: what else?                                                                                  | Public Clients              | Another Client's token                                                                                                                                        | Source                                                                                                                           |
| ------------------ | ------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------- | --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- |
| node-oidc-provider | Yes, with every token and code of the grant.                       | Every token of the grant, refresh tokens included. JWT access tokens cannot be revoked: `unsupported_token_type`. | `client_id` alone (`none`). | Confidential: `invalid_request`, "client is not authorized to revoke the presented token". Public: 200, nothing revoked, "to disallow guessing valid tokens". | `lib/actions/revocation.js`, `lib/helpers/revoke.js`, `lib/helpers/defaults.js` (`revocationAllowedPolicy`, `revokeGrantPolicy`) |
| Keycloak           | Yes: the client session is detached.                               | Only that token.                                                                                                  | `client_id` alone.          | 400 `invalid_request`, "Unmatching clients".                                                                                                                  | `protocol/oidc/endpoints/TokenRevocationEndpoint.java`                                                                           |
| Ory Hydra          | Yes: the refresh tokens and access tokens of the whole request ID. | The same.                                                                                                         | `client_id` alone (`none`). | 200; nothing is revoked.                                                                                                                                      | `fosite/handler/oauth2/revocation.go`, `fosite/revoke_handler.go`                                                                |
| Spring AS          | Yes: the authorization's current access token, and an unused code. | Only that access token.                                                                                           | Not by default.             | `invalid_client`.                                                                                                                                             | `authentication/OAuth2TokenRevocationAuthenticationProvider.java`, `web/authentication/PublicClientAuthenticationConverter.java` |

At revocation, node-oidc-provider applies the `clientBasedCORS` policy of its
token endpoint (`lib/helpers/initialize_app.js`), the one pulsar already
applied at its own ([CORS for browser-based Clients](cors.md)). Keycloak
allows the Client's Web Origins, for any Client type
(`protocol/oidc/endpoints/TokenRevocationEndpoint.java`).

### `resource` handling

| Provider           | Parameter                                                         | Registered                                                                                                                                                                                                                                      | How many                                                                                           | Without `resource`                                                                                 | Source                                                                                    |
| ------------------ | ----------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| node-oidc-provider | `resource`                                                        | In code: `getResourceServerInfo`, which by default throws `InvalidTarget`, returns the Resource Server's scopes and, optionally, its audience and token format. The documentation advises "Only allow client's pre-registered resource values." | Several at authorization, "but only a single audience for an Access Token is permitted".           | With `openid` in scope, "an Access Token for the UserInfo Endpoint is returned".                   | `lib/helpers/defaults.js` (`features.resourceIndicators`), `lib/shared/check_resource.js` |
| Keycloak           | `resource`, behind the experimental feature `RESOURCE_INDICATORS` | It must equal an audience the token would already carry; otherwise `invalid_target`. The `aud` is then narrowed to that value.                                                                                                                  | One. Both endpoints refuse a repeated parameter with `invalid_request`, except for token exchange. | The audience its mappers compute, not narrowed (which mappers apply by default is **UNVERIFIED**). | `protocol/oidc/resourceindicators/`, `common/.../Profile.java`                            |
| Ory Hydra          | None; its own `audience` parameter                                | Per Client, `audience` in its metadata; otherwise `invalid_request`.                                                                                                                                                                            | Several.                                                                                           | `aud` is empty (**UNVERIFIED** in a running instance).                                             | `fosite/audience_strategy.go`, `fosite/handler/oauth2/strategy_jwt.go`                    |

MCP's authorization specification
([revision 2026-07-28](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization),
the latest on 2026-12-23) requires clients to send `resource` in authorization
and token requests, and has a client send one, the canonical URI of the MCP
server it will use the token with; whether every client implementation does is
**UNVERIFIED**.

Sources: <https://github.com/panva/node-oidc-provider/tree/v9.16.3>,
<https://github.com/keycloak/keycloak/tree/26.8.4>,
<https://github.com/ory/hydra/tree/4174065ffb052799890f7480f5360a877a67ffc1>,
<https://github.com/spring-projects/spring-security/tree/7.2.1/oauth2/oauth2-authorization-server>.

## Rejected

- **Refusing a hint once its key has left the JWK Set**, and **ignoring a
  `client_id` that disagrees with the hint**: #73 decided both, and #81
  reversed them, since no provider surveyed was confirmed to do either.
- **Ending offline access or access tokens at logout**: no provider ends the
  first by default, and no specification surveyed requires the second.
- **Revoking the refresh token with an access token**, as node-oidc-provider
  and Hydra do: RFC 7009 §2.1 only allows it.
- **Answering 200 to another Client's token**, as Hydra does: RFC 7009 §2.1
  has the request refused.
- **Several `resource` values in one request**: RFC 8707 §3 discourages them.

## What would change the answer

- Providers that end a browser-based application's offline refresh token at
  logout by default, as RFC 10017 §6.3.2.3 asks.
- MCP clients that send more than one `resource`.
