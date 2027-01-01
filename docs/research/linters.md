---
checked: 2026-12-23
look_by: 2027-07-01
decides:
  - .golangci.yml
watches: golangci-lint
---

# Go linters in golangci-lint configurations

**Changed in January 2027.** `.golangci.yml` now comes from the template
[nebula](https://github.com/palebluedot4/nebula/tree/main/docs/research),
which chose its linters by its own survey, `go-style.md`. Seven that this survey had kept
and the template leaves out were added back: `contextcheck`, `errchkjson`, `exhaustive`,
`exptostd`, `gosec`, `reassign` and `sloglint`. The preset stayed.

Surveyed 2026-12-03; rechecked 2026-12-23. It asks whether pulsar's
`.golangci.yml` enables what is widely endorsed and leaves off what is widely
not. The configuration had been chosen from Go's style documents and never
compared with what other Go projects enable. It is compared here with those
of 30 projects, and with the authorities in the order pulsar then used: the Go spec,
`gofmt`, `go vet` and `go fix`; Effective Go; Go Code Review Comments; Go Test
Comments; then the Google Go Style Guide. "Majority" means more than half of
the 30.

The answer: it already ran every linter a majority enables and none that
contradicts an authority. Four changes had the support of a majority or an
authority, and `.golangci.yml` has them: `godot` and the exclusion preset
`common-false-positives` were added, `intrange` and `paralleltest` removed.

Read from golangci-lint v2.15.0, its binary and the source at the
[tag](https://github.com/golangci/golangci-lint/tree/v2.15.0). pulsar runs
[v2.16.0](https://golangci-lint.run/docs/product/changelog/#v2160) since
#121, which ships the same 115 linters, exclusion presets, and `govet` and
`staticcheck` defaults. Counts of findings are those of v2.15.0 on 2026-12-03,
on pulsar's working tree at `9fe0e98`, before the changes, the root module and
`examples/` together.

## Surveyed projects

Nine chosen beforehand (Kubernetes, Prometheus, etcd, Grafana, Caddy, Ory
Hydra, Zitadel, Dex, golangci-lint itself), then 21 CNCF and Go projects
found to keep a golangci-lint configuration. All 30 are v2 configurations.
grpc-go, Flux and CockroachDB keep none and are not counted. Each was fetched
at the head of its default branch on 2026-12-03. A project's linters are its
`default` set, plus `enable`, minus `disable`; deprecated names count under
their successors, and custom plugins are left out.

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

The median project runs 21 linters; pulsar ran 39. By 2026-12-23 eight of the
files had changed, and only Argo CD's change altered which linters run: it
enabled `forbidigo`. The counts and its row are of that day; the links of the
others stay at the commits first read.

## What pulsar runs

| Linter                                                      | Enabled (of 30) | Basis                                                                                                                                                                   |
| ----------------------------------------------------------- | --------------: | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused` |           19–30 | Majority; `govet` is `go vet`; `errcheck` is Code Review Comments, Handle Errors                                                                                        |
| `misspell`, `unconvert`, `depguard`, `gocritic`, `revive`   |           19–23 | Majority                                                                                                                                                                |
| `containedctx`                                              |               0 | Code Review Comments, Contexts: "Don't add a Context member to a struct type"                                                                                           |
| `contextcheck`, `noctx`                                     |               5 | Code Review Comments, Contexts: pass Contexts "along the entire function call chain … to outgoing requests"; `contextcheck` costs 3 directives for false positives here |
| `nilnil`                                                    |               1 | Code Review Comments and Google Decisions, In-band errors                                                                                                               |
| `nakedret`                                                  |              13 | Code Review Comments, Named Result Parameters; Google Decisions: "Naked returns are acceptable only in a small function"                                                |
| `modernize`, `copyloopvar`                                  |          14, 15 | `go fix`; `copyloopvar` overlaps `forvar`, and 8 of 14 `modernize` users keep both                                                                                      |
| `perfsprint`                                                |              11 | Google Best Practices, String concatenation                                                                                                                             |
| `errorlint`                                                 |              15 | Google Best Practices, Error structure, compares with `errors.Is`                                                                                                       |
| `depguard` (testify), `forbidigo` (`reflect.DeepEqual`)     |          19, 10 | Go Test Comments, Assert Libraries; Equality Comparison and Diffs                                                                                                       |
| `thelper`                                                   |               6 | Go Test Comments, Mark Test Helpers; Google Decisions, Test helpers                                                                                                     |
| `predeclared`                                               |               4 | Reports parameters revive's `redefines-builtin-id` does not                                                                                                             |
| `gosec`                                                     |              11 | The security baseline's static check; 43 directives, each with a reason (35 after the change below)                                                                     |

`godot` (4) was added; see below. The others have no majority and no
authority either way, and none had a directive against it here, so keeping
them costs nothing: `nolintlint` (14), `bodyclose` and `usetesting` (12),
`usestdlibvars` (10), `exhaustive` and `durationcheck` (8), `exptostd` and
`fatcontext` (7), `errname`, `nilerr`, `reassign` and `sloglint` (6),
`errchkjson` (4) and `tparallel` (2).

Of the formatters, `goimports` (21) and `gofmt` (17) have a majority, and
pulsar runs both. `gofumpt` (12) and `gci` (11) do not.

The settings stayed too: `depguard` and `forbidigo` carry Go Test Comments;
`misspell` `locale: US` carries AGENTS.md's American English; `nolintlint`'s
`require-explanation` and `require-specific` keep a reason at every
directive; `sloglint`'s `no-global: all` and `context: scope` and
`goimports`' `local-prefixes`, which the template leaves out, have no majority or authority against them.

## What was changed

- **`godot`, added.** Enabled by 4 of 30 (OpenFGA, Prometheus, Thanos,
  Traefik). Authority: Code Review Comments, Comment Sentences: comments
  documenting declarations "should be full sentences … and end in a period";
  Google Decisions, Comment sentences: "Documentation comments should always
  be complete sentences, and as such should always be capitalized and
  punctuated"; go.dev/doc/comment: "Go doc comments use complete sentences".
  Its default scope is top-level declaration comments, the ones Google holds
  to that rule, not the end-of-line comments it exempts
  ([README](https://github.com/tetafro/godot)). It found nothing.
- **`intrange`, removed.** Enabled by 5 of 30, and by 4 of the 14 that run
  `modernize`, whose `rangeint` reports the same three-clause loop over an
  integer, tested on the same file, and is one of the analyzers `go fix`
  applies ([Go 1.26 release notes](https://go.dev/doc/go1.26#go-command)).
  That they report exactly the same set of loops is **UNVERIFIED**.
- **`paralleltest`, removed.** Enabled by none of the 30; Traefik, which
  starts from `all`, disables it. No authority asks for `t.Parallel`: Go Test
  Comments says nothing on it, and Google Decisions, Subtests, mentions
  "controlling parallelism" only as something subtests allow, still so after
  its change of 2026-12-06
  ([`a5b696a`](https://github.com/google/styleguide/commit/a5b696a)). This is
  the change with the most taste in it: pulsar's tests stay parallel on
  purpose, and `tparallel` still checks how `t.Parallel` is used, but without
  the linter that is a convention rather than a gate.
- **Exclusion preset `common-false-positives`, added.** It covers gosec's
  G103 and G304, and G204's "Subprocess launched with variable"
  ([`exclusion_presets.go`](https://github.com/golangci/golangci-lint/blob/v2.15.0/pkg/result/processors/exclusion_presets.go)).
  16 of 30 use it, and 9 of the 11 that run gosec exclude G204 and G304
  everywhere. No authority is against it. With it, gosec still reports G702
  (command injection) and G703 (path traversal) by taint analysis, and G204's
  tainted-input message (tested on a handler that passes a query parameter to
  `os.ReadFile` and `exec.Command`). It made 8 `//nolint:gosec` directives
  unused, which were deleted.

## Linters that contradict an authority

None is enabled. "Findings" is what each reported on pulsar with its default
settings.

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
| `godox`            | No `TODO` comments                          | `repocheck` asks for `TODO(#n)`, not for none                                                                                                                                                  |       2 |             0 |

Sources: [Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[Effective Go](https://go.dev/doc/effective_go),
[Google Guide](https://google.github.io/styleguide/go/guide),
[Google Decisions](https://google.github.io/styleguide/go/decisions),
[Google Best Practices](https://google.github.io/styleguide/go/best-practices),
[nonamedreturns](https://github.com/firefart/nonamedreturns), all read
2026-12-03; every quotation was found again on 2026-12-23.

Others have no authority behind them:

- `wsl_v5` "wants you to use empty lines to separate grouping of different
  types to increase readability" (2,357 findings;
  [README](https://github.com/bombsimon/wsl)), and `nlreturn` "requires a new
  line before return and branch statements … to increase code clarity" (557;
  [README](https://github.com/ssgreg/nlreturn)). `gofmt` is the formatting
  authority and asks for neither.
- The complexity metrics (`cyclop` 47, `gocognit` 11, `gocyclo` 4, `nestif` 3,
  `maintidx` 3) set thresholds no authority states, and Code Review Comments'
  passage on function length applies to them as well.
- `goconst` (647, 624 of them in tests) and `mnd` (21) have no authority for
  or against.

## Considered and not taken

- **Preset `std-error-handling`** (19 of 30; 21 counting Prometheus and
  controller-runtime, which copy its rule by hand): hides unchecked `Close`
  and friends, against Code Review Comments, Handle Errors: "Do not discard
  errors using \_ variables. If a function returns an error, check it".
  pulsar's `//nolint:errcheck` directives keep a reason at each site.
- **Preset `comments`** (18 of 30): hides the checks behind Code Review
  Comments' Doc Comments and Comment Sentences.
- **Preset `legacy`** (16 of 30): hides two `go vet` messages.
- A preset in a v2 configuration may be inherited from v1 rather than chosen:
  the [migration guide](https://golangci-lint.run/docs/product/migration-guide/)
  converts v1's default into all four.
- **`whitespace`** (15, half) and **`unparam`** (13): no majority and no
  authority, though either would have cost nothing. **`testifylint`** (15):
  pulsar bans testify, so it has nothing to check.
- **staticcheck `checks: ["all"]`, govet `enable-all`, gocritic
  `enable-all`**: no majority for any; 0, 0 and 49 findings. `govet`'s 0 is
  without `fieldalignment` and `shadow`.
- **`ireturn`** (0 of 30): supported in principle by Code Review Comments,
  Interfaces: "The implementing package should return concrete (usually
  pointer or struct) types", and by Google Decisions, Interfaces. Both
  findings here are factories, which Google allows.
- **revive rules beyond the 23 defaults**: none has a majority of the 19 that
  run it.
- **gosec off in tests**: two projects (Jaeger, cli/cli).

## What would change this

The test each linter was held to: a majority of comparable projects enabling
one pulsar does not run, or an authority asking for or against one. Only the
linter lists and changed files were rechecked on 2026-12-23; whether more
projects have since adopted golangci-lint was not looked at.
