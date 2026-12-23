# OpenID Connect and OAuth: landscape for an OpenID Provider

Surveyed 2026-11-04 against primary sources: the IETF datatracker and RFC
Editor, openid.net, the OpenID conformance suite on GitLab, and
modelcontextprotocol.io. Rechecked against the same sources on 2026-12-23;
[what changed](#rechecked-2026-12-23) is listed at the end. Anything not
confirmed is marked **UNVERIFIED**.

## Conformance suite

**Running it locally and in CI** — fully headless.

- Prebuilt Docker stack: `docker-compose-prebuilt.yml` from
  <https://gitlab.com/openid/conformance-suite>; `IMAGE_TAG` pins a release
  (latest `release-v5.3.6`, 2026-12-22, whose notes say it "includes a
  security fix" and recommend it to anyone running their own instance:
  <https://gitlab.com/openid/conformance-suite/-/releases/release-v5.3.6>).
  The UI is served on
  `https://localhost.emobix.co.uk:8443/` once a hosts entry maps that name to
  127.0.0.1. <https://gitlab.com/openid/conformance-suite/-/wikis/Developers/Build-&-Run>
- CI driver: `scripts/run-test-plan.py` takes `plan-name[variant=…] config.json`
  pairs, reads `CONFORMANCE_SERVER` / `CONFORMANCE_TOKEN`, and supports
  `--expected-failures-file`, `--expected-skips-file`, `--export-dir`.
- Template to copy: the suite's own CI tests panva's node `oidc-provider` in a
  container (`docker-compose-localtest.yml`,
  `.gitlab-ci/local-provider-oidcc-conformance-config.json`,
  `.gitlab-ci/run-tests.sh`).
- Python tutorial: <https://gitlab.com/openid/conformance-suite-automated-testing-tutorial>

**Login and consent automation:** a `"browser"` array in the plan config.
Each entry has a URL `match` and `tasks` such as `["text","id","username","foo"]`,
`["click","name","submit"]`, `["wait","id","submission_complete",10]`; tasks
can be `"optional"` (useful for consent screens). Selenium runs inside the
suite. <https://gitlab.com/openid/conformance-suite/-/wikis/Design/BrowserControl>
Some modules end in a `REVIEW` state that needs a screenshot for certification.

**Run time:** no official figure (UNVERIFIED). Basic has about 35 modules and
some include deliberate waits (code reuse after 30 seconds, `max_age`), so
expect minutes per plan.

**OP plan names** (from `src/main/java/net/openid/conformance/openid/*TestPlan.java`):

| Profile                   | Plan                                                             |
| ------------------------- | ---------------------------------------------------------------- |
| Basic OP                  | `oidcc-basic-certification-test-plan`                            |
| Config OP                 | `oidcc-config-certification-test-plan` (1 module)                |
| Form Post                 | `oidcc-formpost-{basic,implicit,hybrid}-certification-test-plan` |
| RP-Initiated Logout       | `oidcc-rp-initiated-logout-certification-test-plan`              |
| Back-Channel Logout       | `oidcc-backchannel-rp-initiated-logout-certification-test-plan`  |
| Front-Channel Logout      | `oidcc-frontchannel-rp-initiated-logout-certification-test-plan` |
| Session Management        | `oidcc-session-management-certification-test-plan`               |
| Dynamic OP                | `oidcc-dynamic-certification-test-plan`                          |
| Implicit / Hybrid OP      | `oidcc-implicit-…`, `oidcc-hybrid-certification-test-plan`       |
| FAPI 2.0 Security Profile | `fapi2-security-profile-final-test-plan`                         |
| FAPI 2.0 Message Signing  | `fapi2-message-signing-final-test-plan`                          |

Variant selectors include `server_metadata=discovery|static`,
`client_registration=static_client|dynamic_client`, and for FAPI 2.0
`client_auth_type=mtls|private_key_jwt`.
<https://openid.net/certification/connect_op_testing/>

## Certification

- Fees (<https://openid.net/certification/fees/>, "subject to change"):
  OpenID Connect $700 members / $3,500 non-members "per new deployment",
  for as many profiles as are certified within a calendar year; FAPI
  $1,000 / $5,000. OP and RP deployments pay separately.
- Open-source fee waiver: the requester "must be an OpenID Foundation member
  in good standing" (the lowest membership price listed is $50,
  <https://openid.net/foundation/benefits-members/>), and no primary
  maintainer may be paid for work on the project. One waiver per project per
  year, with all profiles submitted at once; judged case by case.
  <https://openid.net/certification/open-source-project-certification-policy/>
- Process: run the plans on the hosted suite
  (<https://www.certification.openid.net/>), then submit the package, which
  "must be created by using the 'Publish for certification' button", with a
  signed Certification of Conformance and a version number
  (<https://openid.net/certification/op_submission/>). The OP must be
  publicly reachable for the hosted run. Whether results from a suite run
  locally are accepted is not stated (UNVERIFIED).
- Certification covers **one identified deployment**, not the software in
  general. The certification Terms and Conditions (effective 2015-02-19)
  permit the wording "[Implementer Name] has certified that [Deployment name
  and version] conforms to the [profile] of the OpenID Connect protocol",
  forbid implying the Foundation's endorsement, and require the mark to be
  removed if the certification is terminated or revoked.
- Individuals and small projects are on the certified list: Filip Skokan
  (node oidc-provider), Luiky Vasconcelos (go-oidc, Aug 2025), Yuta Hoshina
  (Authrim, Dec 2025), Thomas Meadows (zeroauthy, Oct 2026), Tiago Cardoso
  (rodauth-oauth). <https://openid.net/certification/certified-openid-providers-profiles/>

## Specification status

| Spec                                             | Status (2026-12-23)                                                                                                                    | Why it matters                                                                                                                                                                                                 |
| ------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| RFC 9700, OAuth 2.0 Security BCP                 | Published Jan 2025 (BCP 240); no errata. Its update, draft-ietf-oauth-security-topics-update-03 (2026-07-06), is a working group draft | Normative baseline: PKCE, exact redirect matching, no implicit or password grant, rotated or sender-constrained refresh tokens; access tokens SHOULD be sender-constrained; asymmetric client auth RECOMMENDED |
| OAuth 2.1                                        | draft-ietf-oauth-v2-1-18 (2026-12-11), still in the working group; IESG submission targeted Dec 2026                                   | MCP builds on it                                                                                                                                                                                               |
| RFC 10017, Browser-Based Apps                    | BCP, Aug 2026                                                                                                                          | Ranks BFF above token-mediating backend above browser-only                                                                                                                                                     |
| RFC 9068, JWT access tokens                      | Oct 2021                                                                                                                               | `typ: at+jwt`; local validation at resource servers                                                                                                                                                            |
| RFC 9207, `iss` parameter                        | Mar 2022                                                                                                                               | Mix-up defense; SHOULD in MCP 2026-07-28                                                                                                                                                                       |
| RFC 9126, PAR                                    | Sep 2021                                                                                                                               | Required by FAPI 2.0                                                                                                                                                                                           |
| RFC 9449, DPoP                                   | Sep 2023                                                                                                                               | Sender-constraining without mTLS                                                                                                                                                                               |
| RFC 8705, mTLS                                   | Feb 2020                                                                                                                               | Client auth and certificate-bound tokens                                                                                                                                                                       |
| RFC 10070, client assertion audience             | Proposed Standard, Nov 2026; updates RFC 7521, 7522, 7523 and 9126                                                                     | The issuer is the only `aud` of a client assertion; see [its survey](client-assertion-audience.md)                                                                                                             |
| RFC 8693, Token Exchange                         | Jan 2020                                                                                                                               | On-behalf-of and agent delegation                                                                                                                                                                              |
| RFC 10092, Identity and Authorization Chaining   | Proposed Standard, Dec 2026                                                                                                            | Crossing trust domains with token exchange and a JWT authorization grant                                                                                                                                       |
| RFC 9728, Protected Resource Metadata            | Apr 2025                                                                                                                               | Mandatory for MCP servers                                                                                                                                                                                      |
| RFC 8707, Resource Indicators                    | Feb 2020                                                                                                                               | MCP clients MUST send `resource`                                                                                                                                                                               |
| RFC 8725, JWT BCP                                | Feb 2020; 8725bis-10 at the RFC Editor                                                                                                 | Explicit typing, algorithm allow-lists                                                                                                                                                                         |
| RFC 10095, Protecting Credentials with HTTP APIs | BCP 249, Dec 2026                                                                                                                      | Authenticated endpoints SHOULD refuse credentials sent over plain HTTP and publish HSTS and HTTPS DNS records                                                                                                  |
| Client ID Metadata Document                      | draft-ietf-oauth-client-id-metadata-document-03 (2026-11-02)                                                                           | URL as `client_id`; preferred over DCR by MCP                                                                                                                                                                  |
| Identity Assertion Authorization Grant (ID-JAG)  | draft -06 (2026-10-31)                                                                                                                 | MCP Enterprise-Managed Authorization; Okta Cross App Access                                                                                                                                                    |
| Transaction Tokens                               | draft -11, waiting for write-up                                                                                                        | Workload call-chain context                                                                                                                                                                                    |
| SSF 1.0, CAEP 1.0, RISC 1.0                      | Final, Sep 2025                                                                                                                        | Real-time session revocation events                                                                                                                                                                            |
| FAPI 2.0                                         | Security Profile Final Feb 2025; Message Signing Final 2025-09-26                                                                      | Conformance plans exist for both                                                                                                                                                                               |
| OIDC logout specs                                | RP-Initiated, Front-Channel, Back-Channel, Session Management: Final Sep 2022                                                          | Front-channel and session management depend on third-party cookies and iframes                                                                                                                                 |
| OIDC Native SSO                                  | Second Implementer's Draft (Oct 2025)                                                                                                  | Not final                                                                                                                                                                                                      |
| First-Party Apps                                 | draft -04, waiting for write-up                                                                                                        | Native login without redirect                                                                                                                                                                                  |

OAuth 2.1 -18 changes or clarifies several rules that bear on an OP. Access
tokens "MUST conform to the token68 syntax". The token endpoint is to check
that `code_verifier` is present "if and only if" the authorization request
had a `code_challenge`. The server "MUST determine, based on a risk
assessment and their own policies, whether to issue refresh tokens to a
certain client". Protocol URLs MUST NOT use `http`, apart from the loopback
redirect URIs of native apps. `invalid_client` becomes an authorization
endpoint error code.
<https://www.ietf.org/archive/id/draft-ietf-oauth-v2-1-18.txt>

The RFC 9700 update draft adds four attacks: audience injection, account
takeover across OAuth toolkits, session fixation across users, and shared
consent at a broker. It leaves the first to the Client to prevent, and lets
the authorization server "restrict acceptance to its issuer identifier",
which RFC 10070 already requires.
<https://www.ietf.org/archive/id/draft-ietf-oauth-security-topics-update-03.txt>

OpenID Connect Core 1.0 is final with errata set 2; errata set 3 is still a
draft (-36), and openid/connect issue #2157, on how to publish it, is open.

## MCP authorization (spec revision 2026-07-28)

<https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization>,
still the current revision on 2026-12-23.

Requirements that land on the authorization server:

- Implement OAuth 2.1; clients MUST use PKCE with S256 and refuse to proceed if
  `code_challenge_methods_supported` is missing.
- Offer RFC 8414 metadata or OIDC Discovery; with the latter,
  `code_challenge_methods_supported` MUST be included.
- Clients MUST send RFC 8707 `resource` in both authorization and token
  requests; MCP servers MUST validate audience and MUST NOT pass tokens
  through; MCP servers MUST serve RFC 9728 metadata.
- Client registration order: pre-registration, then Client ID Metadata
  Documents (SHOULD; advertise `client_id_metadata_document_supported`), then
  DCR (RFC 7591), which MCP now deprecates. With CIMD the AS MUST check that
  the document's `client_id` equals its URL and SHOULD guard against SSRF.
- Exact redirect matching, refresh-token rotation for public clients,
  short-lived tokens; `iss` (RFC 9207) SHOULD, expected to become MUST, and
  advertised with `authorization_response_iss_parameter_supported`.
- Extensions marked stable: Enterprise-Managed Authorization (ID-JAG) and
  OAuth Client Credentials. DPoP and workload identity federation are
  experimental. <https://github.com/modelcontextprotocol/ext-auth>

**Market demand:** Auth0 "Auth for MCP" GA 2026-05-06 (CIMD, token exchange,
resource indicators); WorkOS AuthKit, Descope and Stytch ship MCP
authorization servers. The OpenID Foundation runs an AI Identity Management
community group (whitepaper 2025-10-07).
<https://auth0.com/blog/auth0-auth-for-mcp-servers-generally-available/>,
<https://workos.com/docs/authkit/mcp>

**A second oracle:** since v0.2.0 (2026-12-17) the MCP conformance suite tests
an authorization server directly:
`npx @modelcontextprotocol/conformance authorization --url <issuer>`. It has
three scenarios: the metadata endpoint, the authorization code grant (which
needs `--client-id`) and DPoP. The metadata scenario warns when
`client_id_metadata_document_supported` is not `true`, so a provider with a
static registry gets that warning. The older `--suite auth` tests MCP
clients, not servers. Not run against pulsar.
<https://github.com/modelcontextprotocol/conformance/tree/v0.2.0>

## Go OpenID Provider projects

| Project                  | Status                                                                                                                                    |
| ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------- |
| `luikyv/go-oidc` v0.25.0 | MIT OP library; certified Basic, Implicit, Hybrid, Config, Dynamic (Aug 2025, for >= 0.11.0); README claims FAPI 1.0/2.0                  |
| `zitadel/oidc` v3.56.0   | The library's RP is certified, and OP certification is a stated goal; the ZITADEL product was certified for Basic OP at 1.53.1 (Nov 2021) |
| Authelia v4.39.28        | Certified Basic, Implicit, Hybrid, Config, Form Post (4.39, May 2025)                                                                     |
| Ory Hydra v26.2.0        | Certified OP (v1.0.0 listing, 2018)                                                                                                       |
| `ory/fosite`             | Last tag v0.49.0 (Dec 2024)                                                                                                               |
| Dex v2.46.1              | Not on the certified OP list                                                                                                              |
| `coreos/go-oidc` v3.22.0 | RP only                                                                                                                                   |

## Relying-party and resource-server practice

**Browser sessions versus JWTs.** Authoritative guidance steers browser
sign-in to cookie sessions rather than JWTs held by JavaScript:

- OWASP JWT cheat sheet: using JWTs for stateless user sessions "is frowned
  upon"; revocation needs a deny list anyway.
  <https://cheatsheetseries.owasp.org/cheatsheets/JSON_Web_Token_Cheat_Sheet.html>
- OWASP Session Management: do not store tokens in `localStorage` or
  `sessionStorage`. <https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html>
- A BFF is "strongly recommended for business applications, sensitive
  applications, and applications that handle personal data" (RFC 10017 §6.1):
  tokens stay server-side; the browser holds a `Secure`, `HttpOnly` cookie
  (`__Host-Http-` prefix, `SameSite=Strict`) with CSRF defense. Server-side
  session stores are "only recommended in small-scale scenarios"; encrypted
  cookie sessions are acceptable because revocation comes from revoking the
  tokens.

**Where JWTs still belong:**

- The `id_token` is consumed once at login to establish the RP's own session;
  it is neither a session token nor an API credential.
- Access tokens to APIs may be JWTs (RFC 9068) or opaque tokens checked by
  introspection (RFC 7662; RFC 9701 for signed responses).
- Resource-server validation (RFC 9068 §4, RFC 8725): require `typ` =
  `at+jwt`; allow-list `alg`, never `none`; check `iss`, `aud` includes this
  resource, `exp`, and scopes; do not follow `jku`/`x5u` blindly.

**Service to service is not "bare JWT preferred."** RFC 9700 says access
tokens SHOULD be sender-constrained (mTLS or DPoP) and audience-restricted,
and RECOMMENDS asymmetric client authentication (mTLS or `private_key_jwt`).
SPIFFE's JWT-SVID spec concedes bearer JWT-SVIDs "are susceptible to replay
attacks"; IETF WIMSE drafts define key-bound workload tokens.
<https://github.com/spiffe/spiffe/blob/main/standards/JWT-SVID.md>

**Other clients and lifecycle:**

- Native apps: RFC 8252 (system browser, PKCE, claimed HTTPS or loopback
  redirects).
- Refresh tokens: public clients need rotation with reuse detection or
  sender-constraining.
- Logout: RP-Initiated plus Back-Channel Logout is the robust pair; SSF/CAEP
  for continuous revocation.

## Implications for scope

- Core profiles worth passing: Basic, Config, Form Post (basic),
  RP-Initiated Logout, Back-Channel Logout.
- Low value or discouraged: Implicit and Hybrid (RFC 9700 and OAuth 2.1
  discourage implicit); Front-Channel Logout and Session Management (fragile
  in modern browsers); Dynamic OP (DCR deprecated by MCP in favor of CIMD).
- `private_key_jwt` follows directly from RFC 9700's recommendation; DPoP is
  the lighter path to sender-constrained tokens: FAPI 2.0 accepts it, and MCP
  has an experimental extension for it.
- FAPI 2.0 Security Profile is achievable for a solo implementer (go-oidc is
  the precedent); Message Signing is the hardest.
- Until certified, describe results as "passes the OpenID conformance suite
  for profiles X" with links to public plan results, dates and commits.

## Rechecked 2026-12-23

Changed:

- Conformance suite: `release-v5.3.4` -> `release-v5.3.6`. No module of the
  Config OP, Basic OP, Form Post Basic or RP-Initiated Logout plans changed
  between them
  ([diff](https://gitlab.com/openid/conformance-suite/-/compare/release-v5.3.4...release-v5.3.6)),
  though shared conditions they may use did. The security fix appears to be
  the one that stops the scripted browser from loading `file:` URLs; that is
  inferred from the diff, since the notes do not name it. No plan was rerun
  at 5.3.6 for this survey.
- Basic OP modules: about 37 -> about 35, counted in `OIDCCBasicTestPlan.java`.
- OAuth 2.1: -17 -> -18, with the requirements described above
  ([draft](https://datatracker.ietf.org/doc/draft-ietf-oauth-v2-1/)).
- New RFCs: [10070](https://www.rfc-editor.org/rfc/rfc10070) (November),
  [10092](https://www.rfc-editor.org/rfc/rfc10092) and
  [10095](https://www.rfc-editor.org/rfc/rfc10095) (December).
- Fee waiver: "not paid by an employer to work on the project" -> not paid
  for the work at all, and the requester must be a member
  ([policy](https://openid.net/certification/open-source-project-certification-policy/)).
- Use of the mark: an unconfirmed 2026-06 trademark policy, which was not
  found -> the certification Terms and Conditions.
- Zitadel: "Only the RP is certified" -> the product has a 2021 Basic OP
  listing ([list](https://openid.net/certification/certified-openid-providers-profiles/)).
  "Thomas Meadow" -> "Thomas Meadows". Authelia added.
- MCP conformance suite: `--suite auth` for servers -> the `authorization`
  command; the scenario list is no longer unverified.
- Library versions, from each project's release tags.

New security advisories since the survey date were looked for on GitHub.
They were in the providers' own code, not in the protocols: Keycloak fixed a
critical reset-credentials bypass (CVE-2026-18963, in 26.7.2 and
backports), and Zitadel an authorization code not reliably bound to the
user who signed in
([GHSA-3985-45jm-558m](https://github.com/zitadel/zitadel/security/advisories/GHSA-3985-45jm-558m),
in 4.20.3). None was found for Hydra, node-oidc-provider, Dex, Authelia,
Spring or go-oidc.

Confirmed unchanged: the certification fees, the status of the FAPI 2.0,
logout, Shared Signals and Native SSO specifications, the Client ID Metadata
Document (-03) and ID-JAG (-06) drafts, the MCP revision, and the OWASP and
SPIFFE quotations. Not confirmed: how long a plan takes, and whether
results from a local suite are accepted for certification.
