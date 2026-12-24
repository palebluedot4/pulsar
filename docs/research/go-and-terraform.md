# Go and Terraform: dependencies, layout and style

Surveyed 2026-11-04; rechecked 2026-12-23. It asks which packages and tools
pulsar should depend on, how its code is laid out, and which style documents
have authority. Versions were checked against `proxy.golang.org`, importer
counts against pkg.go.dev, and adoption by reading the `go.mod` files of
reference projects. Go stable was then 1.27.5. Anything not confirmed is marked
**UNVERIFIED**. The versions below were the latest on 2026-12-23, not the ones
pulsar pins. The layout of other projects' entrypoints and the paragraph on
OpenSSF Scorecard were not rechecked.

The selection rule: use the standard library when it covers the need;
otherwise use the single most widely endorsed package, judged by adoption in
major projects, maintenance activity and security history. A `golang.org/x`
package comes from the Go project but not under its compatibility promise;
see [The Go project's own `golang.org/x`](#the-go-projects-own-golangorgx).

The answer is the choices in the next two tables, which pulsar uses, and the
authorities `AGENTS.md` lists. Two differ: scs has a store of pulsar's own in
place of `pgxstore`, for the reasons in `internal/login/store.go`; and pulsar
reads its configuration with `os.Getenv` alone, while the examples use
`os.LookupEnv` and `flag`.

## Dependencies

| Need                                     | Choice                                                                          | Version              | Evidence                                                                                                                                                                                                                                                                                     | Runner-up                                                                                                                                             |
| ---------------------------------------- | ------------------------------------------------------------------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| JWS, JWK, JWKS                           | `github.com/go-jose/go-jose/v4`                                                 | v4.1.9 (2026-11-05)  | Required directly by Kubernetes, Dex, Zitadel, Vault, OpenBao, Grafana, and is the only JOSE dependency of `coreos/go-oidc`; ~13 hardening fixes Sep–Oct 2026; past CVEs fixed (CVE-2024-28180, CVE-2025-27144, CVE-2026-34986; GO-2026-6810 to -6813, fixed by v4.1.6, while v3 has no fix) | `lestrrat-go/jwx/v3`: richer API and a JWKS cache, but fewer users and two major lines maintained in parallel. `golang-jwt/jwt/v5` has no JWK support |
| OAuth/OIDC client                        | `golang.org/x/oauth2` + `github.com/coreos/go-oidc/v3`                          | v0.38.0; v3.22.0     | 51k and 1.3k importing packages; both required by Kubernetes and Dex, `x/oauth2` also by Grafana, Vault and Zitadel; `clientcredentials` subpackage                                                                                                                                          | `zitadel/oidc` `rp`                                                                                                                                   |
| RFC 9068 validation at a resource server | go-oidc `NewRemoteKeySet` + `NewVerifier`, plus an explicit `typ: at+jwt` check | —                    | **No Go library implements RFC 9068.** `RemoteKeySet` refetches on unknown `kid` but never checks `typ`                                                                                                                                                                                      | `MicahParks/keyfunc/v3` (built around golang-jwt)                                                                                                     |
| PostgreSQL driver                        | `github.com/jackc/pgx/v5`                                                       | v5.13.0              | 12k importers; v5.13.0 fixes a panic on a malformed server response (GHSA-w9rp-vfrh-q8vv); Zitadel, Hydra, Vault, Grafana, Authelia, SpiceDB                                                                                                                                                 | `database/sql` + `pgx/stdlib`                                                                                                                         |
| Queries                                  | `sqlc` (generated code imports only pgx)                                        | v1.31.1              | De facto type-safe SQL generator; no release since April 2026, though commits continue (the last on 2026-12-22)                                                                                                                                                                              | plain pgx `CollectRows`                                                                                                                               |
| Migrations                               | `github.com/pressly/goose/v3`                                                   | v3.30.2 (2026-11-25) | Actively maintained; Grafana, OpenFGA; embeds via `embed.FS`, advisory locking, Go or SQL migrations                                                                                                                                                                                         | `golang-migrate/migrate/v4` has ~3× the importers but 511 open issues and PRs against 159                                                             |
| Routing                                  | stdlib `net/http.ServeMux` (method and wildcard patterns, Go 1.22+)             | —                    | Covers the need. No major Go OP uses gin: Hydra uses httprouter, Dex gorilla/mux, Zitadel chi                                                                                                                                                                                                | `go-chi/chi/v5`                                                                                                                                       |
| CSRF                                     | stdlib `http.CrossOriginProtection` (Go 1.25)                                   | —                    | Fetch Metadata with Origin fallback; the Go project's remediation for gorilla/csrf CVE-2025-47909. Apply only to login/consent UI and BFF routes: protocol traffic (`form_post`, logout) is legitimately cross-site                                                                          | `filippo.io/csrf`                                                                                                                                     |
| Sessions                                 | `github.com/alexedwards/scs/v2` + `pgxstore`                                    | v2.9.0               | Server-side store; OWASP advises a framework session manager over a home-made one                                                                                                                                                                                                            | `gorilla/sessions` (no release since Aug 2024, cookie-store oriented)                                                                                 |
| Password hashing                         | `golang.org/x/crypto/argon2` (`IDKey`)                                          | x/crypto v0.62.0     | OWASP: Argon2id, ≥19 MiB, 2 iterations, parallelism 1; bcrypt is legacy-only                                                                                                                                                                                                                 | `x/crypto/bcrypt`                                                                                                                                     |
| Logging                                  | stdlib `log/slog`                                                               | —                    | Bridge to OTel with `otelslog`                                                                                                                                                                                                                                                               | —                                                                                                                                                     |
| Config                                   | stdlib `os.LookupEnv` + `flag`                                                  | —                    | Covers environment and flags                                                                                                                                                                                                                                                                 | `caarlos0/env/v11`                                                                                                                                    |
| Testing                                  | stdlib `testing` + `github.com/google/go-cmp`                                   | v0.7.0               | Go Test Comments and Google's guide both reject assertion libraries; `testing/synctest` for clocks                                                                                                                                                                                           | `testify` (more raw adoption)                                                                                                                         |

On 2026-12-23 every advisory the Go vulnerability database held against a
chosen Go module was fixed in its latest version. That no Go library implements
RFC 9068 was checked only by code search: `at+jwt` appears nowhere in go-oidc.

## Tools

| Need                            | Choice                                                                                                             | Version              | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Runner-up                                                                                                                                                                                                        |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------------ | -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Mutation testing                | none in the gate; `avito-tech/go-mutesting` for one-off measurement, in place of `go-gremlins/gremlins` since #97  | commit `9ce5f73`     | No Go standard exists; it removes statements and drops a term of a logical expression, which gremlins does not; gremlins has run `case` conditions since v0.7.0 (`docs/research/mutation-testing-tools.md`)                                                                                                                                                                                                                                                                                                                                                                                                                     | `go-gremlins/gremlins`, `gtramontina/ooze`                                                                                                                                                                       |
| Lint                            | golangci-lint v2, installed as a binary                                                                            | v2.16.0              | De facto standard; its docs advise against installing it via `go tool`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | —                                                                                                                                                                                                                |
| Spelling outside Go             | `github.com/golangci/misspell`, `-locale US`, via `tools/go.mod`                                                   | v0.8.0               | The maintained fork golangci-lint itself runs for Go; the standalone command reads any text file. Its US locale flags common British spellings and needs no word list                                                                                                                                                                                                                                                                                                                                                                                                                                                           | cspell (a dictionary of every project term to maintain; flags unknown words rather than British ones)                                                                                                            |
| Vulnerabilities                 | `govulncheck`                                                                                                      | v1.11.0              | Official Go tool                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | —                                                                                                                                                                                                                |
| GitHub Actions security         | `zizmor`, release binary verified against the sha256 digests GitHub reports for its assets                         | v1.33.1 (2026-11-22) | MIT, about 7.4k stars; audits workflows and Dependabot configuration for template injection, excessive permissions, unpinned and impostor actions, known-vulnerable actions and more; Trail of Bits contributed its full YAML anchor support and tested it on 41,253 workflows (<https://blog.trailofbits.com/2026/05/22/we-hardened-zizmors-github-actions-static-analyzer/>); Grafana Labs runs it across its workflows (<https://grafana.com/blog/2025/06/26/how-to-detect-vulnerable-github-actions-at-scale-with-zizmor/>). It complements actionlint, which checks that workflows are well formed, not that they are safe | `zizmorcore/zizmor-action`, the same tool installed apart from the Makefile that local runs use; CodeQL's `actions` queries, which GitHub's default code scanning already runs on this repository, complement it |
| Tool pinning                    | `tool` directives in a separate module, `tools/go.mod`, run with `go tool -modfile=tools/go.mod`                   | Go 1.24+             | Keeps tool dependencies out of the main module graph; a real module directory is one Dependabot can update, which a bare `go.tool.mod` beside `go.mod` is not                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | tools in main `go.mod`                                                                                                                                                                                           |
| Markdown, YAML, JSON formatting | Prettier                                                                                                           | v3.10.3              | The most widely adopted formatter for these formats (~53k stars); Grafana uses it beside Go. Its default `proseWrap: preserve` keeps hand-wrapped prose                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | dprint, mdformat (far smaller adoption)                                                                                                                                                                          |
| Markdown linting                | `markdownlint-cli2`, with the rules markdownlint's `style/prettier` disables turned off                            | v0.25.0              | The same engine as the markdownlint editor extension; OpenTelemetry Go lints with it. A linter, not a formatter: it complements Prettier                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | —                                                                                                                                                                                                                |
| Node package manager            | pnpm, pinned through `packageManager`                                                                              | v12.30.1             | Since v11, supply-chain protection is on by default: new releases are not resolved for a day, dependency build scripts are refused, and exotic transitive sources are blocked. GitHub documents Dependabot support for pnpm 11 and 12 (<https://docs.github.com/en/code-security/dependabot/ecosystems-supported-by-dependabot/supported-ecosystems-and-repositories>); on 2026-11-05 it failed to update this repository's pnpm 12 lockfile, and it has not been tried again since                                                                                                                                             | npm (none of those defaults)                                                                                                                                                                                     |
| Release-binary installation     | Download the pinned release into `./bin` under a versioned name, verifying the published checksum where one exists | —                    | Upstream's supported path for golangci-lint; no global install, and a version bump is a reinstall                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Global package managers (unpinned)                                                                                                                                                                               |

## Entrypoint and layout

pulsar has `main` and `run` in `package main` in `cmd/pulsar`, and domain
packages under `internal/`.

- go.dev's "Server project" layout: server logic in `internal/`; commands in
  `cmd/` when the repository has other non-Go directories.
  <https://go.dev/doc/modules/layout>
- Mat Ryer, "How I write HTTP services in Go after 13 years" (2024): `main`
  only calls `run(ctx, args, getenv, stdin, stdout, stderr) error`; signal
  handling moves into `run`; tests drive `run` end to end; injecting `getenv`
  keeps `t.Parallel()` usable where `t.Setenv` would forbid it.
- Google Best Practices, "Program initialization": initialization errors
  propagate to `main`, which exits with an actionable message; no `log.Fatal`.
- Projects differ. Kubernetes, moby, Vault, etcd, CockroachDB, Caddy, Hydra
  and Zitadel have a thin `main` that delegates to a library package; Dex and
  Prometheus keep the wiring in `package main`. Thin mains appear where
  several binaries or a command tree reuse the logic.
- `golang-standards/project-layout` is not a Go standard; Russ Cox, issue
  #117: "this is not a standard Go project layout". So no `pkg/`.

A Kubernetes-style `app` package is justified only when another program
imports the command; an `internal/app` package has no authority behind it.

**Splitting `internal/`:** by domain, not by layer. Dex splits into `server/`,
`storage/`, `connector/`; Hydra into `oauth2/`, `jwk/`, `consent/`, `client/`.
Google warns against `util`/`common` packages and favors fewer cohesive
packages over many tiny ones.

**Consumer examples as a separate module:** a nested `go.mod` keeps example
dependencies out of the main module graph and its vulnerability scans, and
with no `require` on the main module the examples can only reach the server
over the wire, as real relying parties do.

**Version stamping** is in [go-build.md](go-build.md).

## The Go project's own `golang.org/x`

pulsar uses `x/crypto/argon2`, `x/sync/semaphore` and `x/sync/errgroup`, and
its examples `x/oauth2`. What the Go project promises for them, and who relies
on them:

- **Compatibility.** They "are part of the Go Project but outside the main
  Go tree", and "are developed under looser compatibility requirements than
  the Go core. In general, they will support the previous two releases and
  tip" ([X-Repositories](https://go.dev/wiki/X-Repositories)). The Go 1
  promise says of them that "the sub-repositories will be tagged as
  appropriate to identify versions that are compatible with the Go 1 point
  releases" ([Go 1 compatibility](https://go.dev/doc/go1compat)).
- **Versions.** All of those above are at v0, which "carries no backward
  compatibility or stability guarantees"
  ([Module version numbering](https://go.dev/doc/modules/version-numbers)).
  `go.mod` pins the version, so a break can arrive only with an upgrade.
- **Upkeep.** Tags and `golang.org/x` dependencies are updated monthly by an
  automated workflow, and each major Go release raises their `go` line to
  the release before it
  ([design 69095](https://github.com/golang/proposal/blob/master/design/69095-x-repo-continuous-go.md)).
  Their advisories are in the Go vulnerability database that `govulncheck`
  reads.
- **They have no third-party dependencies**: "no third-party dependencies
  apart from other golang.org/x/... repositories", with three named
  exceptions, none of them a library pulsar would use (X-Repositories).
- **The toolchain itself depends on them:** Go 1.27.5's `src/go.mod` requires
  `x/crypto` and `x/net`, and `src/cmd/go.mod` requires `x/sync`, `x/mod` and
  `x/tools`. `golang.org/x/exp` is the exception to all of this:
  "experimental code (handle with care)" (X-Repositories).

**`errgroup`** ([docs](https://pkg.go.dev/golang.org/x/sync/errgroup)):
"synchronization, error propagation, and Context cancellation for groups of
goroutines working on subtasks of a common task".

- Imported by 23,499 modules (pkg.go.dev, 2026-12-23), about twice pgx's
  12,108. A GitHub code search finds its import in eight of ten reference
  projects, vendored copies aside: Kubernetes, Prometheus, etcd, Grafana,
  Hydra, Zitadel, Vault and moby; not in Caddy or Dex.
- Google's Best Practices names it: "Package `errgroup` provides a convenient
  abstraction for a group of operations that can all fail or be canceled as a
  group" ([Error handling](https://google.github.io/styleguide/go/best-practices#error-handling)).
- The proposal to move it into `sync` is open and undecided since 2022
  ([golang/go#57534](https://github.com/golang/go/issues/57534)).
- The standard library covers the case without errors: `sync.WaitGroup.Go`,
  since Go 1.25. What errgroup adds is the first error, cancellation of the
  siblings when one fails, and `SetLimit`. `Wait` returns only the first
  error, so where every error matters it does not fit.

By the selection rule it is the endorsed package for goroutines that share a
fate, and hand-written channels for the same purpose are not better for being
standard library. It is not a replacement for `sync.WaitGroup` where no task
returns an error. `cmd/pulsar`'s `run` has used it since #126, at the price of
reporting only the first error; see
[server-lifecycle.md](server-lifecycle.md#errgroup).

## Style authorities

In the order the documents themselves establish:

1. The language specification, `gofmt`, `go vet`, `go fix`.
2. Effective Go — Google's guide treats it as "a common baseline for Go code
   across the entire Go community".
3. Go Code Review Comments — "a supplement to Effective Go".
   <https://go.dev/wiki/CodeReviewComments>
4. Go Test Comments — "a supplement to Go Code Review Comments … targeted
   specifically to test code".
5. Go doc comments, <https://go.dev/doc/comment>, and the package names post.
6. Google Go Style Guide: the Guide is normative and canonical; Decisions is
   normative; Best Practices is neither.
   <https://google.github.io/styleguide/go/>

Settled conventions:

- **Errors:** wrap with `%w` at the end; lowercase strings without
  punctuation; sentinels for identity, types for data; `errors.AsType[T]`
  (Go 1.26). OAuth protocol endpoints use RFC 6749 §5.2
  `{"error","error_description"}`, not RFC 9457.
- **Tests:** steps that depend on each other go in one test body: Google's
  Decisions, Subtests, since 2026-12-06
  ([`a5b696a`](https://github.com/google/styleguide/commit/a5b696a)):
  "Sequential steps of a single test scenario that share state belong in one
  test body without `t.Run`", since subtests must be able to run alone.
  Unrelated subtests "belong in separate test functions".
- **Time and randomness in tests:** `testing/synctest` for clocks. Since
  Go 1.26 crypto key generation ignores a caller-supplied `io.Reader`; use
  `testing/cryptotest.SetGlobalRandom`.
- **Modernization:** since Go 1.26 `go fix` hosts the modernizers. Run
  `go fix ./...` after each toolchain upgrade.
- **Spelling:** American English is the Go project's written policy:
  "American spellings over British spellings", and the page calls itself "a
  statement of policy" (<https://go.dev/wiki/Spelling>). The OAuth wire
  identifiers are American too (`authorization_endpoint`).
- **Commit messages:** the Go project uses `pkg/path: summary`; Conventional
  Commits, which pulsar uses, is the more widespread convention across the
  wider ecosystem. Either is defensible if chosen deliberately.

## Go releases

- **Go 1.27.5** (2026-12-08) has security fixes to `encoding/json`,
  `encoding/json/v2`, `mime`, `mime/multipart` and `net/http`
  ([Release History](https://go.dev/doc/devel/release#go1.27.5)).
  `govulncheck`, run on 2026-12-23 at pulsar's v0.1.0 with Go 1.27.4, the
  release it named then, reported three vulnerabilities reachable from pulsar
  ([GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052),
  [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038),
  [GO-2026-7037](https://pkg.go.dev/vuln/GO-2026-7037)) and six from the
  examples; with Go 1.27.5, none. #121 moved to 1.27.5.
- **Go 1.28** is expected in February 2027
  ([draft notes](https://go.dev/doc/go1.28), read 2026-12-23, and subject to
  change). Go supports the two most recent major releases, so 1.27 stays
  supported ([security policy](https://go.dev/security/policy)); moving is not
  urgent. `go vet` gains `scannererr` and `sqlrowserr`, and
  `testing/synctest.Subtest` combines `T.Run` and `synctest.Test`.

## Terraform

The repository holds no Terraform yet. The authorities are HashiCorp's
[style guide](https://developer.hashicorp.com/terraform/language/style) and
the standard module structure. What they and the community settle:

- **Files:** `terraform.tf` (a single `terraform` block with
  `required_version` and `required_providers`), `providers.tf`, `backend.tf`,
  `main.tf`, `variables.tf` and `outputs.tf` (alphabetical), `locals.tf`.
- **Structure:** a single root module until the stack grows; nested modules
  under `modules/` only when something is reused.
- **Secrets:** `sensitive = true` hides a value from output but leaves it in
  plain text in state. To keep it out of state, use `ephemeral` variables,
  outputs and blocks (Terraform 1.10) and write-only arguments (1.11), where
  the provider offers them
  (<https://developer.hashicorp.com/terraform/language/manage-sensitive-data>).
- **Pinning:** pin providers, registry modules and a minimum
  `required_version`; commit `.terraform.lock.hcl`; ignore state and
  `.terraform/`.
- **Tooling:** `terraform fmt -recursive`, `terraform validate`, TFLint,
  `terraform test`; tfsec is deprecated in favor of Trivy.

## Repository supply-chain hygiene

OpenSSF Scorecard checks these, and they matter more for an identity
provider: dependency update automation (Dependabot for Go modules, GitHub
Actions and Terraform), GitHub Actions pinned by commit SHA, read-only default
workflow `permissions:`, branch protection with CODEOWNERS, a `SECURITY.md`,
and a published Scorecard result.
<https://github.com/ossf/scorecard>

## What would change this

An archived or unmaintained choice, an advisory it does not fix, or the
standard library coming to cover its need: `errgroup`'s move into `sync` is
proposed, and sqlc has had no release since April 2026.
