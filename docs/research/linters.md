# Go linters in golangci-lint configurations

Surveyed 2026-12-03; rechecked 2026-12-23. Context: pulsar's `.golangci.yml`
ran golangci-lint v2.15.0 with `default: standard` and an allowlist of 34
more linters, chosen from Go's style documents but never compared with what
other Go projects enable. The changes proposed at the end were made the same
day; what this document says of pulsar's configuration is of the one before
them, unless it says otherwise. The question is whether it enables what is
widely endorsed and leaves off what is widely not. The authority order is
AGENTS.md's: the Go spec, `gofmt`, `go vet` and `go fix`; Effective Go; Go
Code Review Comments; Go Test Comments; then the Google Go Style Guide.
"Majority" means more than half of the 30 projects surveyed. Findings counts
are for pulsar's working tree at `9fe0e98` on `chore/maintenance-pass`, with
that branch's uncommitted changes, the root module and `examples/` together.
The current release is v2.16.0, which pulsar runs since #121; it ships the
same linters (see "Rechecked 2026-12-23").

## Method

- golangci-lint's linters: `bin/golangci-lint-v2.15.0 linters --json`, a
  binary built from `25c5369a` on 2026-10-16, run 2026-12-03, primary;
  checked against the source at the
  [v2.15.0 tag](https://github.com/golangci/golangci-lint/tree/v2.15.0)
  (`pkg/lint/lintersdb/builder_linter.go`, `pkg/golinters/*`), read
  2026-12-03, primary.
- Projects: each configuration fetched through the GitHub API at the head of
  its default branch on 2026-12-03. A project's linters are its `default`
  set, plus `enable`, minus `disable`. v2.15.0 lets `disable` win when both
  name a linter (tested with a configuration that does both). Deprecated
  names are counted under their successors (`wsl` as `wsl_v5`). Custom
  plugins are left out: Kubernetes' `logcheck` and `sorted`, Cilium's
  `kubeapilinter`.
- Findings here: `golangci-lint run` with `--enable-only` and the linters
  in question, `--max-issues-per-linter 0`, `--max-same-issues 0` and
  `--uniq-by-line=false`, in the root and in `examples/`, run 2026-12-03.

## What golangci-lint v2.15.0 ships

- 115 linters. Three are deprecated for a "new major version":
  `exhaustruct` (for `exhaustruct_v5`, since v2.13.0), `gomodguard` (for
  `gomodguard_v2`, since v2.12.0) and `wsl` (for `wsl_v5`, since v2.2.0)
  ([`builder_linter.go`](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/lint/lintersdb/builder_linter.go),
  read 2026-12-03, primary). The other 112 are all in the adoption table
  below.
- `standard` enables five: `errcheck`, `govet`, `ineffassign`, `staticcheck`
  and `unused` (`linters --json`, group `standard`).
- `govet` runs, by default, the analyzers `go vet` runs, plus `inline`
  ([`govet.go`](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/golinters/govet/govet.go#L116-L153),
  read 2026-12-03, primary; compared with `go tool vet help`, go1.27.4, run
  2026-12-03).
- `staticcheck` runs `all` except ST1000, ST1003, ST1016, ST1020, ST1021 and
  ST1022 unless `checks` is set; a `checks` list replaces that default
  rather than amending it
  ([`staticcheck.go`](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/golinters/staticcheck/staticcheck.go#L61-L84),
  read 2026-12-03, primary). Hydra's `checks: ["-SA1019"]` therefore turns
  on no check; it is still counted as running `staticcheck`.
- `revive` with no settings runs revive's 23 default rules (revive v1.17.1,
  per the tag's `go.mod`; rule list from `GL_DEBUG=revive`, run 2026-12-03):
  blank-imports, context-as-argument, context-keys-type, dot-imports,
  empty-block, error-naming, error-return, error-strings, errorf, exported,
  increment-decrement, indent-error-flow, package-comments, range,
  receiver-naming, redefines-builtin-id, superfluous-else, time-naming,
  unexported-return, unreachable-code, unused-parameter, var-declaration,
  var-naming.
- Four exclusion presets, defined in
  [`exclusion_presets.go`](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/result/processors/exclusion_presets.go)
  (read 2026-12-03, primary): `comments` (revive's `exported` and
  `package-comments`, staticcheck's ST1000 and ST1020–ST1022),
  `std-error-handling` (unchecked `Close`, `Flush`, print functions,
  `os.Remove`, `os.Setenv`), `common-false-positives` (gosec G103, G204's
  "Subprocess launched with variable", G304) and `legacy` (two `go vet`
  messages, SA4011, gosec G104, G301, G302, G307). The
  [migration guide](https://golangci-lint.run/docs/product/migration-guide/)
  (read 2026-12-03, primary) converts v1's `exclude-use-default: true` into
  all four; v1 defaulted it to true
  ([v1.64.8 reference](https://github.com/golangci/golangci-lint/blob/v1.64.8/.golangci.reference.yml),
  read 2026-12-03, primary). A preset in a v2 configuration may be inherited
  from v1 rather than chosen.

## Surveyed projects

Nine chosen beforehand (Kubernetes, Prometheus, etcd, Grafana, Caddy, Ory
Hydra, Zitadel, Dex, golangci-lint itself), then 21 CNCF and Go projects
found to keep a golangci-lint configuration. All 30 are
v2 configurations. grpc-go, Flux and CockroachDB keep none and are not
counted.

| Project                                | Configuration at commit (commit date)                                                                                                                                   | `default`  | Linters on |
| -------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------- | ---------: |
| kubernetes/kubernetes                  | [`hack/golangci.yaml` @ `95543ece9b16`](https://github.com/kubernetes/kubernetes/blob/95543ece9b16e17d866212c9079d7757fee5220e/hack/golangci.yaml) (2026-12-02)         | `none`     |         14 |
| prometheus/prometheus                  | [`.golangci.yml` @ `f4f7b0b9ce49`](https://github.com/prometheus/prometheus/blob/f4f7b0b9ce495c4ff266eb116d95c3be502ca307/.golangci.yml) (2026-12-02)                   | `standard` |         23 |
| etcd-io/etcd                           | [`tools/.golangci.yaml` @ `d53e2e0eace8`](https://github.com/etcd-io/etcd/blob/d53e2e0eace8344730ebcbb71efebb744880f33c/tools/.golangci.yaml) (2026-12-02)              | `none`     |         16 |
| grafana/grafana                        | [`.golangci.yml` @ `c96581795c16`](https://github.com/grafana/grafana/blob/c96581795c16332669ac4145ff7b1072e1dc2059/.golangci.yml) (2026-12-03)                         | `none`     |         22 |
| caddyserver/caddy                      | [`.golangci.yml` @ `23ef0d17ecbf`](https://github.com/caddyserver/caddy/blob/23ef0d17ecbf79da414e48e2918886d4d1356d34/.golangci.yml) (2026-12-02)                       | `none`     |         32 |
| ory/hydra                              | [`.golangci.yml` @ `4174065ffb05`](https://github.com/ory/hydra/blob/4174065ffb052799890f7480f5360a877a67ffc1/.golangci.yml) (2026-07-29)                               | `standard` |          5 |
| zitadel/zitadel                        | [`.golangci.yaml` @ `f4e886ff92e7`](https://github.com/zitadel/zitadel/blob/f4e886ff92e703e4b4ea1a55ce64bb82b3e7be4b/.golangci.yaml) (2026-12-01)                       | `standard` |         20 |
| dexidp/dex                             | [`.golangci.yaml` @ `5bd1b03ab2ef`](https://github.com/dexidp/dex/blob/5bd1b03ab2efb3ec20607df2b0541d7344ec86fe/.golangci.yaml) (2026-12-01)                            | `standard` |         14 |
| golangci/golangci-lint                 | [`.golangci.yml` @ `8fd5a8d90f97`](https://github.com/golangci/golangci-lint/blob/8fd5a8d90f97f25b2c1aff3f9c26c10f33d09c4d/.golangci.yml) (2026-12-03)                  | `none`     |         32 |
| traefik/traefik                        | [`.golangci.yml` @ `ab1ac8cf1eee`](https://github.com/traefik/traefik/blob/ab1ac8cf1eee7d328b04bf7cf4efaa2a399874ea/.golangci.yml) (2026-12-01)                         | `all`      |         75 |
| containerd/containerd                  | [`.golangci.yml` @ `10d53ade9c5e`](https://github.com/containerd/containerd/blob/10d53ade9c5ed0c5dc9d424cdcb5a29477d23dc7/.golangci.yml) (2026-12-03)                   | `standard` |         15 |
| moby/moby                              | [`.golangci.yml` @ `da8c0e4b5d83`](https://github.com/moby/moby/blob/da8c0e4b5d83ea1c801b9aa8dfcd419cb0142fbe/.golangci.yml) (2026-12-02)                               | `standard` |         36 |
| cilium/cilium                          | [`.golangci.yaml` @ `28a6f5a5f41a`](https://github.com/cilium/cilium/blob/28a6f5a5f41ac404e2cc08f7e2e1048a338bd863/.golangci.yaml) (2026-12-03)                         | `none`     |         16 |
| argoproj/argo-cd                       | [`.golangci.yaml` @ `1c8139f9d8ed`](https://github.com/argoproj/argo-cd/blob/1c8139f9d8edf5294a8fa88a7ce31ff4c215494a/.golangci.yaml) (read 2026-12-23)                 | `standard` |         25 |
| open-telemetry/opentelemetry-collector | [`.golangci.yml` @ `cc6f47267f0a`](https://github.com/open-telemetry/opentelemetry-collector/blob/cc6f47267f0a5bfbcab3bfdb4274f834a3af8575/.golangci.yml) (2026-12-02)  | `standard` |         26 |
| istio/istio                            | [`common/config/.golangci.yml` @ `8cfc7da66ef5`](https://github.com/istio/istio/blob/8cfc7da66ef5c2f40158def83ea352d1c31e1e33/common/config/.golangci.yml) (2026-12-03) | `none`     |         14 |
| helm/helm                              | [`.golangci.yml` @ `54a8b35ba993`](https://github.com/helm/helm/blob/54a8b35ba993f39871e3b4fc22de73e10a34e457/.golangci.yml) (2026-11-30)                               | `none`     |         26 |
| thanos-io/thanos                       | [`.golangci.yml` @ `a260a9bb741e`](https://github.com/thanos-io/thanos/blob/a260a9bb741ef9c01e25be085fc6813cce99f3a4/.golangci.yml) (2026-11-26)                        | `standard` |         10 |
| kubernetes-sigs/controller-runtime     | [`.golangci.yml` @ `1e19b8e06116`](https://github.com/kubernetes-sigs/controller-runtime/blob/1e19b8e06116d06d05dc518c6632817cef14e083/.golangci.yml) (2026-11-26)      | `none`     |         39 |
| go-gitea/gitea                         | [`.golangci.yml` @ `70adb2462638`](https://github.com/go-gitea/gitea/blob/70adb2462638c72960cd7c81c07f0f068a0ce4c9/.golangci.yml) (2026-12-03)                          | `none`     |         27 |
| cli/cli                                | [`.golangci.yml` @ `88e8d7abc3e5`](https://github.com/cli/cli/blob/88e8d7abc3e5b1429f05d6902e7da61b91f23f1b/.golangci.yml) (2026-12-01)                                 | `none`     |         20 |
| hashicorp/vault                        | [`.golangci.yml` @ `84607ce9b531`](https://github.com/hashicorp/vault/blob/84607ce9b53151ac129d8fd1bbc850f6958f0cc4/.golangci.yml) (2026-12-02)                         | `standard` |          6 |
| hashicorp/consul                       | [`.golangci.yml` @ `14966b2acbf7`](https://github.com/hashicorp/consul/blob/14966b2acbf7f0e6fc734061ac84f5b74d6f7c04/.golangci.yml) (2026-12-02)                        | `none`     |          8 |
| jaegertracing/jaeger                   | [`.golangci.yml` @ `2b754b319577`](https://github.com/jaegertracing/jaeger/blob/2b754b319577a3fc9c8005c9585ff654def48eaf/.golangci.yml) (2026-12-02)                    | `standard` |         27 |
| grafana/loki                           | [`.golangci.yml` @ `8f24bd79dce1`](https://github.com/grafana/loki/blob/8f24bd79dce1eea4a93356518db33a3aaebd8b9b/.golangci.yml) (2026-12-03)                            | `standard` |         12 |
| cert-manager/cert-manager              | [`.golangci.yaml` @ `78a053305e59`](https://github.com/cert-manager/cert-manager/blob/78a053305e5923bf5255a5ae0a16de0ae1021ff4/.golangci.yaml) (2026-11-29)             | `none`     |         56 |
| openfga/openfga                        | [`.golangci.yaml` @ `a6d23adba6a6`](https://github.com/openfga/openfga/blob/a6d23adba6a686d94d337958816559acb191f4c1/.golangci.yaml) (2026-12-01)                       | `standard` |         26 |
| spiffe/spire                           | [`.golangci.yml` @ `43dea9781bae`](https://github.com/spiffe/spire/blob/43dea9781baec090683bcf1e86509e5497d60944/.golangci.yml) (2026-12-02)                            | `standard` |         28 |
| vitessio/vitess                        | [`.golangci.yml` @ `4b6f00e56c51`](https://github.com/vitessio/vitess/blob/4b6f00e56c51dd36785bcc9f66816b550de2e30f/.golangci.yml) (2026-12-03)                         | `none`     |         16 |
| minio/minio                            | [`.golangci.yml` @ `7aac2a2c5b7c`](https://github.com/minio/minio/blob/7aac2a2c5b7c882e68c1ce017d8256be2feea27f/.golangci.yml) (2026-02-12)                             | `none`     |         13 |

The median project runs 21 linters; pulsar runs 39. Two configurations are
outliers: Traefik runs `default: all` less 37, and Zitadel's `disable` list
names 59 linters that `standard` would not run anyway.

## Adoption

"Enabled" is the number of the 30 projects whose effective set includes the
linter. "Explicitly disabled" counts `linters.disable` entries; Zitadel's list
is mostly a no-op, so the count without it follows. "Findings here" is what
the linter, with its default settings, reports on pulsar; "—" marks linters
that need configuration first or check a library pulsar does not use.

| Linter                             | Enabled (of 30) |   Explicitly disabled | In pulsar / findings here |
| ---------------------------------- | --------------: | --------------------: | ------------------------- |
| `govet` (standard)                 |              30 |                     0 | enabled                   |
| `ineffassign` (standard)           |              30 |                     0 | enabled                   |
| `staticcheck` (standard)           |              28 |                     1 | enabled                   |
| `unused` (standard)                |              28 |                     0 | enabled                   |
| `misspell`                         |              23 |                     0 | enabled                   |
| `unconvert`                        |              21 |                     0 | enabled                   |
| `depguard`                         |              19 | 1 (0 without Zitadel) | enabled                   |
| `errcheck` (standard)              |              19 |                     4 | enabled                   |
| `gocritic`                         |              19 |                     0 | enabled                   |
| `revive`                           |              19 | 1 (0 without Zitadel) | enabled                   |
| `copyloopvar`                      |              15 |                     0 | enabled                   |
| `errorlint`                        |              15 |                     0 | enabled                   |
| `testifylint`                      |              15 |                     0 | —                         |
| `whitespace`                       |              15 | 1 (0 without Zitadel) | 0                         |
| `modernize`                        |              14 |                     0 | enabled                   |
| `nolintlint`                       |              14 |                     0 | enabled                   |
| `nakedret`                         |              13 |                     0 | enabled                   |
| `unparam`                          |              13 | 2 (1 without Zitadel) | 0                         |
| `bodyclose`                        |              12 |                     1 | enabled                   |
| `usetesting`                       |              12 |                     0 | enabled                   |
| `gosec`                            |              11 | 2 (1 without Zitadel) | enabled                   |
| `perfsprint`                       |              11 |                     0 | enabled                   |
| `usestdlibvars`                    |              10 | 1 (0 without Zitadel) | enabled                   |
| `forbidigo`                        |              10 | 1 (0 without Zitadel) | enabled                   |
| `asciicheck`                       |               8 |                     0 | 0                         |
| `bidichk`                          |               8 | 1 (0 without Zitadel) | 0                         |
| `dogsled`                          |               8 | 1 (0 without Zitadel) | 0                         |
| `durationcheck`                    |               8 | 1 (0 without Zitadel) | enabled                   |
| `exhaustive`                       |               8 |                     1 | enabled                   |
| `asasalint`                        |               7 |                     0 | 0                         |
| `exptostd`                         |               7 |                     0 | enabled                   |
| `fatcontext`                       |               7 |                     0 | enabled                   |
| `goprintffuncname`                 |               7 | 1 (0 without Zitadel) | 0                         |
| <https://github.com/julz/importas> |               7 | 1 (0 without Zitadel) | —                         |
| `mirror`                           |               7 |                     0 | 0                         |
| `wastedassign`                     |               7 | 1 (0 without Zitadel) | 0                         |
| `errname`                          |               6 |                     0 | enabled                   |
| `gocheckcompilerdirectives`        |               6 |                     0 | 0                         |
| `nilerr`                           |               6 | 1 (0 without Zitadel) | enabled                   |
| `nosprintfhostport`                |               6 |                     0 | 0                         |
| `reassign`                         |               6 | 1 (0 without Zitadel) | enabled                   |
| `sloglint`                         |               6 |                     0 | enabled                   |
| `thelper`                          |               6 | 1 (0 without Zitadel) | enabled                   |
| `contextcheck`                     |               5 |                     1 | enabled                   |
| `decorder`                         |               5 | 1 (0 without Zitadel) | 0                         |
| `dupl`                             |               5 | 2 (1 without Zitadel) | 0                         |
| `dupword`                          |               5 | 1 (0 without Zitadel) | 8                         |
| `gomodguard_v2`                    |               5 | 2 (1 without Zitadel) | —                         |
| `intrange`                         |               5 |                     0 | enabled                   |
| `noctx`                            |               5 | 2 (1 without Zitadel) | enabled                   |
| `prealloc`                         |               5 | 2 (1 without Zitadel) | 12                        |
| `promlinter`                       |               5 | 1 (0 without Zitadel) | —                         |
| `errchkjson`                       |               4 | 1 (0 without Zitadel) | enabled                   |
| `ginkgolinter`                     |               4 |                     0 | —                         |
| `gochecksumtype`                   |               4 |                     0 | 0                         |
| `goconst`                          |               4 | 1 (0 without Zitadel) | 647                       |
| `gocyclo`                          |               4 | 2 (1 without Zitadel) | 4                         |
| `godot`                            |               4 | 1 (0 without Zitadel) | 0                         |
| `goheader`                         |               4 | 1 (0 without Zitadel) | —                         |
| `nilnesserr`                       |               4 |                     0 | 0                         |
| `predeclared`                      |               4 | 1 (0 without Zitadel) | enabled                   |
| `canonicalheader`                  |               3 |                     0 | 0                         |
| `godoclint`                        |               3 |                     0 | 0                         |
| `loggercheck`                      |               3 | 1 (0 without Zitadel) | 0                         |
| `makezero`                         |               3 | 2 (1 without Zitadel) | 0                         |
| `protogetter`                      |               3 |                     0 | —                         |
| `sqlclosecheck`                    |               3 |                     1 | 0                         |
| `tagalign`                         |               3 |                     0 | 0                         |
| `testableexamples`                 |               3 | 1 (0 without Zitadel) | 0                         |
| `clickhouselint`                   |               2 |                     0 | —                         |
| `forcetypeassert`                  |               2 | 2 (1 without Zitadel) | 9                         |
| `funlen`                           |               2 | 1 (0 without Zitadel) | 46                        |
| `gochecknoinits`                   |               2 | 2 (1 without Zitadel) | 0                         |
| `godox`                            |               2 | 1 (0 without Zitadel) | 0                         |
| `gomoddirectives`                  |               2 | 1 (0 without Zitadel) | —                         |
| `grouper`                          |               2 | 1 (0 without Zitadel) | 0                         |
| `iface`                            |               2 |                     0 | 0                         |
| `interfacebloat`                   |               2 | 1 (0 without Zitadel) | 0                         |
| `iotamixing`                       |               2 |                     0 | 0                         |
| `lll`                              |               2 | 2 (1 without Zitadel) | 573                       |
| `musttag`                          |               2 |                     0 | 1                         |
| `recvcheck`                        |               2 |                     0 | 0                         |
| `tparallel`                        |               2 | 2 (1 without Zitadel) | enabled                   |
| `zerologlint`                      |               2 |                     0 | —                         |
| `arangolint`                       |               1 |                     0 | —                         |
| `embeddedstructfieldcheck`         |               1 |                     0 | 7                         |
| `err113`                           |               1 | 2 (1 without Zitadel) | 115                       |
| `exhaustruct_v5`                   |               1 | 3 (2 without Zitadel) | 569                       |
| `funcorder`                        |               1 |                     0 | 9                         |
| `gocognit`                         |               1 |                     1 | 11                        |
| `gosmopolitan`                     |               1 |                     1 | 0                         |
| `inamedparam`                      |               1 |                     0 | 0                         |
| `mnd`                              |               1 | 2 (1 without Zitadel) | 21                        |
| `nilnil`                           |               1 | 3 (2 without Zitadel) | enabled                   |
| `rowserrcheck`                     |               1 |                     1 | 0                         |
| `spancheck`                        |               1 |                     1 | —                         |
| `tagliatelle`                      |               1 | 2 (1 without Zitadel) | 85                        |
| `unqueryvet`                       |               1 |                     0 | 1                         |
| `containedctx`                     |               0 | 2 (1 without Zitadel) | enabled                   |
| `cyclop`                           |               0 | 2 (1 without Zitadel) | 47                        |
| `gochecknoglobals`                 |               0 | 2 (1 without Zitadel) | 56                        |
| `ireturn`                          |               0 | 2 (1 without Zitadel) | 2                         |
| `maintidx`                         |               0 | 2 (1 without Zitadel) | 3                         |
| `nestif`                           |               0 | 2 (1 without Zitadel) | 3                         |
| `nlreturn`                         |               0 | 2 (1 without Zitadel) | 557                       |
| `noinlineerr`                      |               0 |                     1 | 223                       |
| `nonamedreturns`                   |               0 | 2 (1 without Zitadel) | 42                        |
| `paralleltest`                     |               0 | 2 (1 without Zitadel) | enabled                   |
| `testpackage`                      |               0 | 2 (1 without Zitadel) | 29                        |
| `varnamelen`                       |               0 | 2 (1 without Zitadel) | 441                       |
| `wrapcheck`                        |               0 | 2 (1 without Zitadel) | 70                        |
| `wsl_v5`                           |               0 | 3 (2 without Zitadel) | 2357                      |

## Findings

### pulsar against the majority

- Every linter a majority enables, pulsar runs: `govet`, `ineffassign` (30),
  `staticcheck`, `unused` (28), `misspell` (23), `unconvert` (21),
  `depguard`, `errcheck`, `gocritic`, `revive` (19). Of the formatters,
  `goimports` (21) and `gofmt` (17) have a majority; pulsar runs both.
  `gofumpt` (12) and `gci` (11) do not.
- `errcheck` is in `standard` but four projects turn it off: containerd,
  Dex, Jaeger and Moby. Dex also turns off `staticcheck`.
- Exactly half (15) run `copyloopvar`, `errorlint`, `testifylint` and
  `whitespace`. pulsar runs the first two; it bans testify, so
  `testifylint` has nothing to check; `whitespace` reports nothing here.
  `unparam` (13) reports nothing here either.
- pulsar runs 16 linters that fewer than eight projects run: `containedctx`
  (0), `paralleltest` (0), `nilnil` (1), `tparallel` (2), `errchkjson` (4),
  `predeclared` (4), `contextcheck` (5), `intrange` (5), `noctx` (5),
  `errname` (6), `nilerr` (6), `reassign` (6), `sloglint` (6), `thelper` (6),
  `exptostd` (7), `fatcontext` (7). Only `containedctx` and `paralleltest`
  are run by none.

### Settings across the projects

- Exclusion presets: `std-error-handling` 19 (21 counting Prometheus and
  controller-runtime, which copy its rule by hand), `comments` 18,
  `common-false-positives` 16, `legacy` 16. pulsar uses none.
- gosec: 11 projects run it. Nine exclude G204 and G304 everywhere, seven of
  them through a preset; six name G204 themselves (Caddy, cert-manager,
  cli/cli, containerd, Moby, controller-runtime) and four G304 (cli/cli,
  containerd, Moby, controller-runtime). Next come G115 (6), G306 (4) and
  G404 (4). Jaeger and cli/cli turn gosec off in test files. pulsar has 43
  `//nolint:gosec` directives, 28 of them in test files: G101 15, G204 7,
  G304 4, G710 4, G115 3, G403 3, G407 2, one each of G117, G124 and G706,
  and two that name no rule (a fake executable written with mode 0o755).
- staticcheck: 16 of the 28 that run it start `checks` with `all`, then each
  removes some. No check that golangci-lint leaves off is on in a majority:
  ST1022 10, ST1020 9, ST1021 9, ST1016 8, ST1000 6, ST1003 4. Set to
  `["all"]`, `checks` gives 0 findings here.
- govet: 9 set `enable-all`, and 7 of those then disable `shadow`. With
  `enable-all` less `fieldalignment` and `shadow`, pulsar has 0 findings.
- gocritic: 4 set `enable-all`, 2 enable every tag (Dex, golangci-lint), 2
  run a short hand-picked list (Grafana, Istio); the rest keep the default
  checks less a few. With `enable-all`, pulsar has 49 findings: hugeParam
  34, unnamedResult 5, rangeValCopy 5, importShadow 4, regexpSimplify 1.
  All four `enable-all` projects (Argo CD, Helm, Jaeger, OpenTelemetry
  Collector) disable those first four themselves.
- revive: of the 19 that run it, none enables a rule outside the 23 defaults
  in a majority; the most common are if-return (7), early-return (5) and
  use-any (5). Jaeger enables all rules less a few, one fewer since it
  turned on `unchecked-type-assertion` on 2026-12-12.
- nolintlint: `require-specific` in 5 of the 14 that run it,
  `require-explanation` in 2 (Gitea, golangci-lint). pulsar sets both.

### Linters that contradict an authority

| Linter             | What it enforces                            | Authority against it                                                                                                                                                                           | Enabled | Findings here |
| ------------------ | ------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------: | ------------: |
| `lll`              | A maximum line length                       | Google Guide, Line length: "There is no fixed line length for Go source code"; Code Review Comments, Line Length: "There is no rigid line length limit in Go code"                             |       2 |           573 |
| `funlen`           | A maximum function length                   | Code Review Comments, Line Length: "There's no rule 'never have a function more than N lines long' … the solution is to change where the function boundaries are, not to start counting lines" |       2 |            46 |
| `varnamelen`       | Name length by distance of use              | Google Decisions, Variable names: its numbers "are not strict rules"; Code Review Comments, Variable Names: "Common variables such as loop indices and readers can be a single letter"         |       0 |           441 |
| `nonamedreturns`   | No named results                            | Code Review Comments, Named Result Parameters, and Google Decisions, Named result parameters, both name results where it helps; its README: "I hate named returns"                             |       0 |            42 |
| `noinlineerr`      | No `if err := f(); err != nil`              | Effective Go, If: "it's common to see one used to set up a local variable", with exactly that form                                                                                             |       0 |           223 |
| `err113`           | Errors only from package-level sentinels    | Google Best Practices, Error structure: structure "If callers need to interrogate the error"; Adding information to errors annotates with `fmt.Errorf`                                         |       1 |           115 |
| `wrapcheck`        | Wrap every error from another package       | Google Best Practices, Adding information to errors: "Don't add an annotation if its sole purpose is to indicate a failure … just return err instead"                                          |       0 |            70 |
| `gochecknoglobals` | No package-level variables                  | Code Review Comments, Contexts, names "globals" among the places for application data; Google Best Practices, Global state, is about APIs that force clients onto shared state                 |       0 |            56 |
| `exhaustruct_v5`   | Every field set in a literal                | Google Decisions, Zero-value fields: they "may be omitted from struct literals when clarity is not lost"                                                                                       |       1 |           569 |
| `testpackage`      | Tests in a `_test` package                  | Google Decisions, Test package: "Tests may be defined in the same package as the code being tested"                                                                                            |       0 |            29 |
| `prealloc`         | Preallocated slices                         | Google Best Practices, Size hints: "Most code does not need a size hint or preallocation"                                                                                                      |       5 |            12 |
| `tagliatelle`      | One case for struct tags (camel by default) | The specifications in scope fix the wire names, such as `access_token` (RFC 6749 §5.1)                                                                                                         |       1 |            85 |
| `godox`            | No `TODO` comments                          | AGENTS.md asks for `TODO(#n)`, not for none                                                                                                                                                    |       2 |             0 |

Sources: [Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[Effective Go](https://go.dev/doc/effective_go),
[Google Guide](https://google.github.io/styleguide/go/guide),
[Google Decisions](https://google.github.io/styleguide/go/decisions),
[Google Best Practices](https://google.github.io/styleguide/go/best-practices),
[nonamedreturns](https://github.com/firefart/nonamedreturns), all read
2026-12-03, primary.

Others have no authority behind them and describe themselves as a
preference: `wsl_v5` "wants you to use empty lines to separate grouping of
different types to increase readability" (2,357 findings here;
[README](https://github.com/bombsimon/wsl)), `nlreturn` "requires a new line
before return and branch statements … to increase code clarity" (557;
[README](https://github.com/ssgreg/nlreturn)). `gofmt` is the formatting
authority and asks for neither. The complexity metrics (`cyclop` 47,
`gocognit` 11, `gocyclo` 4, `nestif` 3, `maintidx` 3) set thresholds no
authority states, and Code Review Comments' passage on function length
applies to them as well. `goconst` (647, 624 of them in tests) and `mnd`
(21) have no authority for or against. All READMEs read 2026-12-03,
primary.

`ireturn` is often listed with these, but the authorities side with it. Code Review
Comments, Interfaces: "The implementing package should return concrete
(usually pointer or struct) types"; Google Decisions, Interfaces: "Functions
should take interfaces as arguments but return concrete types", adding that
"Sometimes returning an interface is acceptable for encapsulation … and
certain constructs like command, chaining, factory, and strategy patterns".
Its two findings here are both such factories: `worker.NewTokenSource` and a
test's `newWorker` return `oauth2.TokenSource`.

### Overlaps

- `intrange` and `modernize`'s `rangeint` both report a three-clause loop
  over an integer, tested on the same file. `rangeint` is one of the
  analyzers `go fix` applies (`go tool fix help`, go1.27.4, run 2026-12-03;
  [Go 1.26 release notes](https://go.dev/doc/go1.26#go-command): "The
  venerable go fix command has been completely revamped and is now the home
  of Go's modernizers", read 2026-12-03, primary). That they report exactly
  the same set of loops is **UNVERIFIED**. Of the 14 projects running
  `modernize`, 4 also run `intrange`.
- `copyloopvar` and `modernize`'s `forvar` both report `v := v` in a loop;
  `forvar` is also a `go fix` analyzer. Of the 14 running `modernize`, 8
  also run `copyloopvar`.
- `predeclared` and revive's `redefines-builtin-id` are not redundant: on
  the same file, `predeclared` reported a parameter named `len`, which
  revive did not.
- The presets against the authorities: `comments` hides the checks behind
  Code Review Comments' Doc Comments and Comment Sentences;
  `std-error-handling` hides unchecked `Close` and friends, against Code
  Review Comments, Handle Errors: "Do not discard errors using \_ variables.
  If a function returns an error, check it"; `legacy` hides two `go vet`
  messages. `common-false-positives` contradicts none. With it, gosec still
  reports G702 (command injection) and G703 (path traversal) by taint
  analysis, and G204's tainted-input message (tested on a handler that
  passes a query parameter to `os.ReadFile` and `exec.Command`).

## What pulsar takes from this

The configuration already runs everything a majority runs and nothing that
contradicts an authority. Three linter changes and one setting have the
support of a majority or an authority.

### Add

- **`godot`.** Enabled by 4 of 30 (OpenFGA, Prometheus, Thanos, Traefik).
  Authority: Code Review Comments, Comment Sentences: comments documenting
  declarations "should be full sentences … and end in a period"; Google
  Decisions, Comment sentences: "Documentation comments should always be
  complete sentences, and as such should always be capitalized and
  punctuated"; go.dev/doc/comment: "Go doc comments use complete
  sentences". Its default scope is top-level declaration comments, the ones
  Google holds to that rule, not the end-of-line comments it exempts. Its
  [README](https://github.com/tetafro/godot) quotes Code Review Comments.
  Findings here: 0.

### Remove

- **`intrange`.** Enabled by 5 of 30, and by 4 of the 14 that run
  `modernize`, whose `rangeint` reports the same loop and is the analyzer
  `go fix` applies. Findings either way: 0.
- **`paralleltest`.** Enabled by none of the 30; Traefik, which starts from
  `all`, disables it. No authority asks for `t.Parallel`: Go Test Comments
  says nothing on it, and Google Decisions, Subtests, mentions "controlling
  parallelism" only as something subtests allow. Its one directive here,
  `internal/registry/argon2_test.go:20`, goes with it; nolintlint does not
  report a directive for a linter that is off, so it must be deleted by
  hand. pulsar's 371 `t.Parallel` calls stay, and `tparallel` still checks
  how they are used. This is the change with the most taste in it:
  `docs/research/go-and-terraform.md` keeps tests parallel on purpose, and
  without the linter that becomes a convention rather than a gate.

### Change

- **Exclusion preset `common-false-positives`.** Used by 16 of 30, and 9 of
  the 11 that run gosec exclude G204 and G304 everywhere. No authority is
  against it, and the taint-analysis rules G702 and G703 still report
  tainted input. Here it turns 8 `//nolint:gosec` directives unused, which
  nolintlint reports, so they are deleted in the same change:
  `examples/cmd/cli/main.go:103`, `examples/cmd/worker/main.go:67`,
  `internal/harness/commitmsg_test.go:68`,
  `internal/harness/setupplugins_test.go:103`, `:118` and `:126`,
  `internal/harness/stopcheck_test.go:50` and
  `internal/registry/registry.go:399`. The other three G204 directives
  stay: gosec still reports those lines under a message the preset does not
  match, so nolintlint finds them used.

### Considered and not taken

- **`std-error-handling`** (21 of 30): contradicts Code Review Comments,
  Handle Errors. pulsar's 9 `//nolint:errcheck` directives keep a reason at
  each site.
- **`comments`** (18 of 30): contradicts Code Review Comments, Doc Comments
  and Comment Sentences.
- **`legacy`** (16 of 30): hides `go vet` output.
- **`whitespace`** (15, half) and **`unparam`** (13): no majority and no
  authority, though either would cost nothing today.
- **staticcheck `checks: ["all"]`, govet `enable-all`, gocritic
  `enable-all`**: no majority for any; 0, 0 and 49 findings.
- **`ireturn`**: supported in principle by Code Review Comments and Google
  Decisions, run by none of the 30, and both findings here are the
  exceptions Google allows.
- **revive rules beyond the defaults**: none has a majority of revive's
  users.
- **gosec off in tests**: two projects (Jaeger, cli/cli).

### What stays

| Linter                                                                                                                                                                                    | Enabled (of 30) | Basis                                                                                                                                                                   |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------: | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused`                                                                                                                               |           19–30 | Majority; `govet` is `go vet`; `errcheck` is Code Review Comments, Handle Errors                                                                                        |
| `misspell`, `unconvert`, `depguard`, `gocritic`, `revive`                                                                                                                                 |           19–23 | Majority                                                                                                                                                                |
| `containedctx`                                                                                                                                                                            |               0 | Code Review Comments, Contexts: "Don't add a Context member to a struct type"                                                                                           |
| `contextcheck`, `noctx`                                                                                                                                                                   |               5 | Code Review Comments, Contexts: pass Contexts "along the entire function call chain … to outgoing requests"; `contextcheck` costs 3 directives for false positives here |
| `nilnil`                                                                                                                                                                                  |               1 | Code Review Comments and Google Decisions, In-band errors                                                                                                               |
| `nakedret`                                                                                                                                                                                |              13 | Code Review Comments, Named Result Parameters; Google Decisions: "Naked returns are acceptable only in a small function"                                                |
| `modernize`, `copyloopvar`                                                                                                                                                                |          14, 15 | `go fix`; `copyloopvar` overlaps `forvar`, and 8 of 14 `modernize` users keep both                                                                                      |
| `perfsprint`                                                                                                                                                                              |              11 | Google Best Practices, String concatenation                                                                                                                             |
| `errorlint`                                                                                                                                                                               |              15 | Google Best Practices, Error structure, compares with `errors.Is`                                                                                                       |
| `depguard` (testify), `forbidigo` (`reflect.DeepEqual`)                                                                                                                                   |          19, 10 | Go Test Comments, Assert Libraries; Equality Comparison and Diffs                                                                                                       |
| `thelper`                                                                                                                                                                                 |               6 | Go Test Comments, Mark Test Helpers; Google Decisions, Test helpers                                                                                                     |
| `predeclared`                                                                                                                                                                             |               4 | Reports parameters revive's `redefines-builtin-id` does not                                                                                                             |
| `gosec`                                                                                                                                                                                   |              11 | The security baseline's static check; 43 directives, each with a reason (35 after the change below)                                                                     |
| `nolintlint`, `bodyclose`, `usetesting`, `usestdlibvars`, `exhaustive`, `durationcheck`, `exptostd`, `fatcontext`, `errname`, `nilerr`, `reassign`, `sloglint`, `errchkjson`, `tparallel` |            2–14 | No majority and no authority either way; none has a directive against it here, so keeping it costs nothing                                                              |

The settings stay too: `depguard` and `forbidigo` carry Go Test Comments;
`misspell` `locale: US` carries AGENTS.md's American English; `nolintlint`'s
`require-explanation` and `require-specific` keep a reason at every
directive; `sloglint`'s `no-global: all` and `context: scope` and
`goimports`' `local-prefixes` have no majority or authority against them.

### Proposed diff

```diff
--- a/.golangci.yml
+++ b/.golangci.yml
@@ -30,7 +30,6 @@
     - copyloopvar
     - exptostd
     - gocritic
-    - intrange
     - modernize
     - perfsprint
     - predeclared
@@ -42,17 +41,23 @@
     # Tests (Go Test Comments: no assertion libraries, no reflect.DeepEqual).
     - depguard
     - forbidigo
-    - paralleltest
     - thelper
     - tparallel
     - usetesting

     # Housekeeping.
     - durationcheck
+    - godot
     - misspell
     - nakedret
     - nolintlint

+  exclusions:
+    # gosec's G103 and G304 heuristics, and G204's message for a plain
+    # variable; G204's other messages, G702 and G703 still report. See
+    # docs/research/linters.md.
+    presets:
+      - common-false-positives
+
   settings:
     depguard:
       rules:
```

With this configuration, `golangci-lint run` reports exactly the 8
directives listed under Change and nothing else (root and `examples/`, run
2026-12-03); `godot` reports nothing.

## Rechecked 2026-12-23

golangci-lint v2.15.0 -> [v2.16.0](https://golangci-lint.run/docs/product/changelog/#v2160),
released 2026-12-09:

- No linter was added, removed, renamed or newly deprecated: both releases
  list 115, with the same three deprecated, and `builder_linter.go`, the
  exclusion presets, and `govet`'s and `staticcheck`'s defaults are identical
  at the two tags. revive is still v1.17.1.
- Linters pulsar runs that changed version: `depguard` v2.3.0, `errchkjson`
  v0.5.0, `exhaustive` v0.18.0, `gosec` v2.30.0, `modernize` (`x/tools`
  v0.53.0), `predeclared` v0.4.0, and fixes to `bodyclose`, `errorlint` and
  `usetesting`.
- Run on pulsar at v0.1.0 with its own configuration, v2.15.0 reports nothing
  and v2.16.0 one issue, in the root module: gosec G706, "Log injection via
  taint analysis", at `internal/oidc/token.go:295`, where `serverError` logs
  an error under an endpoint name taken from the request's context. The name
  is one of two constants pulsar's own handlers put there (`withEndpoint`),
  and the error is an attribute, which `slog`'s handlers escape, so this
  reads as a false positive; an upgrade has to answer it, by a directive with
  its reason or by other code. #121 upgraded, and answered it with a
  directive. `examples/` reports nothing.

The 30 projects: the commits to every surveyed configuration file since
2026-12-03 were listed, and the files that changed were compared with the
surveyed versions. Eight changed. Only Argo CD's changes which linters run:
it enabled `forbidigo` on 2026-12-18, so Argo CD 24 -> 25 linters and
`forbidigo` 9 -> 10 of 30. The others changed settings: Kubernetes, Grafana,
Moby and the OpenTelemetry Collector `depguard`, `forbidigo` or custom-linter
rules, Prometheus and Jaeger revive rules, Gitea parallel runs. The median
stays 21 and no linter gains or loses a majority. The other 22 files have no
commit since the survey. Their links stay at the commits first read.

The authorities: every quotation above was found again in the current text of
Go Code Review Comments, Effective Go, go.dev/doc/comment, Google's Guide,
Decisions and Best Practices, and the linters' READMEs. Google's Decisions
changed its Subtests section on 2026-12-06
([`a5b696a`](https://github.com/google/styleguide/commit/a5b696a)); it still
mentions "controlling parallelism" only as something subtests allow, so the
reason for removing `paralleltest` stands. No linter pulsar runs checks its
new rule, that dependent steps belong in one test body without `t.Run`.

Not rechecked: the settings counts (presets, gosec, staticcheck, gocritic,
revive, nolintlint) in the 22 unchanged files, since the files are the same,
and the "Findings here" column, which is of 2026-12-03 with v2.15.0; whether
more projects have since adopted golangci-lint was not looked at.
