---
checked: 2026-12-23
decides:
  - docs/adr/0007-a-machine-clients-sub-is-its-client-id.md
  - internal/oidc/token.go
---

# The client credentials grant

Surveyed 2026-11-10 for #88, and rechecked 2026-12-23. It asks how pulsar
should give a Client access tokens of its own, with no End-User: which
Clients may use the client credentials grant, and how one is allowed to;
which scopes and which audience its access token gets, with and without
`scope` and `resource`; what its `sub` is, and how that is kept from
colliding with an End-User's; and whether a refresh token or an ID token
comes with it. #88 decided and is implemented;
[ADR 0007](../adr/0007-a-machine-clients-sub-is-its-client-id.md) records
the choice of `sub`.

## The answer

- **Confidential Clients only,** as RFC 6749 §4.4 and OAuth 2.1 §4.2
  require. A public Client that asks gets `unauthorized_client`, as Keycloak
  answers it.
- **Opt in by `grant_types`,** with RFC 7591's name and values. Left out, it
  means `authorization_code` and `refresh_token`, a departure from RFC 7591's
  default of `authorization_code` alone, so that registries written before
  keep working. A Client that has not opted in gets `unauthorized_client`.
- **One Client, one kind of grant.** A Client of this grant lists
  `client_credentials` and nothing else, so it acts either for End-Users or
  for itself, never both, and a token's `sub` tells which.
- **`resource` is required;** without it the request gets `invalid_target`. A
  token for pulsar's UserInfo would make no sense with no End-User, and no
  open-source provider issues a JWT for a Resource Server without being told
  which.
- **`scope` is required,** and checked against the scopes the registry lists
  for the Client; a request without it, or for a scope not listed, gets
  `invalid_scope`. A scope of another Resource Server than the `resource`
  gets `invalid_target`.
- **`sub` is the `client_id`,** and no `client_id` may have the form of an
  End-User's Subject, a UUID, so the two are apart by form.
- **One JWT access token, and nothing else:** no refresh token and no ID
  token. It lives ten minutes and is not recorded: UserInfo refuses it by its
  `aud`, and the revocation endpoint answers it with 200 and revokes nothing,
  as RFC 7009 §3 describes self-contained tokens that live until they expire.

## What was read

Open-source providers were read from their source at their releases:
node-oidc-provider v9.16.3, Ory Hydra v26.2.0 (which vendors fosite as
`fosite/`), Keycloak 26.8.4 (paths under
`services/src/main/java/org/keycloak/` unless given in full), Spring
Authorization Server in Spring Security 7.2.1 (module
`oauth2/oauth2-authorization-server`, paths under
`src/main/java/org/springframework/security/oauth2/server/authorization/`),
Zitadel v4.23.2 with the library it pins, `github.com/zitadel/oidc/v3`
v3.47.5, cited as `oidc/v3:<path>`, Dex v2.46.1 and Authelia v4.39.28. The
OpenID conformance suite was read at `release-v5.3.6`; none of the plans pulsar
runs, Config OP, Basic OP, Form Post Basic and RP-Initiated Logout, uses the
grant.

Auth0, Okta and Microsoft Entra ID were read from their documentation on
2026-11-10 and again on 2026-12-23, at the URLs given. OAuth 2.1 was read as
draft-ietf-oauth-v2-1-18 (2026-12-11), which is still a draft. Anything not
confirmed is marked **UNVERIFIED**.

## What the specifications require

### RFC 6749 and OAuth 2.1

- §1.3.4: client credentials "can be used as an authorization grant when the
  authorization scope is limited to the protected resources under the control
  of the client, or to protected resources previously arranged with the
  authorization server." RFC 6749 names no way to record which Clients may
  use the grant or which scopes they may get.
- §3.3: "If the client omits the scope parameter when requesting
  authorization, the authorization server MUST either process the request
  using a pre-defined default value or fail the request indicating an invalid
  scope."
- §4.4: "The client credentials grant type MUST only be used by confidential
  clients."
- §4.4.3: "A refresh token SHOULD NOT be included."
- §5.2, `unauthorized_client`: "The authenticated client is not authorized to
  use this authorization grant type."

OAuth 2.1 draft -18 repeats §4.4 in its §4.2, §3.3's rule for an omitted
`scope` in its §1.4.1, and `unauthorized_client` in its §3.2.4. It does not
repeat §4.4.3's sentence on refresh tokens.

Sources: <https://www.rfc-editor.org/rfc/rfc6749>,
<https://www.ietf.org/archive/id/draft-ietf-oauth-v2-1-18.txt>.

### RFC 9700

- §2.3 asks that the privileges of an access token "SHOULD be restricted to
  the minimum required for the particular application or use case", and
  that access tokens "SHOULD be audience-restricted to a specific resource
  server" (REQ-BCP-14, REQ-BCP-15).
- §2.5: "It is RECOMMENDED to use asymmetric cryptography for client
  authentication, such as mutual TLS for OAuth 2.0 [RFC8705] or signed JWTs
  ("Private Key JWT") in accordance with [RFC7521] and [RFC7523]."
- §4.15, "Client Impersonating Resource Owner", is the only section that
  names the grant. Quoting RFC 9068's `sub`, it says: "If both options are
  possible, a resource server may mistake a client's identity for the
  identity of a resource owner."
- §4.15.1: "Authorization servers SHOULD NOT allow clients to influence
  their client_id or any other claim that could cause confusion with a
  genuine resource owner if a common namespace for client IDs and user
  identifiers exists, such as in the sub claim example from [RFC9068]
  shown in Section 4.15 above. Where this cannot be avoided, authorization
  servers MUST provide other means for the resource server to distinguish
  between the two types of access tokens."

Source: <https://www.rfc-editor.org/rfc/rfc9700>.

### RFC 9068

- §2.2: "sub REQUIRED [...] In cases of access tokens obtained through
  grants where no resource owner is involved, such as the client
  credentials grant, the value of "sub" SHOULD correspond to an identifier
  the authorization server uses to indicate the client application."
- §3: "If the request does not include a "resource" parameter, the
  authorization server MUST use a default resource indicator in the "aud"
  claim. If a "scope" parameter is present in the request, the
  authorization server SHOULD use it to infer the value of the default
  resource indicator" (REQ-AT-5, REQ-AT-14).
- §5 asks that, where the `client_id` is the `sub`, "the authorization server
  should prevent clients from registering an arbitrary client_id value".

Source: <https://www.rfc-editor.org/rfc/rfc9068>.

### RFC 8707

- §2 defines `invalid_target`: "The requested resource is invalid, missing,
  unknown, or malformed." It "can also be used to inform the client that it
  has requested an invalid combination of resource and scope."
- §2.1, for authorization requests, lets the server use "a predefined
  default resource value" when `resource` is omitted, or refuse such requests
  with `invalid_target`.
- §2.2, for token requests, leaves the values accepted to the server's "sole
  discretion based on local policy or configuration." Nothing in RFC 8707
  says whether to refuse or to use a default for this grant.

Source: <https://www.rfc-editor.org/rfc/rfc8707>.

### RFC 7591 metadata

pulsar has no Dynamic Client Registration (ADR 0001), but its registry names
Client members as RFC 7591 §2 does. Two serve this grant:

- `grant_types`: "Array of OAuth 2.0 grant type strings that the client can
  use at the token endpoint". "If omitted, the default behavior is that the
  client will use only the "authorization_code" Grant Type."
- `scope`: "String containing a space-separated list of scope values (as
  described in Section 3.3 of OAuth 2.0 [RFC6749]) that the client can use
  when requesting access tokens."

`redirect_uris` are "for use in redirect-based flows such as the
authorization code and implicit flows", so a Client of this grant registers
none.

§5, on registering the grant apart: "the "authorization_code" grant type is
used to represent access on behalf of an end-user, but the
"client_credentials" grant type represents access on behalf of the client
itself. For security reasons, an authorization server could require that
different scopes be used for these different use cases, and, as a
consequence, it MAY disallow these two grant types from being registered
together by the same client."

Source: <https://www.rfc-editor.org/rfc/rfc7591>.

### OpenID Connect and MCP

OpenID Connect Core 1.0 §2: "The ID Token is a security token that contains
Claims about the Authentication of an End-User by an Authorization Server
when using a Client". With no End-User, there is nothing for an ID token to
be about.

MCP's client credentials extension, "stable", revision 2026-07-28, calls JWT
authentication per RFC 7523 §2.2 "RECOMMENDED", beside a client secret. Both
of its example token requests carry `resource` and `scope`.

Sources: <https://openid.net/specs/openid-connect-core-1_0.html>,
<https://github.com/modelcontextprotocol/ext-auth/tree/7b5b697afaf985f029c25b70147c9689d75e0ab6>.

## What providers do

### Allowing a Client, and public Clients

| Provider           | How a Client is allowed                                                                                                                                                                                           | Not allowed                                                                                                                                                    | Public Client                                                                                                                                                                                         | Source                                                                                                                                                                                            |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| node-oidc-provider | The server's `features.clientCredentials`, `{ enabled: false }` by default, and `client_credentials` in the Client's `grant_types`, whose default is `['authorization_code']`.                                    | `unauthorized_client`, "requested grant type is not allowed for this client" (`invalid_request` before 9.15.0); `unsupported_grant_type` with the feature off. | Not refused: no check found in the grant, the token endpoint or the client schema (**UNVERIFIED** that a `none` Client with the grant gets a token).                                                  | `lib/helpers/defaults.js`, `lib/consts/client_attributes.js`, `lib/actions/token.js`                                                                                                              |
| Ory Hydra          | `client_credentials` in the Client's `grant_types`, whose default is `authorization_code` alone. The server always offers the grant.                                                                              | `unauthorized_client`, "The OAuth 2.0 Client is not allowed to use authorization grant 'client_credentials'."                                                  | `invalid_grant`, "The OAuth 2.0 Client is marked as public and is thus not allowed to use authorization grant 'client_credentials'."                                                                  | `client/client.go` (`GetGrantTypes`), `fosite/handler/oauth2/flow_client_credentials.go`                                                                                                          |
| Keycloak           | "Service account roles" (`serviceAccountsEnabled`) on the Client, off by default; enabling it creates a service account user.                                                                                     | `unauthorized_client`, HTTP 401, "Client not enabled to retrieve service account".                                                                             | `unauthorized_client`, HTTP 401, "Public client not allowed to retrieve service account".                                                                                                             | `protocol/oidc/grants/ClientCredentialsGrantType.java`                                                                                                                                            |
| Spring AS          | `AuthorizationGrantType.CLIENT_CREDENTIALS` among the RegisteredClient's grant types, which have no default ("authorizationGrantTypes cannot be empty").                                                          | `unauthorized_client`, without a description.                                                                                                                  | No check in the grant; a public Client is authenticated only for a token request with PKCE, so this one is not authenticated and by default gets a bare HTTP 401 (inferred from the source, not run). | `client/RegisteredClient.java`, `authentication/OAuth2ClientCredentialsAuthenticationProvider.java`                                                                                               |
| Zitadel            | Not an OIDC application at all: `client_id` names a machine user ("service account") with a generated client secret.                                                                                              | `invalid_request` ("Errors.User.Machine.Secret.NotExisting") for a human user or a machine user without a secret.                                              | Not applicable: the machine user always has a secret.                                                                                                                                                 | `internal/api/oidc/client_credentials.go`, `internal/api/oidc/client.go`                                                                                                                          |
| Dex                | `client_credentials` in the server-wide `oauth2.grantTypes`, not in its default (since v2.46.0).                                                                                                                  | Not applicable: once on, every confidential Client may use it.                                                                                                 | `unauthorized_client`, "Public clients cannot use client_credentials grant."                                                                                                                          | `server/grants/clientcredentials.go`, `cmd/dex/config.go`, `pkg/featureflags/set.go`                                                                                                              |
| Authelia           | `client_credentials` in the Client's `grant_types`.                                                                                                                                                               | `unauthorized_client`.                                                                                                                                         | `invalid_grant`.                                                                                                                                                                                      | `internal/oidc/`, library `authelia.com/provider/oauth2` v0.3.2                                                                                                                                   |
| Auth0              | A "client grant" authorizing the application for the API: "only applications with a client grant defined can get an access token for the API". The grant type is enabled on confidential applications by default. | Not stated.                                                                                                                                                    | "Public applications cannot use the `client_credentials` grant type."                                                                                                                                 | [API access policies](https://auth0.com/docs/get-started/apis/api-access-policies-for-applications), [grant types](https://auth0.com/docs/get-started/applications/application-grant-types)       |
| Okta               | A service app ("API Services"), and an access policy rule of the custom authorization server whose grant types include it: "If no matching rule is found, then the authorization request fails."                  | Not stated.                                                                                                                                                    | Not stated.                                                                                                                                                                                           | [Client credentials](https://developer.okta.com/docs/guides/implement-grant-type/clientcreds/main/), [authorization servers](https://developer.okta.com/docs/guides/customize-authz-server/main/) |
| Microsoft Entra ID | "You must use application permissions, also known as app roles, that are granted by an admin or by the API's owner."                                                                                              | Not stated.                                                                                                                                                    | Not stated.                                                                                                                                                                                           | [Client credentials flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-client-creds-grant-flow)                                                                            |

Every provider but Zitadel, where any machine user with a secret may use it,
and Dex, which turns it on for the whole server, makes the grant something a
Client is given rather than has: off by default per Client in
node-oidc-provider, Hydra, Keycloak, Spring and Authelia, and tied to an
authorization per API in Auth0, whose confidential applications have the
grant type on by default, and in Entra. The five that are off by default per
Client answer a Client not allowed with `unauthorized_client`; Zitadel uses
`invalid_request`. Hydra, Keycloak, Dex and Authelia refuse public Clients
explicitly. Keycloak, Hydra and Auth0 allow one Client both this grant and the
code flow.

### Scopes

| Provider           | Which scopes a Client may get                                                                                                                                     | A scope outside them                                                                              | No `scope` sent                                                                                                                                                                    | Source                                                                                                                                                                                                         |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| node-oidc-provider | Its "static" scopes, limited by the Client's `scope` metadata if set; with a `resource`, those of the Resource Server.                                            | `invalid_scope`, "requested scope is not allowed", for a static scope; an unknown one is dropped. | None: `scope: scopes.join(' ') \|\| undefined`.                                                                                                                                    | `lib/helpers/grant_authorization.js`, `lib/shared/check_resource.js`, `lib/actions/grants/client_credentials.js`                                                                                               |
| Ory Hydra          | The Client's `scope`, matched by the scope strategy (wildcard by default).                                                                                        | `invalid_scope`, "The OAuth 2.0 Client is not allowed to request scope '%s'."                     | None, unless `oauth2.client_credentials.default_grant_allowed_scope` is on, which grants all of the Client's scopes.                                                               | `fosite/handler/oauth2/flow_client_credentials.go`, `oauth2/handler.go`, `driver/config/provider.go`                                                                                                           |
| Keycloak           | The Client's default client scopes, plus optional ones requested; roles are the intersection of the Client's role scope mappings and the service account's roles. | `invalid_scope`, "Invalid scopes: ...".                                                           | The Client's default client scopes.                                                                                                                                                | `protocol/oidc/grants/OAuth2GrantTypeBase.java`, `docs/documentation/server_admin/topics/clients/oidc/proc-using-a-service-account.adoc`                                                                       |
| Spring AS          | The RegisteredClient's `scopes`.                                                                                                                                  | `invalid_scope`.                                                                                  | None.                                                                                                                                                                              | `authentication/OAuth2ClientCredentialsAuthenticationValidator.java`                                                                                                                                           |
| Zitadel            | OpenID Connect's scopes and its own `urn:zitadel:...` scopes; roles from the machine user's grants.                                                               | Dropped without an error.                                                                         | Refused, `invalid_request`: "The scope of your request is missing. Please ensure some scopes are requested."                                                                       | `oidc/v3:pkg/op/auth_request.go`, `internal/api/oidc/token.go`                                                                                                                                                 |
| Dex                | `openid`, `email`, `profile` and `groups`; `offline_access` is refused.                                                                                           | `invalid_scope`.                                                                                  | Not surveyed.                                                                                                                                                                      | `server/grants/clientcredentials.go`                                                                                                                                                                           |
| Authelia           | The Client's `scopes`.                                                                                                                                            | `invalid_scope`.                                                                                  | None, unless the Client is configured to get its scopes implicitly.                                                                                                                | `internal/oidc/`, library `authelia.com/provider/oauth2` v0.3.2                                                                                                                                                |
| Auth0              | "The permissions you define in the client grant are the ones the application is authorized to receive in the access token."                                       | Not stated.                                                                                       | Not stated. Under per-app authorization, "you must explicitly provide the required scopes as part of the token request."                                                           | [Client grants](https://auth0.com/docs/get-started/applications/application-access-to-apis-client-grants), [API access policies](https://auth0.com/docs/get-started/apis/api-access-policies-for-applications) |
| Okta               | The scopes the access policy allows.                                                                                                                              | Rejected, by the documentation of 2026-11-10; the sentence was not found again (**UNVERIFIED**).  | `scope` "Must be at least one custom scope that you create", though the policy's default scopes may let a request leave it out.                                                    | [Client credentials](https://developer.okta.com/docs/guides/implement-grant-type/clientcreds/main/), [authorization servers](https://developer.okta.com/docs/guides/customize-authz-server/main/)              |
| Microsoft Entra ID | The application permissions granted to the Client for the resource.                                                                                               | `invalid_scope`, "AADSTS70011".                                                                   | Required: `scope` is the resource's identifier "suffixed with .default", which grants "all the direct application permissions you have configured for your app" for that resource. | [Client credentials flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-client-creds-grant-flow)                                                                                         |

node-oidc-provider, Hydra, Keycloak, Spring and Authelia keep a per-Client
list of the scopes it may get, and refuse a scope outside it with
`invalid_scope` (node-oidc-provider for static scopes only). Without `scope`, the providers split: node-oidc-provider,
Spring and Hydra by default grant no scope; Keycloak grants the Client's
defaults; Zitadel and Okta refuse the request, though Okta may not where a
policy has default scopes; Entra makes the `scope` name the resource and so
requires it.

### Audience

No open-source provider refuses a request that names no audience, but
none issues a JWT access token for a Resource Server without one: they
issue no audience, an opaque token, or a fixed one. Of the vendors, Auth0
and Entra require the request to name the API, by `audience`, unless the
tenant sets a "Default Audience", or by `scope`.

Sources: node-oidc-provider `lib/actions/grants/client_credentials.js`,
`lib/models/formats/jwt.js`; Hydra `fosite/audience_strategy.go`,
`fosite/token/jwt/claims_jwt.go`; Keycloak
`protocol/oidc/mappers/AudienceResolveProtocolMapper.java`,
`protocol/oidc/resourceindicators/`; Spring `token/JwtGenerator.java`; Zitadel
`internal/api/oidc/token_client_credentials.go`; Auth0's
[Get token](https://auth0.com/docs/api/authentication/client-credential-flow/get-token)
and [tenant settings](https://auth0.com/docs/get-started/tenant-settings);
Entra's
[client credentials flow](https://learn.microsoft.com/en-us/entra/identity-platform/v2-oauth2-client-creds-grant-flow).

### `sub`, refresh tokens and ID tokens

Two designs answer RFC 9700 §4.15:

- The `client_id` as `sub`, as RFC 9068 §2.2 suggests: node-oidc-provider
  (`lib/models/formats/jwt.js`), Hydra (`oauth2/handler.go`) and Spring
  (`token/JwtGenerator.java`), and Auth0 with a suffix that no user
  identifier has, `...@clients`
  ([access token profiles](https://auth0.com/docs/secure/tokens/access-tokens/access-token-profiles)).
  No check of the `client_id` against user identifiers was found in the three
  open-source providers; Auth0's suffix keeps the two apart by form.
- A user record for the Client, whose identifier is its `sub`: Keycloak, a
  UUID like any user's
  (`protocol/oidc/grants/ClientCredentialsGrantType.java`), and Zitadel
  (`internal/api/oidc/token_client_credentials.go`). Clients and End-Users
  then share one namespace, and one identifier cannot be both.

No provider issues a refresh token by default; Keycloak can be configured
to, and calls the switch deprecated. Keycloak and Zitadel issue an ID token
when `openid` is requested, since a service account is a user for them;
node-oidc-provider, Hydra and Spring never do.

## Rejected

- **A default for `scope` or `resource`:** RFC 6749 §3.3 and RFC 8707 §2.1
  would let pulsar fill in the Client's registered scopes, or its one
  Resource Server; Hydra offers the scope default as an option, and Keycloak
  applies one. Least privilege and one rule for every grant argue for
  refusing.
- **One Client for this grant and the code flow,** as Keycloak, Hydra and
  Auth0 allow: a token's `sub` would no longer tell for whom the Client acts.
- **A user record per Client,** as in Keycloak and Zitadel: it does not fit a
  registry whose End-Users are people who sign in.
- **`client_secret_basic` for the worker:** `golang.org/x/oauth2` v0.38.0
  supports it as it is, while `private_key_jwt` takes a token source of the
  example's own that signs an assertion with go-jose for each request; the
  examples show the method RFC 9700 §2.5 recommends.

## What would change the answer

- A consumer that needs a default `resource` or `scope`, or one Client for
  both kinds of grant: RFC 6749, RFC 8707 and RFC 7591 allow either choice.
- OAuth 2.1, still a draft, changing what it says of this grant.
- For `sub`, little: it is hard to change once Resource Servers rely on it.
