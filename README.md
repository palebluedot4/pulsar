# pulsar

[![CI](https://github.com/palebluedot4/pulsar/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/palebluedot4/pulsar/actions/workflows/ci.yml?query=branch%3Amain)
[![Integration](https://github.com/palebluedot4/pulsar/actions/workflows/integration.yml/badge.svg?branch=main)](https://github.com/palebluedot4/pulsar/actions/workflows/integration.yml?query=branch%3Amain)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/palebluedot4/pulsar/badge)](https://scorecard.dev/viewer/?uri=github.com/palebluedot4/pulsar)

A reference OpenID Provider in Go, built by AI agents under controls that each say why they exist

The provider is the artifact; the method is the subject. Each control also says
what proves that it works, or that nothing does yet. What the specifications
require of the provider is quoted under IDs, and a test cites the IDs it
proves.

> [!IMPORTANT]
> pulsar is a reference implementation, not for production use. The scope
> below is implemented, and nothing more is planned. While the repository is
> archived, no issue, pull request or security report is answered.

## Evidence

- **Conformance.** CI runs four plans of the OpenID conformance suite
  (`release-v5.3.6`) on every pull request and push to `main`: Config OP,
  Basic OP, Form Post Basic and RP-Initiated Logout. It fails on any warning,
  skip or failure not accepted with a reason, and the
  [recorded run](conformance/README.md#results) had none. Some modules leave a
  page for a person to judge, which no one has done. This is not an OpenID
  certification.
- **Requirements.** Each entry in
  [docs/requirements/](docs/requirements/README.md) quotes a clause under an
  ID, and the gate fails on an ID no test cites. Where pulsar departs from
  one, the entry says so and why. Not every specification was read statement by
  statement; that document says which were.
- **Mutation testing** of security-critical packages, with every mutant that
  lived classed by reading the code:
  [docs/mutation-testing.md](docs/mutation-testing.md) has the scores, each of
  the commit it names.
- **Interoperability.** [examples/](examples/README.md) holds a web app, an
  API, a command-line app and a worker that use `golang.org/x/oauth2`,
  `go-oidc` and `go-jose` against pulsar over the network, in CI.
- **Evals.** The one skill written here,
  [right-sizing](.claude/skills/right-sizing/SKILL.md), was evaluated before it
  was adopted; [its results](.claude/skills/right-sizing/evals/results.md) record
  what it changed.

## Quickstart

With Go, openssl and a running PostgreSQL 18:

```sh
git clone https://github.com/palebluedot4/pulsar.git && cd pulsar
createdb -h localhost pulsar
# Once per database; every later start needs the same value.
export PULSAR_SECRET="$(openssl rand -base64 32)"
PULSAR_ISSUER=http://localhost:8080 \
  PULSAR_DATABASE_URL='postgres://localhost:5432/pulsar?sslmode=disable' \
  PULSAR_REGISTRY=conformance/registry.json \
  go run ./cmd/pulsar
```

Without a PostgreSQL 18, `make db` starts an empty one in Docker (Compose v2)
on port 5433, and `make db-stop` deletes it. Then skip `createdb`, and set
`PULSAR_DATABASE_URL` to
`postgres://postgres@127.0.0.1:5433/postgres?sslmode=disable`.

Then, from another shell:

```sh
curl -i localhost:8080/.well-known/openid-configuration
curl -i localhost:8080/jwks
curl -i localhost:8080/readyz
```

`conformance/registry.json` lists only the conformance suite's Clients,
which redirect to the suite, and an End-User whose password is published.
To sign someone in, name a registry of your own
([configuration.md](docs/configuration.md#the-registry)), or follow
[examples/](examples/README.md#running-them-by-hand).

## What it implements

[docs/behavior.md](docs/behavior.md) describes what pulsar does with each,
by endpoint.

| Specification                                                                                                                                  | What pulsar implements                                                                         | Requirements                                                                       |
| ---------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)                                                               | Authorization code flow, ID token, UserInfo, `prompt`, `max_age`, `claims`; no request objects | [core](docs/requirements/openid-connect-core-1.0.md)                               |
| [OpenID Connect Discovery 1.0](https://openid.net/specs/openid-connect-discovery-1_0.html), [RFC 8414](https://www.rfc-editor.org/rfc/rfc8414) | The discovery document                                                                         | [discovery](docs/requirements/openid-connect-discovery-1.0.md)                     |
| [RP-Initiated Logout 1.0](https://openid.net/specs/openid-connect-rpinitiated-1_0.html)                                                        | The logout endpoint, with confirmation every time                                              | [logout](docs/requirements/openid-connect-rpinitiated-1.0.md)                      |
| [Error Code unmet_authentication_requirements 1.0](https://openid.net/specs/openid-connect-unmet-authentication-requirements-1_0.html)         | The error for an essential `acr` with a value, since pulsar never returns `acr`                | [unmet](docs/requirements/openid-connect-unmet-authentication-requirements-1.0.md) |
| [Form Post Response Mode](https://openid.net/specs/oauth-v2-form-post-response-mode-1_0.html)                                                  | `response_mode=form_post`                                                                      | [form post](docs/requirements/oauth-v2-form-post-response-mode-1.0.md)             |
| [RFC 6749](https://www.rfc-editor.org/rfc/rfc6749) OAuth 2.0                                                                                   | Authorization code, refresh token and client credentials grants                                | [rfc6749](docs/requirements/rfc6749.md)                                            |
| [RFC 6750](https://www.rfc-editor.org/rfc/rfc6750) Bearer Token Usage                                                                          | Bearer tokens at UserInfo, in the header or the body                                           | [rfc6750](docs/requirements/rfc6750.md)                                            |
| [RFC 7009](https://www.rfc-editor.org/rfc/rfc7009) Token Revocation                                                                            | The revocation endpoint                                                                        | [rfc7009](docs/requirements/rfc7009.md)                                            |
| [RFC 7517](https://www.rfc-editor.org/rfc/rfc7517) JWK, [RFC 7518](https://www.rfc-editor.org/rfc/rfc7518) JWA                                 | The JWK Set; RS256 signing                                                                     | [rfc7517](docs/requirements/rfc7517.md), [rfc7518](docs/requirements/rfc7518.md)   |
| [RFC 7521](https://www.rfc-editor.org/rfc/rfc7521), [RFC 7523](https://www.rfc-editor.org/rfc/rfc7523)                                         | `private_key_jwt` client authentication; no assertion grants                                   | [rfc7521](docs/requirements/rfc7521.md), [rfc7523](docs/requirements/rfc7523.md)   |
| [RFC 7591](https://www.rfc-editor.org/rfc/rfc7591) Client Metadata                                                                             | The registry's Client metadata; no dynamic registration                                        | [rfc7591](docs/requirements/rfc7591.md)                                            |
| [RFC 7636](https://www.rfc-editor.org/rfc/rfc7636) PKCE                                                                                        | `S256`, required of public Clients                                                             | [rfc7636](docs/requirements/rfc7636.md)                                            |
| [RFC 8252](https://www.rfc-editor.org/rfc/rfc8252) Native Apps                                                                                 | Any port on a loopback IP redirect URI; no private-use scheme without a period                 | [rfc8252](docs/requirements/rfc8252.md)                                            |
| [RFC 8707](https://www.rfc-editor.org/rfc/rfc8707) Resource Indicators                                                                         | One `resource` per request, for registered Resource Servers                                    | [rfc8707](docs/requirements/rfc8707.md)                                            |
| [RFC 8725](https://www.rfc-editor.org/rfc/rfc8725) JWT Best Current Practices                                                                  | Verifying client assertions                                                                    | [rfc8725](docs/requirements/rfc8725.md)                                            |
| [RFC 9068](https://www.rfc-editor.org/rfc/rfc9068) JWT Access Tokens                                                                           | Access tokens as `at+jwt` JWTs                                                                 | [rfc9068](docs/requirements/rfc9068.md)                                            |
| [RFC 9207](https://www.rfc-editor.org/rfc/rfc9207) Issuer Identification                                                                       | `iss` in every authorization response                                                          | [rfc9207](docs/requirements/rfc9207.md)                                            |
| [RFC 9700](https://www.rfc-editor.org/rfc/rfc9700) OAuth 2.0 Security BCP                                                                      | The security baseline                                                                          | [rfc9700](docs/requirements/rfc9700.md)                                            |
| [RFC 10017](https://www.rfc-editor.org/rfc/rfc10017) Browser-Based Apps                                                                        | Cross-origin requests from the origins of Clients' redirect URIs                               | [rfc10017](docs/requirements/rfc10017.md)                                          |
| [RFC 10070](https://www.rfc-editor.org/rfc/rfc10070) JWT Client Authentication Updates                                                         | The issuer as a client assertion's sole audience                                               | [rfc10070](docs/requirements/rfc10070.md)                                          |

Deliberately not implemented, each with its reason in
[docs/scope.md](docs/scope.md):

- implicit and hybrid flows;
- Dynamic Client Registration and Client ID Metadata Documents;
- introspection, token exchange, and MCP authorization beyond RFC 8707;
- PAR, DPoP and mTLS;
- front-channel and back-channel logout, and session management;
- signing with ES256, EdDSA or ML-DSA;
- sign-up, password reset, MFA, social login, SAML and an admin UI.

## Documentation

| Document                                       | Contents                                                                               |
| ---------------------------------------------- | -------------------------------------------------------------------------------------- |
| [docs/behavior.md](docs/behavior.md)           | What each endpoint does, its error codes, and the lifetimes of what pulsar issues      |
| [docs/configuration.md](docs/configuration.md) | The environment variables, and the registry of Clients, End-Users and Resource Servers |
| [docs/operations.md](docs/operations.md)       | Starting and deploying it, its logs, replacing its keys and secrets, hashing passwords |
| [docs/scope.md](docs/scope.md)                 | What pulsar leaves out, why, and what would change that                                |
| [docs/adr/](docs/adr/)                         | Decisions, and the options considered                                                  |
| [GLOSSARY.md](GLOSSARY.md)                     | The terms these documents use                                                          |
| [conformance/](conformance/README.md)          | How the conformance suite runs, and why each accepted result is accepted               |
| [examples/](examples/README.md)                | The consumers, what their tests prove, and what they do not                            |

## Architecture

```mermaid
flowchart LR
  browser["End-User's browser"] -- "login, consent, logout" --> pulsar
  client["Client"] -- "token, UserInfo, revocation" --> pulsar
  client -- "access token" --> rs["Resource Server"]
  rs -- "JWK Set" --> pulsar
  registry["Registry file"] -- "read at startup" --> pulsar
  pulsar["pulsar replicas"] --> pg[("PostgreSQL")]
```

Replicas share state only through PostgreSQL
([ADR 0004](docs/adr/0004-postgresql-is-the-only-shared-state.md)), and
read Clients, End-Users and Resource Servers from a static file
([ADR 0001](docs/adr/0001-clients-and-end-users-from-a-static-file.md)).
Resource Servers verify access tokens themselves, against the JWK Set.

The code, from the entry point inward:

- `cmd/pulsar/` wires the packages together, starts the server and shuts it
  down.
- [`internal/server/routes.go`](internal/server/routes.go) maps every path to
  its handler.
- `internal/oidc/` has the protocol endpoints: discovery, authorization,
  token, UserInfo, revocation and logout.
- `internal/login/` has the login, consent and logout pages, Login Sessions
  and Consents.
- `internal/signing/` keeps the signing keys, rotates them, and serves the JWK
  Set.
- `internal/registry/` reads the registry file.

Most tests of `internal/oidc/` and `internal/login/` are in
`internal/server/`: they send requests to pulsar's whole HTTP handler, as a
Client and a browser would, most with a real PostgreSQL behind it.

## How it was built

[AGENTS.md](AGENTS.md) is the map agents work from.
[docs/harness.md](docs/harness.md) lists every control on them, why it exists,
its proof and what gets past it, and [docs/research/](docs/research/) holds the
dated surveys the decisions rest on.

## Verifying it

Install Go and pnpm, which brings the Node.js that the checks run on. Set
`TEST_DATABASE_URL` to a PostgreSQL 18 server, for a role that may
create databases; `make db` starts one in Docker (Compose v2) and prints its
URL, and `make db-stop` deletes it. Then:

```sh
make setup        # once per clone: pinned tools and the git hook
make verify       # every check, and known vulnerabilities
make conformance  # the conformance suite, with Docker (Compose v2), openssl and jq
make examples     # the examples' tests, with Docker (Compose v2), openssl and Go
```

## About the name

A pulsar's period is its own, and anyone with a radio telescope can check it;
an ID token should be as easy to verify. The
[Pioneer plaques](https://en.wikipedia.org/wiki/Pioneer_plaque) and
Voyager's Golden Record place the Sun among 14 pulsars, and Voyager 1, which
carries that map, took the Pale Blue Dot photograph.

## License

[Apache 2.0](LICENSE).
