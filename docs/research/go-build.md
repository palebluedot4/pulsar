# Go build flags: what projects ship with, and what pulsar needs

Surveyed 2026-12-03; rechecked 2026-12-23. It asks how well-known Go
projects build their release binaries and images, which `go build` flags the
Go documentation recommends, and whether pulsar's two builds should change.
They are the `Dockerfile`'s
`CGO_ENABLED=0 go build -trimpath -o /pulsar ./cmd/pulsar`, run in a build
context that holds only `go.mod`, `go.sum`, `cmd/` and `internal/` (no
`.git`), and the Makefile's `build` target, `go build ./...` in both modules,
which "compiles the packages but discards the
resulting object, serving only as a check that the packages can be built"
(`go help build`, Go 1.27.4). The image is built by `make conformance` and
`make examples`, on a developer's machine and in CI, and never pushed;
pulsar is never released as a binary and had no Git tags then. The commands
above are those surveyed; the `Dockerfile`'s changed as a result, under
"What pulsar takes from this". `docs/research/containers.md` covered the
`Dockerfile` from Docker's and Go's documentation; this survey adds what
projects do and measures the flags on pulsar itself. It does not repeat that
survey's findings on base images, cache mounts, `-a` or `-installsuffix`.

Every project's build configuration was read at the head of its default
branch through the GitHub API on 2026-12-03, at the commits named in the
table. Go's own documentation was read from the Go 1.27.4 toolchain
(`go help build`, `go help environment`, `go doc cmd/link`, `go doc net`,
the standard library's build constraints), which is what pkg.go.dev shows
for that release, and from go.dev on 2026-12-03. Measurements were made on
the same day with Go 1.27.4, building `GOOS=linux GOARCH=amd64` on darwin,
in `$TMPDIR`.

## What projects do

`0` means cgo off, `1` on; "release" means only the release build sets it;
blank means the flag is not passed, so Go's default applies.

| Project, commit                                                                                                                                                                                                                                     | `CGO_ENABLED`              | `-trimpath`                | `-s`          | `-w`                       | Version                            | `-buildvcs`           | `netgo`, `osusergo`   | `-buildmode=pie` |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------- | -------------------------- | ------------- | -------------------------- | ---------------------------------- | --------------------- | --------------------- | ---------------- |
| Kubernetes [`95543ec`](https://github.com/kubernetes/kubernetes/blob/95543ece9b16e17d866212c9079d7757fee5220e/hack/lib/golang.sh)                                                                                                                   | 0                          | yes, unless `DBG=1`        | yes           | yes                        | `-X` (`hack/lib/version.sh`)       |                       |                       |                  |
| Prometheus [`f4f7b0b`](https://github.com/prometheus/prometheus/blob/f4f7b0b9ce495c4ff266eb116d95c3be502ca307/.promu.yml), via promu [`e0e0d11`](https://github.com/prometheus/promu/blob/e0e0d1117784ed846fa6caefde509092a774bdd1/cmd/build.go)    | 0                          |                            |               |                            | `-X` (`prometheus/common/version`) |                       | `netgo`               |                  |
| etcd [`d53e2e0`](https://github.com/etcd-io/etcd/blob/d53e2e0eace8344730ebcbb71efebb744880f33c/scripts/build_lib.sh)                                                                                                                                | 0                          | yes                        | release       | release                    | `-X` (Git SHA)                     |                       |                       |                  |
| Caddy [`23ef0d1`](https://github.com/caddyserver/caddy/blob/23ef0d17ecbf79da414e48e2918886d4d1356d34/.goreleaser.yml)                                                                                                                               | 0                          | yes                        | yes           | yes                        | `debug.ReadBuildInfo`              |                       |                       |                  |
| Ory Hydra [`4174065`](https://github.com/ory/hydra/blob/4174065ffb052799890f7480f5360a877a67ffc1/.goreleaser.yml), via [ory/xgoreleaser `ecc1ed2`](https://github.com/ory/xgoreleaser/blob/ecc1ed281249e8579f5c7fb3dee762bdbd77340a/build.tmpl.yml) | 1; 0 for `static-nosqlite` |                            | yes           | yes                        | `-X` (`driver/config`)             | `false` (local image) |                       |                  |
| Zitadel [`f4e886f`](https://github.com/zitadel/zitadel/blob/f4e886ff92e703e4b4ea1a55ce64bb82b3e7be4b/apps/api/project.json)                                                                                                                         | 0                          |                            | yes           | yes                        | `-X` (`cmd/build`)                 |                       |                       |                  |
| Dex [`5bd1b03`](https://github.com/dexidp/dex/blob/5bd1b03ab2efb3ec20607df2b0541d7344ec86fe/Makefile)                                                                                                                                               | 1, `-extldflags -static`   |                            |               | yes                        | `-X main.version`                  |                       |                       |                  |
| Grafana [`c965817`](https://github.com/grafana/grafana/blob/c96581795c16332669ac4145ff7b1072e1dc2059/Makefile)                                                                                                                                      |                            | yes, unless `GO_BUILD_DEV` |               |                            | `-X main.version`                  | `false`               |                       |                  |
| Docker CLI [`beff989`](https://github.com/docker/cli/blob/beff9891633bad871292f4db217c4817d51458f8/scripts/build/.variables)                                                                                                                        | 1 on linux/amd64, arm64    |                            | if `GO_STRIP` | yes                        | `-X` (`cli/version`)               |                       | both, with static cgo | with cgo         |
| moby [`da8c0e4`](https://github.com/moby/moby/blob/da8c0e4b5d83ea1c801b9aa8dfcd419cb0142fbe/hack/make.sh)                                                                                                                                           | `-extldflags -static`      |                            |               | yes, unless `DOCKER_DEBUG` | `-X` (`dockerversion`)             |                       | both                  | dynamic only     |
| GoReleaser default [`9411188`](https://github.com/goreleaser/goreleaser/blob/9411188a16c5196d98b9a5b66278a4c76fa8ac8e/internal/builders/golang/build.go)                                                                                            | inherited                  | not by default             | yes           | yes                        | `-X main.version` and three more   |                       |                       |                  |

No project at these commits has a `default.pgo` file anywhere in its tree,
or passes `-pgo`, `GOAMD64` or `GOARM64`; moby reads `GOAMD64` only to name
the platform (`hack/make/.binary`).

Counted over the ten projects, GoReleaser aside:

- **`-X` version stamping: 9 of 10.** Caddy alone reads its version from
  `debug.ReadBuildInfo`.
- **`-w`: 8 of 10; `-s`: 5 of 10.** Prometheus and Grafana pass neither;
  Dex, Docker CLI and moby keep the symbol table and drop only DWARF.
- **Static, cgo off: 5 of 10** (Kubernetes, Prometheus, etcd, Caddy,
  Zitadel), plus Hydra's `static-nosqlite` build. Dex, Docker CLI and moby
  link cgo statically instead.
- **`-trimpath`: 4 of 10** (Kubernetes, etcd, Caddy, Grafana).
- **`-buildvcs=false`: 2 of 10** (Grafana, Hydra's local image).
- **`netgo`/`osusergo`: 3 of 10**, two of them (Docker CLI, moby) with cgo
  on, where the tags change the build.
- **`-buildmode=pie`: 2 of 10**, both with cgo, and moby's only for dynamic
  builds.
- **`-pgo`, `GOAMD64`, `GOARM64`: 0 of 10.**

Reasons the projects give, in their own comments:

- Kubernetes: "Not debugging - disable symbols and DWARF, trim embedded
  paths" (`hack/lib/golang.sh`, line 940).
- Grafana: "we do not add "-s -w" to the LDFLAGS because there is tooling
  that can leverage DWARF symbols and debug information to provide richer
  data capture, such as eBPF probes" (`Makefile`, line 25).
- Docker CLI: "Omit DWARF debug information to reduce binary size, but
  retain the symbol table for tools that inspect Go binaries"
  (`scripts/build/.variables`, line 91).
- etcd: `GO_LDFLAGS="-s -w"` for release binaries only
  (`scripts/build-binary.sh`, line 98); its build check needs symbols ("We
  need symbols to do this check", `scripts/build_lib.sh`, line 80).
- Hydra, on `-buildvcs=false` in its locally built image: without it, "Go
  stamps a pseudo-version built from whatever git state the builder happens
  to see ... `v2.0.0-<timestamp>-<sha>+dirty` -- a version that sorts below
  every release, so vulnerability scanners report advisories this build
  already contains the fix for"
  ([`.docker/Dockerfile-local-build`](https://github.com/ory/hydra/blob/4174065ffb052799890f7480f5360a877a67ffc1/.docker/Dockerfile-local-build)).
- GoReleaser's default `ldflags` are
  `-s -w -X main.version={{.Version}} -X main.commit={{.Commit}} -X main.date={{.Date}} -X main.builtBy=goreleaser`
  ([`internal/builders/golang/build.go`](https://github.com/goreleaser/goreleaser/blob/9411188a16c5196d98b9a5b66278a4c76fa8ac8e/internal/builders/golang/build.go),
  line 121, and
  [`builders/go.md`](https://github.com/goreleaser/goreleaser/blob/9411188a16c5196d98b9a5b66278a4c76fa8ac8e/www/content/customization/builds/builders/go.md)).
  `-trimpath` is not a default; its
  [reproducible builds post](https://github.com/goreleaser/goreleaser/blob/9411188a16c5196d98b9a5b66278a4c76fa8ac8e/www/content/blog/reproducible-builds.md)
  adds it "to avoid changes from one machine to another", and GoReleaser's
  own `.goreleaser.yaml` passes it with `CGO_ENABLED=0`.
- distroless's Go example builds with `CGO_ENABLED=0 go build -o
/go/bin/app` and no other flag
  ([`examples/go/Dockerfile`](https://github.com/GoogleContainerTools/distroless/blob/ea457bda12b1f2c454bc8801f3aecb8c05bde2f9/examples/go/Dockerfile)).

## What the flags do

### `-trimpath` and reproducible builds

- `-trimpath` "remove[s] all file system paths from the resulting
  executable. Instead of absolute file system paths, the recorded file names
  will begin either a module path@version (when using modules), or a plain
  import path" (`go help build`).
- "Go 1.21.0 is the first Go toolchain with perfectly reproducible builds";
  for a program, "Disabling `cgo` removes the host C toolchain as a relevant
  input, and `-trimpath` removes the current directory."
  [Perfectly Reproducible, Verified Go Toolchains](https://go.dev/blog/rebuild),
  Russ Cox, 2023-08-28, read 2026-12-03. The post does not discuss
  `-buildvcs`.
- Measured: two copies of pulsar's build context in different directories,
  built with `CGO_ENABLED=0 -trimpath`, gave the same SHA-256; without
  `-trimpath` they differed. A build in the repository without `-trimpath`
  contains the checkout's absolute path 1,184 times (`strings | grep -c`);
  with it, none.

### `-buildvcs` and `debug.ReadBuildInfo`

- `-buildvcs` takes `true`, `false` or `auto`; "By default ("auto"), version
  control information is stamped into a binary if the main package, the
  main module containing it, and the current directory are all in the same
  repository" (`go help build`).
- Since Go 1.24, "The `go build` command now sets the main module's version
  in the compiled binary based on the version control system tag and/or
  commit. A `+dirty` suffix will be appended if there are uncommitted
  changes. Use the `-buildvcs=false` flag to omit version control
  information from the binary."
  [Go 1.24 Release Notes](https://go.dev/doc/go1.24), read 2026-12-03.
- Measured with `go version -m`, which prints what `debug.ReadBuildInfo`
  returns:
  - In the repository, default `auto`: `mod github.com/palebluedot4/pulsar
v0.0.0-20261127065823-9fe0e98ecf3e+dirty`, a pseudo-version since pulsar
    has no tags, and `vcs=git`, `vcs.revision`, `vcs.time` and
    `vcs.modified=true`.
  - In the repository with `-buildvcs=false`, and in a copy of the Docker
    build context (no `.git`): `mod github.com/palebluedot4/pulsar (devel)`
    and no `vcs` settings.
- So pulsar's image already carries no VCS stamp and no pseudo-version, the
  outcome Hydra and Grafana get by passing `-buildvcs=false`, because
  `.dockerignore` admits no `.git`.

### `-ldflags="-s -w"`

- `-s`: "Omit the symbol table and debug information. Implies the -w flag,
  which can be negated with -w=0." `-w`: "Omit the DWARF symbol table."
  (`go doc cmd/link`, Go 1.27.4;
  [pkg.go.dev/cmd/link](https://pkg.go.dev/cmd/link)). `-s -w` is therefore
  the same as `-s`, which the measurement below confirms.
- Size, measured on pulsar (`linux/amd64`, `CGO_ENABLED=0 -trimpath`):

  | `-ldflags` | Bytes      | Change |
  | ---------- | ---------- | -----: |
  | none       | 22,204,185 |        |
  | `-w`       | 16,959,983 |   -24% |
  | `-s`       | 15,319,200 |   -31% |
  | `-s -w`    | 15,319,200 |   -31% |

- **Stack traces and panics keep function names and lines.** A stripped
  binary that panics prints `main.boom(...)` and
  `example.com/panicprobe/main.go:3`, since the runtime reads its own
  function table, not the symbol table (measured, darwin/arm64).
- **Build information survives.** `go version -m` on the `-s -w` binary
  prints the same modules and `vcs` settings.
- **govulncheck's binary mode loses precision.** "Govulncheck uses the
  binary's symbol information to find mentions of vulnerable functions",
  and "For binaries where the symbol information cannot be extracted,
  govulncheck reports vulnerabilities for all modules on which the binary
  depends."
  [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck),
  v1.10.0, read 2026-12-03. Its source returns module information only when
  a binary "is stripped"
  (`internal/buildinfo/additions_scan.go`, `golang.org/x/vuln@v1.10.0`).
  Measured on a probe that imports `golang.org/x/text@v0.3.5` but calls no
  vulnerable function: unstripped and `-w` binaries, "Your code is affected
  by 0 vulnerabilities"; the `-s -w` binary, GO-2026-6629, a `precis`
  panic the probe never reaches, reported with "Vulnerable symbols found".
  pulsar's `make vulncheck` scans
  source, not a binary, so this matters only to a scanner run on the image.
- **Debuggers need DWARF.** "Pass the '-w' flag to the linker to omit the
  debug information" is given as an option, and "Delve is a better
  alternative to GDB when debugging Go programs built with the standard
  toolchain."
  [Debugging Go Code with GDB](https://go.dev/doc/gdb), read 2026-12-03.
  Grafana keeps DWARF for eBPF probes, as quoted above.
- No Go documentation read here recommends `-s` or `-w` for release builds;
  `docs/research/containers.md` found the same.

### `-X` against `debug.ReadBuildInfo`

- `-X importpath.name=value` sets "the value of the string variable in
  importpath named name", effective only if it is "declared in the source
  code either uninitialized or initialized to a constant string expression"
  (`go doc cmd/link`).
- Nine of ten projects stamp with `-X`, from Git in a build script; they
  also stamp commit and date, which a tag alone would not give. Caddy's
  `Version()` reads `debug.ReadBuildInfo` and finds its own module among the
  dependencies, because its release builds `cmd/caddy/main.go` from a
  wrapper module that requires `caddy/v2@TAG`; its comment says that once
  Go issues 29228 and 50603 are fixed, "we should just be able to use
  bi.Main"
  ([`caddy.go`](https://github.com/caddyserver/caddy/blob/23ef0d17ecbf79da414e48e2918886d4d1356d34/caddy.go),
  lines 990-1007). Go 1.24's stamping is that fix for builds from a tagged
  checkout; Hydra's comment above is the case it handles badly, a checkout
  without its tags.

### `-tags netgo,osusergo` with `CGO_ENABLED=0`

- "The netgo build tag disables entirely the use of the native (CGO)
  resolver" (`go doc net`, Name Resolution), and for `os/user`, "This can
  be overridden by using osusergo build tag, which enforces the pure Go
  implementation" ([os/user](https://pkg.go.dev/os/user), read 2026-12-03).
- With cgo off they change nothing on Linux: the pure Go files are selected
  by `(netgo && unix) || (unix && !cgo && !darwin)` (`net/cgo_stub.go`) and
  `(!cgo && !darwin) || osusergo` (`os/user/lookup_unix.go`), Go 1.27.4.
  Measured: pulsar built with `-tags netgo,osusergo` is 16 bytes larger,
  the length of the recorded `-tags` setting. Docker CLI and moby pass them
  because they link cgo statically: "compiling statically with CGO enabled
  requires osusergo and netgo to be set" (Docker CLI `.variables`,
  line 119).

### `-pgo`, `GOAMD64`, `GOARM64`, `-buildmode=pie`

- `-pgo` "defaults to `-pgo=auto`", which uses a `default.pgo` in the main
  package's directory; PGO "improves performance by around 2-14%", and
  "Your production environment is the best source of representative
  profiles". [Profile-guided optimization](https://go.dev/doc/pgo), read
  2026-12-03. pulsar has no production, and none of the ten projects
  commits a profile.
- `GOAMD64` defaults to `v1` and `GOARM64` to `v8.0` (`go help
environment`); none of the projects raises them, and a raised level fails
  on older CPUs.
- `-buildmode=pie` builds "position independent executables"
  (`go help buildmode`). Linux binaries are not PIE by default
  (`internal/platform.DefaultPIE` returns true only for android, ios,
  windows and darwin). The two projects that pass it do so with cgo; no
  source read here recommends it for a `CGO_ENABLED=0` binary.

## A version and a name in the binary

- **Binary name.** "When compiling a single main package, build writes the
  resulting executable to an output file named after the last
  non-major-version component of the package import path" (`go help
build`). Every project names its binary after its command (`kube-apiserver`,
  `prometheus`, `etcd`, `caddy`, `hydra`, `zitadel`, `dex`, `grafana`,
  `docker`, `dockerd`); pulsar's `-o /pulsar` is the name Go would choose.
- **A version command or flag** is common in these projects: Kubernetes'
  `--version` (`component-base/version/verflag`), Prometheus's `--version`
  (`a.Version(version.Print(appName))`, `cmd/prometheus/main.go`,
  line 444), Caddy's `caddy version` (`cmd/commands.go`, line 212), Dex's
  `dex version` (`cmd/dex/version.go`), Hydra's `cmd/servercmd/version.go`.
- **Version at startup and in metrics.** Prometheus logs "Starting
  Prometheus Server" with `version.Info()` (line 972) and registers a build
  information collector (line 156); Dex logs "Version info" with
  `dex_version` and exports a metric labeled by version
  (`cmd/dex/serve.go`).
- **User-Agent.** Kubernetes' client sends one built from the program name,
  version, platform and commit (`DefaultKubernetesUserAgent`,
  `staging/src/k8s.io/client-go/rest/config.go`, line 550). pulsar makes no
  outgoing HTTP request (no `http.Client` in `cmd/` or `internal/`), so it
  has no User-Agent to set.
- **Where it comes from.** Released projects stamp the version their release
  process computes from a Git tag. pulsar had no tags then, has no releases,
  and its image is built without `.git`, so every source would report
  `(devel)` or an empty string. The one place a version would serve an
  operator is
  `pulsar keys rotate`'s rule to "Run it only once every replica runs a
  release that has it" (`cmd/pulsar/main.go`); pulsar is never deployed with
  replicas of different releases.

## What pulsar takes from this

The first reading of this survey, on 2026-12-03, changed nothing: pulsar
had no tags and no need that stripping or a version met. The maintainer
asked for the practice most of these projects share instead, and decided
on 2026-12-04 to take it, with pulsar's first tag `v0.1.0`: under Semantic
Versioning, 1.0.0 is for software "being used in production" or with "a
stable API on which users have come to depend"
([semver.org FAQ](https://semver.org/#faq)), and pulsar is neither.

### `Dockerfile`

The build line is now
`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /pulsar ./cmd/pulsar`:

- `CGO_ENABLED=0`: what five of the ten projects and distroless's Go
  example do, what the `static` base image needs, and the input the Go
  reproducibility post says to remove.
- `-trimpath`: the authority supports it (go.dev/blog/rebuild), and it is
  what makes pulsar's binary independent of the build directory, measured
  above.
- `-s -w`: GoReleaser's default, and what five of the ten projects pass
  (eight drop DWARF). It makes the binary 31% smaller, measured above.
  `-s` alone has the same effect; both are written, as GoReleaser does.
  What it costs is symbol-level precision in a binary scan, which pulsar
  does not run: `make vulncheck` scans source.
- `-X main.version`: what nine of the ten projects do, from Git in their
  build. `make conformance` and `make examples` pass
  `git describe --tags --always --dirty` as the build argument `VERSION`,
  since the build context has no `.git` for Go 1.24's stamping to read.
  pulsar logs the version when it starts listening and prints it with
  `pulsar version`, as Caddy and Dex have a `version` command. A version
  is a string here, never compared, so Hydra's pseudo-version that sorts
  below every release does not arise.
- No `-buildvcs=false`: the build context has no `.git`, so `auto` already
  stamps nothing, as measured; the flag would guard against `.git` entering
  a context that `.dockerignore` limits to four paths.

### Makefile

`build` is unchanged: it is a compile check over every package; it writes
no binary, so no linker or path flag affects what it proves.

### Considered and not taken

- **`-ldflags=-w` alone.** Keeps the symbols and drops DWARF, Docker CLI's
  compromise; three of the ten projects, against five that pass `-s`.
- **`debug.ReadBuildInfo` in place of `-X`.** Caddy's way, and Go 1.24
  stamps a tagged checkout without a build script; but pulsar's image is
  built without `.git`, where it reports `(devel)`.
- **Commit and date beside the version.** `git describe` already names
  the commit when the build is not at a tag, and one string is what
  `pulsar version` has to print.
- **`-tags netgo,osusergo`.** No effect with `CGO_ENABLED=0` on Linux,
  measured above.
- **`-pgo`.** Needs a production CPU profile; pulsar has no production.
- **`GOAMD64`, `GOARM64`, `-buildmode=pie`.** No project in the survey
  raises the levels, and PIE appears only in cgo builds.
- **Google's Go style guides.** They govern source. The whole of the
  [Best Practices](https://github.com/google/styleguide/blob/gh-pages/go/best-practices.md)
  page, searched on 2026-12-23 for `go build`, `-ldflags`, `-trimpath`,
  `-buildvcs`, `-s -w` and "strip", mentions none of them.

## What Go 1.28 would change

From the [draft release notes](https://go.dev/doc/go1.28), read 2026-12-23;
the release is expected in February 2027 and 1.28rc1 is out. Nothing in them
changes a flag pulsar passes.

- `GORESTRICTEDBUILD=1` runs `go build` and its relatives in "a restricted
  mode that prevents direct invocation of external VCS and C toolchain
  binaries"; it forces `CGO_ENABLED=0` and sets `-buildvcs=false`. It is for
  "building or inspecting untrusted Go modules", and the notes say it "is not
  a sandbox".
- `GOAMD64=local` selects the building machine's highest level, so it is not
  for an image that runs elsewhere.
- Builds are "typically about 20% faster", with "roughly 20% smaller" object
  files.

## Rechecked 2026-12-23

Changed:

- Google's Best Practices page: UNVERIFIED past its first 100,000 characters
  -> read whole, no build flag mentioned.
- New: what the Go 1.28 draft notes change for builds.

Confirmed unchanged: the quotations from `go help build` and
`go doc cmd/link` on `-trimpath`, `-buildvcs`, `-s`, `-w` and `-X`, against Go
1.27.5, now the current release; and the build files the table links to.
Of those and GoReleaser's, promu's, xgoreleaser's and distroless's, only
Grafana's `Makefile` has a commit since 2026-12-03, and it still passes
`-trimpath`, `-buildvcs=false` and `-X main.version` and keeps its comment on
`-s -w`.

Not rechecked: the version commands and metrics under "A version and a name
in the binary", and the measurements, which are of 2026-12-03 with Go 1.27.4
and were not rerun.
