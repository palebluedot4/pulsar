---
checked: 2026-12-23
decides:
  - internal/oidc/token.go
  - docs/behavior.md
---

# Refresh tokens: what the conformance suite checks and what other providers do

Surveyed 2026-11-06 and 2026-11-07 for #47, #51, #52 and #53, and rechecked
2026-12-23. It asked what the conformance suite's `oidcc-refresh-token` module
needs; how long other providers recognize a reused authorization code once
refresh tokens exist, and whether a replay with invalid parameters revokes
anything; and what they do with a refresh whose `scope` leaves out `openid`,
with a used refresh token presented again, with used codes, used refresh
tokens and grants that may be deleted, with the tokens of one authorization
to revoke together, and with the grants of an End-User since removed from the
user store.

The OpenID conformance suite was read at `release-v5.3.6`, with paths under
`src/main/java/net/openid/conformance/`. Open-source providers were read from
their source, and none was run, at these tags:

- [Spring Security 7.2.1](https://github.com/spring-projects/spring-security/tree/7.2.1),
  which now holds Spring Authorization Server, in
  `oauth2/oauth2-authorization-server`. The standalone project was surveyed
  at 1.5.8, its latest open-source release; the text says where the two
  differ
- ORY fosite v0.49.0 and Ory Hydra v26.2.0
- [node-oidc-provider v9.16.3](https://github.com/panva/node-oidc-provider/tree/v9.16.3)
- [Keycloak 26.8.4](https://github.com/keycloak/keycloak/tree/26.8.4)

Paths are relative to each repository at its tag. OAuth 2.1 was read as
[draft-ietf-oauth-v2-1-18](https://www.ietf.org/archive/id/draft-ietf-oauth-v2-1-18.txt)
(2026-12-11), which is still a draft. Anything not confirmed is marked
**UNVERIFIED**.

## What pulsar takes from this

- Discovery lists `offline_access` and `refresh_token`. Each refresh returns
  a new refresh token and ID token, so that the suite checks both.
- A used code is kept, linked to the Refresh Token Family it started, until
  the family ends. So a reuse is recognized for as long as there is a family
  to revoke, and no longer. Spring and fosite keep theirs at least as long.
- pulsar revokes only on a replay whose parameters are valid, as OAuth 2.1
  §7.5.3 asks and Spring and node-oidc-provider do: the request
  authenticates as the code's Client, by that Client's registered method,
  and carries the code's redirect URI and a `code_verifier` that matches its
  challenge. Since a family lasts thirty days, anyone who has seen a code
  could otherwise end an End-User's offline access with any Client. The
  code's own expiry is not one of these parameters: a valid replay after the
  code has expired still revokes, as long as the family lives.
- A refresh whose `scope` leaves out `openid` still returns an ID token, as
  fosite and Keycloak do, since the Refresh Token Family was granted for an
  OpenID authentication. The access token is for the scope the request asked
  for, and UserInfo accepts it, as fosite and Keycloak do.
- pulsar rotates every Client's refresh token. A used one presented again by
  its own authenticated Client revokes its Refresh Token Family and deletes
  the records of the access tokens issued from its code. One presented by
  another Client gets `invalid_grant` and revokes nothing, since the Client
  is checked first. There is no grace period (#47). 2 of the 3 providers that
  detect a reuse check the Client first, and 4 of 4 have no grace period by
  default.
- Each code's row says when it may be deleted, and that time moves as the
  code's state changes (#53); 3 of 4 providers decide from a time on the
  record itself. A periodic task deletes what is due (#59), at Keycloak's
  default interval of 900 seconds.
- The code's hash is the one identifier by which every token issued under an
  authorization is found, to revoke them together (#53).
- A code or refresh token whose End-User is not in the registry gets
  `invalid_grant`, and UserInfo answers `invalid_token` for their access
  token, as node-oidc-provider and Keycloak do. Nothing is revoked, so an
  End-User added back has their unexpired tokens again.

## The suite's oidcc-refresh-token module

The module is in the Basic OP plan (`openid/OIDCCBasicTestPlan.java`). It is
not in the Config OP plan.

- **Asking for it.** It sends `scope=openid offline_access`, with
  `prompt=consent`, only if discovery's `scopes_supported` lists
  `offline_access`. Without a refresh token it is skipped, with a WARNING if
  `grant_types_supported` lists `refresh_token`
  (`openid/OIDCCRefreshToken.java`).
- **Refreshing.** One refresh per Client, one second after the code exchange.
  client sends `scope` set to its configured scope; client2 sends no `scope`
  (`sequence/client/RefreshTokenRequestSteps.java`).
- **The response.** 200, JSON, `Cache-Control: no-store`, `token_type` Bearer
  and an access token of enough entropy are each a FAILURE if missing. A new
  ID token and a new refresh token are optional, and checked if returned: the
  ID token's `iss`, `sub`, `aud`, `azp` and `auth_time` against the
  original's (`condition/client/CompareIdTokenClaims.java`), the refresh
  token for its length and entropy
  (`condition/client/EnsureMinimumRefreshTokenLength.java`).
- **UserInfo.** The new access token must get 200.
- **Binding to the Client.** client2's refresh token, sent with client's
  credentials, must get 400 and `invalid_grant`.
- **Reuse.** Not tested. The module never sends a refresh token a second time.

The suite's only rotation test is in FAPI 2.0
(`fapi2spfinal/FAPI2SPFinalRefreshToken.java`). It expects a replaced refresh
token to still work 30 seconds later, and cannot run against pulsar, since
FAPI 2.0 requires DPoP or mTLS and excludes client secrets.

## A reused code, once refresh tokens exist

RFC 6749 §4.1.2 says the authorization server "SHOULD revoke (when possible)
all tokens previously issued based on that authorization code" and states no
period. RFC 9700 §4.2.4 adds none. OAuth 2.1 draft -18 §7.5.3: "The
authorization server SHOULD NOT revoke any issued tokens when receiving a
replayed authorization code that contains invalid parameters", such as a wrong
`code_verifier` or client authentication. The reason it gives is denial of
service.

| Provider           | How long a reuse is recognized                                                                                                                                                                                 | Revocation on a replay with invalid parameters                                                                                                                   | Source                                                                                                                                |
| ------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| Spring AS          | As long as the authorization record lives, even after the code expires. The framework never deletes a completed record; cleanup is left to the deployer.                                                       | No. Another Client's replay revokes nothing, and the redirect URI and PKCE are checked before the reuse branch.                                                  | `OAuth2AuthorizationCodeAuthenticationProvider.java`, `OAuth2Authorization.java`                                                      |
| fosite and Hydra   | As long as the used code's row lives. Hydra's janitor never deletes code rows, so in the open-source release they last longer than the 30 minutes it dates them ahead; Ory's hosted service is **UNVERIFIED**. | Yes. Revocation runs before the Client and PKCE checks.                                                                                                          | `fosite/handler/oauth2/flow_authorize_code_token.go`, `hydra/persistence/sql/persister_oauth2.go`, `hydra/cmd/cli/handler_janitor.go` |
| node-oidc-provider | Only while the code is unexpired, 60 seconds by default. A later replay gets "expired" and revokes nothing.                                                                                                    | No. The grant, PKCE and redirect URI are checked before the code is consumed.                                                                                    | `lib/actions/grants/authorization_code.js`, `lib/helpers/grant_source.js`                                                             |
| Keycloak           | As long as the session, which the code string itself names. No code state is kept after use.                                                                                                                   | For another Client, no, since 26.8.3 (CVE-2026-119605). For the code's own Client, yes: it is detached from the session before the redirect URI and PKCE checks. | `utils/OAuth2CodeParser.java`, `grants/AuthorizationCodeGrantType.java`, `TokenManager.java`                                          |

Keycloak's CVE-2026-119605 is such a denial of service, which pulsar avoids by
requiring the code's own Client: a Client could present a forged or used code that named
another Client's session, and end that session's access
([issue 54485](https://github.com/keycloak/keycloak/issues/54485)).

## A refresh whose scope leaves out openid

A Client may ask a refresh for a narrower scope (RFC 6749 §6), and so for one
without `openid`. The specifications leave the answer open. OpenID Connect
Core §3.1.2.1: "If the openid scope value is not present, the behavior is
entirely unspecified." §12.2: the refresh response "is the Token Response of
Section 3.1.3.3 (Successful Token Response) except that it might not contain
an id_token."

| Provider           | ID token on such a refresh                                                                                    | Access token at UserInfo                                   | Source                                                                                                      |
| ------------------ | ------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- |
| Spring AS          | Not issued, since 7.2.1, 7.1.4 and 7.0.10. Up to 7.2.0, 7.1.3 and 7.0.9, and in the standalone 1.5.8, issued. | Refused with `insufficient_scope`                          | `OAuth2RefreshTokenAuthenticationProvider.java`, `OidcUserInfoAuthenticationProvider.java`                  |
| node-oidc-provider | Not issued                                                                                                    | Refused: "access token missing openid scope"               | `lib/actions/grants/refresh_token.js`, `lib/helpers/grant_common.js`, `lib/actions/userinfo.js`             |
| fosite and Hydra   | Issued: the request's `scope` is replaced by the original's.                                                  | Accepted, since the access token keeps the original scope  | `handler/oauth2/flow_refresh.go`, `handler/openid/flow_refresh_token.go`                                    |
| Keycloak           | Issued: it checks the original refresh token's scope for `openid`.                                            | Accepted, since `openid` is added back to the access token | `protocol/oidc/refresh/AbstractRefreshTokenProvider.java`, `services/util/DefaultClientSessionContext.java` |

None of the four refuses such a request. When #51 was decided, three of the
four issued the ID token; since Spring's December 2026 releases they split two
and two. Whether Spring intended the change is **UNVERIFIED**. The conformance
suite's refreshes always include `openid`, so it checks neither behavior.

## A refresh token presented again

- RFC 9700 §4.14.2 requires sender-constrained refresh tokens or rotation
  "for public clients". Of rotation it says: "The previous refresh token is
  invalidated, but information about the relationship is retained by the
  authorization server." and "The authorization server cannot determine
  which party submitted the invalid refresh token, but it will revoke the
  active refresh token."
- OAuth 2.1 draft -18 §4.3.3 names the cost: "a failure to deliver the refresh
  token response (e.g., due to a network error) can leave the client holding
  only an invalidated refresh token, forcing a new authorization flow."
- RFC 10017 §6.3.2.3, the Best Current Practice for browser-based
  applications (August 2026), requires rotation or sender-constraint too, and
  that a rotated refresh token not outlive the initial one if that has "a
  preestablished expiration time"
  (<https://www.rfc-editor.org/rfc/rfc10017>). A Refresh Token Family's fixed
  30 days meet both.

None of these says whether a used refresh token presented by another,
authenticated Client should revoke anything.

| Provider           | Rotation by default                                                                                                                            | Used token, its own Client                                                                                                                          | Used token, another authenticated Client                                                        | Grace by default                                                             | Source                                                                                                                                |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| Spring AS          | No. `reuseRefreshTokens` defaults to true.                                                                                                     | Not detected: rotation overwrites the old one. `invalid_grant`, and nothing is revoked. Two uses at once are caught, since 7.2.1, 7.1.4 and 7.0.10. | Not found either: `invalid_grant`, nothing revoked.                                             | None                                                                         | `settings/TokenSettings.java`, `authentication/OAuth2RefreshTokenAuthenticationProvider.java`, `JdbcOAuth2AuthorizationService.java`  |
| fosite and Hydra   | Yes, for every Client.                                                                                                                         | `invalid_grant`, and every refresh token and access token with its request ID is deleted.                                                           | The same revocation: the reuse branch runs before the Client check.                             | None: `rotation_grace_period` defaults to `0s`.                              | `fosite/handler/oauth2/flow_refresh.go`, `hydra/persistence/sql/persister_oauth2.go`, `hydra/driver/config/provider.go`               |
| node-oidc-provider | Partly: always for a public Client's token that is not sender-constrained, and for any other past 70% of its lifetime until a year has passed. | `invalid_grant`, and the grant is revoked, with its access tokens, refresh tokens and codes.                                                        | Nothing: "client mismatch" is checked before the reuse branch.                                  | None                                                                         | `lib/helpers/defaults.js` (`rotateRefreshToken`, `revokeGrantPolicy`), `lib/actions/grants/refresh_token.js`, `lib/helpers/revoke.js` |
| Keycloak           | No: "Revoke Refresh Token" is off for a new realm.                                                                                             | With it on: `invalid_grant`, and the Client's client session is detached, which ends all its tokens in that user session.                           | Nothing: `verifyRefreshToken` refuses a token issued for another Client before the reuse check. | None by time. "Refresh Token Max Reuse" is a count of extra uses, default 0. | `protocol/oidc/refresh/AbstractRefreshTokenProvider.java`, `protocol/oidc/TokenManager.java`, `services/managers/RealmManager.java`   |

With rotation on, 3 of 4 detect a reuse by the token's own Client and revoke
its refresh tokens and access tokens. Of those three, node-oidc-provider and
Keycloak check the Client first and revoke nothing for another Client; fosite
alone revokes for any Client that authenticates. All four revoke nothing when
client authentication fails.

## Keeping and deleting used codes, used refresh tokens and grants

RFC 6749 §10.4 says a previous refresh token "is invalidated but retained
by the authorization server", and RFC 9700 §4.14.2 that "information about
the relationship is retained by the authorization server". Neither says for
how long.

| Provider           | Used codes                          | Used refresh tokens                                                                                  | How a record comes to be deleted                                                                                                                                                                                                       | Source                                                                                                                                                                  |
| ------------------ | ----------------------------------- | ---------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Spring AS          | Kept in the authorization record.   | Not kept.                                                                                            | Never, by the framework, once completed.                                                                                                                                                                                               | `JdbcOAuth2AuthorizationService.java`, `oauth2-authorization-schema.sql`                                                                                                |
| fosite and Hydra   | Marked inactive, and never deleted. | Marked inactive, and deleted at the earliest a refresh token lifespan (720h by default) after issue. | A separate command, `hydra janitor`, run by the operator. It compares each token row's `requested_at` with the token lifespan, by an index.                                                                                            | `hydra/persistence/sql/persister_oauth2.go` (`flushInactiveTokens`, `newUsedExpiry`), `hydra/cmd/cli/handler_janitor.go`                                                |
| node-oidc-provider | Kept until the code's own expiry.   | Kept until the token's own expiry (14 days by default).                                              | Each record is written with its remaining lifetime, and the adapter, the deployer's store, deletes it then. The provider runs no cleanup.                                                                                              | `lib/models/base_model.js`, `lib/models/base_token.js`, `lib/adapters/memory_adapter.js`                                                                                |
| Keycloak           | Removed when used.                  | No record: the client session keeps, per family, the current token's ID and its use count.           | A built-in scheduled task, `ClearExpiredUserSessions`, every 900 seconds by default (`scheduled.interval`). It selects sessions whose last refresh or creation is older than the realm's idle or maximum lifespan allows, by an index. | `services/scheduled/ClearExpiredUserSessions.java`, `storage/datastore/DefaultDatastoreProviderFactory.java`, `models/jpa/session/JpaUserSessionPersisterProvider.java` |

3 of 4 decide when a record may be deleted from a time on the record itself,
with no join: node-oidc-provider, Hydra and Keycloak. None decides by a join
to another table, and none deletes on a request: Hydra and Keycloak run
cleanup as a separate job, node-oidc-provider leaves it to the store, and
Spring to the deployer.

All four find the tokens of one authorization, to revoke them, by one
identifier: Spring by its authorization record, fosite by the request ID,
node-oidc-provider by the `grantId`, and Keycloak by the client session. The
last two can cover several authorizations.

## An End-User removed after a grant

None of the specifications read says what becomes of a code, a refresh token
or an access token whose End-User is removed while it is outstanding. OpenID
Connect Core §1.2 and §5.7 have the Subject Identifier "locally unique and
never reassigned within the Issuer" for the End-User, so one added back with
the same `sub` can only be the same End-User; whether their earlier grants
come back with them is not said.

| Provider           | A code, after removal                                                                                                         | A refresh token, after removal                                                                                                   | An access token at UserInfo                                                                      | What removal does, and an End-User added back                                                                        | Source                                                                                                                                                                                    |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Spring AS          | Tokens are issued, from the stored principal.                                                                                 | Tokens are issued.                                                                                                               | Answered with the claims of the stored ID token.                                                 | Nothing: the authorization server is not told.                                                                       | `authentication/OAuth2AuthorizationCodeAuthenticationProvider.java`, `authentication/OAuth2RefreshTokenAuthenticationProvider.java`                                                       |
| fosite and Hydra   | Tokens are issued. Hydra has no user store; a deployer's `oauth2.token_hook` may refuse.                                      | Tokens are issued, unless a hook refuses.                                                                                        | Answered with the claims stored in the token's session.                                          | Nothing, unless the deployer calls the consent revocation API.                                                       | `hydra/oauth2/handler.go`, `hydra/oauth2/token_hook.go`, `hydra/consent/handler.go`                                                                                                       |
| node-oidc-provider | `invalid_grant`, when the deployer's `findAccount` returns `undefined`. The code is consumed before the account is looked up. | `invalid_grant`. The account is looked up before the reuse check, so a used refresh token for a removed account revokes nothing. | Refused with `invalid_token`.                                                                    | Nothing. Added back, the account's refresh tokens and access tokens work again, until they or the grant expire.      | `lib/actions/grants/authorization_code.js`, `lib/actions/grants/refresh_token.js`, `lib/helpers/grant_common.js` (`validateAccount`), `lib/shared/access_token.js`                        |
| Keycloak           | `invalid_grant`: the code names its user session, which no longer exists.                                                     | `invalid_grant`.                                                                                                                 | Refused, and introspection answers `active: false`: both look up the token's user session first. | The user's online and offline sessions are deleted. A user added back has none of them, and a new `sub`, by default. | `models/sessions/infinispan/InfinispanUserSessionProvider.java`, `protocol/oidc/endpoints/UserInfoEndpoint.java`, `services/util/UserSessionUtil.java`, `models/jpa/JpaUserProvider.java` |

The four split evenly on codes, refresh tokens and UserInfo. 3 of 4 do nothing
of their own when a user is removed; Keycloak alone deletes the sessions that
the user's codes and refresh tokens depend on.

pulsar's registry is a file read at start (ADR 0001), so it learns of a
removal only when it next looks an End-User up, and nothing can run when the
removal happens. A refresh checks the registry after the reuse check, so a
used refresh token still revokes its family. #53 made a code agree with that:
it is refused without being used up ([REQ-OAUTH-43](../requirements/rfc6749.md)).

## Rejected

- **Revoking on a replay or a reuse by any Client**, as fosite does: anyone
  who has seen a code or refresh token could end an End-User's offline access
  with any Client.
- **A grace period for a used refresh token**, which Hydra can be configured
  with: none of the four has one by default, and OAuth 2.1 §4.3.3 suggests
  sender-constrained refresh tokens instead against lost responses.
- **Rotating public Clients' refresh tokens only**, all that RFC 9700 §4.14.2
  requires. Only fosite and Hydra rotate every Client's by default, though
  each of the four can be configured to.
- **Finding the codes due for deletion by a join to the families**, as pulsar
  did when surveyed: each run checks every code kept for a family.
- **Deleting a used code at its own expiry**, as node-oidc-provider does: a
  valid replay after that would revoke nothing.
- **A second identifier, per family, on access tokens**: none of the four
  keeps two to revoke. A row per redeemed code, whose ID every token carries,
  is one identifier too, at the cost of a new table.
- **Redeeming a code whose End-User was removed**, as Spring and Hydra do: it
  would not agree with how pulsar answers their refresh tokens and at
  UserInfo.
- **Revoking at start the families of every Subject not in the registry**, the
  nearest pulsar can come to Keycloak's deletion at removal: it reads every
  family at each start, and replicas sharing PostgreSQL (ADR 0004) can run
  with different files during a rollout, so one could revoke for an End-User
  the others still accept.
- **Revoking a family when its refresh is refused for a missing End-User**:
  none of the four does.

## What would change the answer

- A specification that says whether a refresh without `openid` returns an ID
  token, or what becomes of a removed End-User's grants.
- Sender-constrained refresh tokens in pulsar, which RFC 9700 §4.14.2 offers
  instead of rotation.
