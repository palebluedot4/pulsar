# Go and Terraform: dependencies, layout and style

Surveyed 2026-11-04; rechecked 2026-12-23. Versions were checked against
`proxy.golang.org`, importer counts against pkg.go.dev, and adoption by
reading the `go.mod` files of reference projects. Current Go stable is
1.27.5; 1.28 is at its first release candidate. Anything not confirmed is
marked **UNVERIFIED**. The versions below are the latest, not the ones
pulsar pins.

The selection rule: use the standard library when it covers the need;
otherwise use the single most widely endorsed package, judged by adoption in
major projects, maintenance activity and security history. A `golang.org/x`
package comes from the Go project but not under its compatibility promise;
see [The Go project's own `golang.org/x`](#the-go-projects-own-golangorgx).

## Dependencies

| Need                                     | Choice                                                                                                             | Version              | Evidence                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Runner-up                                                                                                                                                                                                        |
| ---------------------------------------- | ------------------------------------------------------------------------------------------------------------------ | -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| JWS, JWK, JWKS                           | `github.com/go-jose/go-jose/v4`                                                                                    | v4.1.9 (2026-11-05)  | Required directly by Kubernetes, Dex, Zitadel, Vault, OpenBao, Grafana, and is the only JOSE dependency of `coreos/go-oidc`; ~13 hardening fixes Sep–Oct 2026; past CVEs fixed (CVE-2024-28180, CVE-2025-27144, CVE-2026-34986; GO-2026-6810 to -6813, fixed by v4.1.6, while v3 has no fix)                                                                                                                                                                                                                                                                                                                                    | `lestrrat-go/jwx/v3`: richer API and a JWKS cache, but fewer users and two major lines maintained in parallel. `golang-jwt/jwt/v5` has no JWK support                                                            |
| OAuth/OIDC client                        | `golang.org/x/oauth2` + `github.com/coreos/go-oidc/v3`                                                             | v0.38.0; v3.22.0     | 51k and 1.3k importing packages; both required by Kubernetes and Dex, `x/oauth2` also by Grafana, Vault and Zitadel; `clientcredentials` subpackage                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | `zitadel/oidc` `rp`                                                                                                                                                                                              |
| RFC 9068 validation at a resource server | go-oidc `NewRemoteKeySet` + `NewVerifier`, plus an explicit `typ: at+jwt` check                                    | —                    | **No Go library implements RFC 9068.** `RemoteKeySet` refetches on unknown `kid` but never checks `typ`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | `MicahParks/keyfunc/v3` (built around golang-jwt)                                                                                                                                                                |
| PostgreSQL driver                        | `github.com/jackc/pgx/v5`                                                                                          | v5.13.0              | 12k importers; v5.13.0 fixes a panic on a malformed server response (GHSA-w9rp-vfrh-q8vv); Zitadel, Hydra, Vault, Grafana, Authelia, SpiceDB                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | `database/sql` + `pgx/stdlib`                                                                                                                                                                                    |
| Queries                                  | `sqlc` (generated code imports only pgx)                                                                           | v1.31.1              | De facto type-safe SQL generator; no release since April 2026, though commits continue (the last on 2026-12-22)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | plain pgx `CollectRows`                                                                                                                                                                                          |
| Migrations                               | `github.com/pressly/goose/v3`                                                                                      | v3.30.2 (2026-11-25) | Actively maintained; Grafana, OpenFGA; embeds via `embed.FS`, advisory locking, Go or SQL migrations                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | `golang-migrate/migrate/v4` has ~3× the importers but 511 open issues and PRs against 159                                                                                                                        |
| Routing                                  | stdlib `net/http.ServeMux` (method and wildcard patterns, Go 1.22+)                                                | —                    | Covers the need. No major Go OP uses gin: Hydra uses httprouter, Dex gorilla/mux, Zitadel chi                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | `go-chi/chi/v5`                                                                                                                                                                                                  |
| CSRF                                     | stdlib `http.CrossOriginProtection` (Go 1.25)                                                                      | —                    | Fetch Metadata with Origin fallback; the Go project's remediation for gorilla/csrf CVE-2025-47909. Apply only to login/consent UI and BFF routes: protocol traffic (`form_post`, logout) is legitimately cross-site                                                                                                                                                                                                                                                                                                                                                                                                             | `filippo.io/csrf`                                                                                                                                                                                                |
| Sessions                                 | `github.com/alexedwards/scs/v2` + `pgxstore`                                                                       | v2.9.0               | Server-side store; OWASP advises a framework session manager over a home-made one                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | `gorilla/sessions` (no release since Aug 2024, cookie-store oriented)                                                                                                                                            |
| Password hashing                         | `golang.org/x/crypto/argon2` (`IDKey`)                                                                             | x/crypto v0.62.0     | OWASP: Argon2id, ≥19 MiB, 2 iterations, parallelism 1; bcrypt is legacy-only                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | `x/crypto/bcrypt`                                                                                                                                                                                                |
| Logging                                  | stdlib `log/slog`                                                                                                  | —                    | Bridge to OTel with `otelslog`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  | —                                                                                                                                                                                                                |
| Config                                   | stdlib `os.LookupEnv` + `flag`                                                                                     | —                    | Covers environment and flags                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | `caarlos0/env/v11`                                                                                                                                                                                               |
| Testing                                  | stdlib `testing` + `github.com/google/go-cmp`                                                                      | v0.7.0               | Go Test Comments and Google's guide both reject assertion libraries; `testing/synctest` for clocks                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | `testify` (more raw adoption)                                                                                                                                                                                    |
| Fuzzing                                  | stdlib `go test -fuzz`                                                                                             | —                    | —                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | —                                                                                                                                                                                                                |
| Mutation testing                         | none in the gate; `avito-tech/go-mutesting` for one-off measurement, in place of `go-gremlins/gremlins` since #97  | commit `9ce5f73`     | No Go standard exists; it removes statements and drops a term of a logical expression, which gremlins does not; gremlins has run `case` conditions since v0.7.0 (`docs/research/mutation-testing-tools.md`)                                                                                                                                                                                                                                                                                                                                                                                                                     | `go-gremlins/gremlins`, `gtramontina/ooze`                                                                                                                                                                       |
| Lint                                     | golangci-lint v2, installed as a binary                                                                            | v2.16.0              | De facto standard; its docs advise against installing it via `go tool`                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | —                                                                                                                                                                                                                |
| Spelling outside Go                      | `github.com/golangci/misspell`, `-locale US`, via `tools/go.mod`                                                   | v0.8.0               | The maintained fork golangci-lint itself runs for Go; the standalone command reads any text file. Its US locale flags common British spellings and needs no word list                                                                                                                                                                                                                                                                                                                                                                                                                                                           | cspell (a dictionary of every project term to maintain; flags unknown words rather than British ones)                                                                                                            |
| Vulnerabilities                          | `govulncheck`                                                                                                      | v1.11.0              | Official Go tool                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | —                                                                                                                                                                                                                |
| GitHub Actions security                  | `zizmor`, release binary verified against the sha256 digests GitHub reports for its assets                         | v1.33.1 (2026-11-22) | MIT, about 7.4k stars; audits workflows and Dependabot configuration for template injection, excessive permissions, unpinned and impostor actions, known-vulnerable actions and more; Trail of Bits contributed its full YAML anchor support and tested it on 41,253 workflows (<https://blog.trailofbits.com/2026/05/22/we-hardened-zizmors-github-actions-static-analyzer/>); Grafana Labs runs it across its workflows (<https://grafana.com/blog/2025/06/26/how-to-detect-vulnerable-github-actions-at-scale-with-zizmor/>). It complements actionlint, which checks that workflows are well formed, not that they are safe | `zizmorcore/zizmor-action`, the same tool installed apart from the Makefile that local runs use; CodeQL's `actions` queries, which GitHub's default code scanning already runs on this repository, complement it |
| Telemetry                                | `go.opentelemetry.io/otel`                                                                                         | v1.48.0              | Traces, metrics, logs stable in the SDK; `otelhttp`, `otelslog` and OTLP log exporters still pre-1.0                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | —                                                                                                                                                                                                                |
| MCP server                               | `github.com/modelcontextprotocol/go-sdk`                                                                           | v1.9.1               | Official SDK; supports spec 2026-07-28 from v1.7.0; `auth.RequireBearerToken`, `ProtectedResourceMetadataHandler`, `oauthex.MatchesResource` (RFC 8707); token verification is supplied by the caller                                                                                                                                                                                                                                                                                                                                                                                                                           | `mark3labs/mcp-go`                                                                                                                                                                                               |
| Tool pinning                             | `tool` directives in a separate module, `tools/go.mod`, run with `go tool -modfile=tools/go.mod`                   | Go 1.24+             | Keeps tool dependencies out of the main module graph; a real module directory is one Dependabot can update, which a bare `go.tool.mod` beside `go.mod` is not                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | tools in main `go.mod`                                                                                                                                                                                           |
| Markdown, YAML, JSON formatting          | Prettier                                                                                                           | v3.10.3              | The most widely adopted formatter for these formats (~53k stars); Grafana uses it beside Go. Its default `proseWrap: preserve` keeps hand-wrapped prose                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | dprint, mdformat (far smaller adoption)                                                                                                                                                                          |
| Markdown linting                         | `markdownlint-cli2`, with the rules markdownlint's `style/prettier` disables turned off                            | v0.25.0              | The same engine as the markdownlint editor extension; OpenTelemetry Go lints with it. A linter, not a formatter: it complements Prettier                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | —                                                                                                                                                                                                                |
| Node package manager                     | pnpm, pinned through `packageManager`                                                                              | v12.30.1             | Since v11, supply-chain protection is on by default: new releases are not resolved for a day, dependency build scripts are refused, and exotic transitive sources are blocked. GitHub documents Dependabot support for pnpm 11 and 12 (<https://docs.github.com/en/code-security/dependabot/ecosystems-supported-by-dependabot/supported-ecosystems-and-repositories>); on 2026-11-05 it failed to update this repository's pnpm 12 lockfile, and it has not been tried again since                                                                                                                                             | npm (none of those defaults)                                                                                                                                                                                     |
| Release-binary installation              | Download the pinned release into `./bin` under a versioned name, verifying the published checksum where one exists | —                    | Upstream's supported path for golangci-lint; no global install, and a version bump is a reinstall                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | Global package managers (unpinned)                                                                                                                                                                               |

## Entrypoint and layout

What large Go projects do, read from source:

| Project                                               | Entrypoint                                                                                                 |
| ----------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| Kubernetes                                            | `cmd/kube-apiserver/apiserver.go` is three lines; logic in the importable `cmd/kube-apiserver/app` package |
| moby, Vault, etcd, CockroachDB, Caddy, Hydra, Zitadel | Thin `main` delegating to a library package                                                                |
| Dex                                                   | `cmd/dex` is a nine-file `package main`; `serve.go` is 958 lines                                           |
| Prometheus                                            | `cmd/prometheus/main.go` is 2,394 lines                                                                    |

Thin mains appear where several binaries or a command tree reuse the logic.
Single-server projects often keep wiring in `package main`.

Guidance:

- go.dev "Server project" layout: server logic in `internal/`; commands in
  `cmd/` when the repository has other non-Go directories.
  <https://go.dev/doc/modules/layout>
- `golang-standards/project-layout` is not a Go standard; Russ Cox, issue
  #117: "this is not a standard Go project layout". Do not use `pkg/`.
- Mat Ryer, "How I write HTTP services in Go after 13 years" (2024): `main`
  only calls `run(ctx, args, getenv, stdin, stdout, stderr) error`; signal
  handling moves into `run`; `NewServer(deps…) http.Handler` with a single
  `routes.go`; tests drive `run` end to end; injecting `getenv` keeps
  `t.Parallel()` usable where `t.Setenv` would forbid it.
- Google Best Practices, "Program initialization": initialization errors
  propagate to `main`, which exits with an actionable message; no `log.Fatal`.

Conclusion: for a single-binary server the endorsed shape is `cmd/<name>/main.go`
holding `main` and `run` in `package main`, with domain packages under
`internal/`. A Kubernetes-style `app` package is justified only when another
program imports the command; an `internal/app` package has no authority behind
it.

**Splitting `internal/`:** by domain, not by layer. Dex splits into `server/`,
`storage/`, `connector/`; Hydra into `oauth2/`, `jwk/`, `consent/`, `client/`.
Google warns against `util`/`common` packages and favors fewer cohesive
packages over many tiny ones.

**Consumer examples as a separate module:** a nested `go.mod` keeps example
dependencies out of the main module graph and its vulnerability scans, and
with no `require` on the main module the examples can only reach the server
over the wire, as real relying parties do.

**Version stamping:** `runtime/debug.ReadBuildInfo` carries the VCS version
since Go 1.24, for a build in a Git checkout. pulsar's image is built without
`.git`, so it is stamped with `-ldflags -X` instead; see
[go-build.md](go-build.md).

## The Go project's own `golang.org/x`

pulsar uses `x/crypto/argon2` and `x/sync/semaphore`, and its examples
`x/oauth2`. Whether another, such as `x/sync/errgroup`, may be chosen over
the standard library turns on what the Go project promises for them and who
relies on them.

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

What this means: by the selection rule, `errgroup` is the endorsed package
for goroutines that share a fate, and hand-written channels for the same
purpose are not better for being standard library. It is not a replacement for
`sync.WaitGroup` where no task returns an error. `cmd/pulsar`'s `run` fits it at
a price: today it joins later errors to the first with `errors.Join`, which
errgroup's single error loses. A prototype and the recommendation are in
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

Changes since the survey: none to Go Code Review Comments since 2026-09-01 or
to Go Test Comments since 2025-11-04 (the wiki's Git history); go.dev's
doc-comment page clarified the syntax of doc links on 2026-12-08. Google's
Decisions gained a passage on subtests on 2026-12-06
([`a5b696a`](https://github.com/google/styleguide/commit/a5b696a)), covered
under Tests below.

Settled conventions:

- **Errors:** wrap with `%w` at the end; lowercase strings without
  punctuation; sentinels for identity, types for data; `errors.AsType[T]`
  (Go 1.26). OAuth protocol endpoints use RFC 6749 §5.2
  `{"error","error_description"}`, not RFC 9457.
- **Tests:** table-driven with `t.Run`; failures as `Func(args) = got, want`;
  prefer `t.Error` over `t.Fatal`; `cmp.Diff`, never `reflect.DeepEqual`;
  `b.Loop()`; native fuzzing; real transports and a real PostgreSQL. Steps
  that depend on each other go in one test body: Google's Decisions,
  Subtests, since 2026-12-06: "Sequential steps of a single test scenario
  that share state belong in one test body without `t.Run`", since subtests
  must be able to run alone. Unrelated subtests "belong in separate test
  functions". This is AGENTS.md's "sequential scenarios where each step
  depends on the last", now with an authority behind it.
- **Time and randomness in tests:** `testing/synctest` for clocks. Since
  Go 1.26 crypto key generation ignores a caller-supplied `io.Reader`; use
  `testing/cryptotest.SetGlobalRandom`.
- **Naming:** short receivers, initialisms (`ID`, `URL`, `HTTP`), no stutter,
  no `util`.
- **Context:** first parameter, never stored in a struct.
- **Logging:** `log/slog` with `*Context` methods; vet checks key-value pairs.
- **Modernization:** since Go 1.26 `go fix` hosts the modernizers (`any`,
  `minmax`, `rangeint`, `slicescontains`, `stringscut`, `bloop`, …); Go 1.27
  adds more and makes `go mod tidy` enforce two require blocks. Run
  `go fix ./...` after each toolchain upgrade.

## Go releases

- **Go 1.27.5** (2026-12-08) has security fixes to `encoding/json`,
  `encoding/json/v2`, `mime`, `mime/multipart` and `net/http`
  ([Release History](https://go.dev/doc/devel/release#go1.27.5)).
  `govulncheck`, run on 2026-12-23 at pulsar's v0.1.0 with Go 1.27.4, the
  release `go.mod`, `tools/go.mod`, `examples/go.mod` and the `Dockerfile`
  named then, reported three vulnerabilities reachable from pulsar
  ([GO-2026-7052](https://pkg.go.dev/vuln/GO-2026-7052),
  [GO-2026-7038](https://pkg.go.dev/vuln/GO-2026-7038),
  [GO-2026-7037](https://pkg.go.dev/vuln/GO-2026-7037)) and six from the
  examples (those and
  [GO-2026-7051](https://pkg.go.dev/vuln/GO-2026-7051),
  [GO-2026-7049](https://pkg.go.dev/vuln/GO-2026-7049),
  [GO-2026-7039](https://pkg.go.dev/vuln/GO-2026-7039)); with Go 1.27.5,
  none. #121 moved all four files to 1.27.5.
- **Go 1.28** is expected in February 2027; its first release candidate is
  out ([draft notes](https://go.dev/doc/go1.28), read 2026-12-23, and
  subject to change). What would matter here:
  - Go supports the two most recent major releases, so 1.27 stays supported
    ([security policy](https://go.dev/security/policy)); moving is not
    urgent.
  - `net/http`: `Server.QueryLimits`, `PostFormLimits` and
    `MultipartFormLimits` cap what a server parses, and
    `DisableImplicitMultipartForm` keeps `FormValue` from parsing multipart
    bodies. pulsar caps form bodies itself with `http.MaxBytesReader`.
  - `go vet` gains `scannererr` and `sqlrowserr`, which report a loop over a
    `bufio.Scanner` or `sql.Rows` whose error is never checked; `go fix`
    gains `slicesclip`, `reflecttypeassert`, `stringintconv` and
    `importcomment`.
  - `testing/synctest.Subtest` combines `T.Run` and `synctest.Test`.
  - A composite literal may omit its type wherever the context gives it, and
    converting an integer that is not a `byte` or `rune` to a string no
    longer compiles; `go vet` already reports that conversion.
- **Spelling:** American English is the Go project's written policy:
  "American spellings over British spellings", with "canceled", "canceling",
  "marshaling" and "cancellation" spelled out; the page calls itself "a
  statement of policy" (<https://go.dev/wiki/Spelling>). The OAuth wire
  identifiers are American too (`authorization_endpoint`).
- **Commit messages:** the Go project uses `pkg/path: summary`; Conventional
  Commits is the more widespread convention across the wider ecosystem.
  Either is defensible if chosen deliberately.

## Terraform

From <https://developer.hashicorp.com/terraform/language/style> and the
standard module structure:

- **Files:** `terraform.tf` (a single `terraform` block with `required_version`
  and `required_providers`; the community also uses `versions.tf`),
  `providers.tf`, `backend.tf`, `main.tf`, `variables.tf` and `outputs.tf`
  (alphabetical), `locals.tf`; split `main.tf` by concern as it grows.
- **Structure:** nested modules under `modules/` only when something is reused;
  usage samples under `examples/`.
- **Naming:** descriptive snake_case nouns that do not repeat the resource
  type; `#` comments only.
- **Blocks:** `count`/`for_each` first, `lifecycle` and `depends_on` last;
  every variable has `type` and `description`, every output `description`.
- **Secrets:** `sensitive = true` hides a value from output but leaves it in
  plain text in state. To keep it out of state, use `ephemeral` variables,
  outputs and blocks (Terraform 1.10) and write-only arguments (1.11), where
  the provider offers them
  (<https://developer.hashicorp.com/terraform/language/manage-sensitive-data>).
- **Pinning:** pin providers and a minimum `required_version`; pin registry
  modules; commit `.terraform.lock.hcl`; ignore state and `.terraform/`.
  Current: Terraform v1.17.3, AWS provider v6.75.0.
- **Tooling:** `terraform fmt -recursive`, `terraform validate`, TFLint,
  `terraform test`; tfsec is deprecated in favor of Trivy (Checkov is an
  alternative). terraform-aws-modules enforce TFLint rules such as
  `naming_convention`, `documented_variables`, `typed_variables`,
  `module_pinned_source`, `standard_module_structure`.
- **Shape:** start with a single root module; split into separate root
  modules (network, database, compute) only when the stack grows.

## Repository supply-chain hygiene

OpenSSF Scorecard checks these, and they matter more for an identity
provider: dependency update automation (Dependabot for Go modules, GitHub
Actions and Terraform), GitHub Actions pinned by commit SHA, read-only default
workflow `permissions:`, branch protection with CODEOWNERS, a `SECURITY.md`,
and a published Scorecard result.
<https://github.com/ossf/scorecard>

## Rechecked 2026-12-23

Changed:

- Go stable 1.27.3 -> 1.27.5, with security fixes pulsar's code reached; Go
  1.28 at rc1 ([Release History](https://go.dev/doc/devel/release),
  [downloads](https://go.dev/dl/)). New section, "Go releases".
- Latest versions, from `proxy.golang.org`, GitHub releases or the npm registry:
  go-jose v4.1.8 -> v4.1.9; `x/oauth2` v0.37.0 -> v0.38.0; go-oidc v3.21.0 ->
  v3.22.0 (adds ML-DSA); pgx v5.12.0 -> v5.13.0; goose v3.29.0 -> v3.30.2;
  `x/crypto` v0.58.0 -> v0.62.0 (`argon2` did not change between v0.59.0, which
  pulsar pinned then, and v0.62.0); govulncheck v1.9.0 -> v1.11.0; golangci-lint
  v2.15.0 -> v2.16.0; zizmor v1.32.0 -> v1.33.1; OpenTelemetry v1.47.0 ->
  v1.48.0; MCP Go SDK v1.8.0 -> v1.9.1; Prettier v3.9.10 -> v3.10.3;
  markdownlint-cli2 v0.24.0 -> v0.25.0; pnpm v12.16.1 -> v12.30.1; Terraform
  v1.17.1 -> v1.17.3; its AWS provider v6.71.0 -> v6.75.0.
- go-oidc's adoption: "pinned by Kubernetes, Dex, Grafana, Caddy" -> required
  directly by Kubernetes and Dex; indirect in Caddy and absent from Grafana's
  root `go.mod`.
- Spelling policy: none found, UNVERIFIED -> written, at
  <https://go.dev/wiki/Spelling>.
- Subtests: Google's Decisions now rules on dependent steps
  ([`a5b696a`](https://github.com/google/styleguide/commit/a5b696a)).
- Dependabot and pnpm 11 and 12: documentation contradictory -> supported by
  the documentation; not retried here.
- Version stamping: "no ldflags needed" -> needed where the build has no
  `.git`, as in pulsar's image.
- New: what the Go project promises for `golang.org/x`, and `errgroup`;
  Terraform's ephemeral values and write-only arguments.

Confirmed unchanged: the latest versions of sqlc, scs, go-cmp, misspell and
go-mutesting; OWASP's Argon2id parameters; golangci-lint's advice against
`go tool`; tfsec's own advice to move to Trivy; HashiCorp's file names and
block order. Every advisory the Go vulnerability database holds against a
chosen Go module is fixed in its latest version. That no Go library
implements RFC 9068 was checked only by code search: `at+jwt` appears
nowhere in go-oidc.

Not rechecked: the Entrypoint and layout table, the CNCF projects' migration
tools beyond Grafana and OpenFGA, terraform-aws-modules' TFLint rules, and
the OpenSSF Scorecard paragraph.
