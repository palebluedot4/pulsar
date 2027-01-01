---
checked: 2026-12-23
look_by: 2027-07-01
decides:
  - Dockerfile
  - cmd/pulsar/main.go
watches: go
---

# Go build flags: what projects ship with, and what pulsar needs

Surveyed 2026-12-03; rechecked 2026-12-23. It asks how well-known Go projects
build their release binaries and images, which `go build` flags the Go
documentation recommends, and whether pulsar's two builds should change: the
`Dockerfile`'s, in a build context without `.git`, and the Makefile's `build`
target, `go build ./...`. The image is built by `make conformance` and
`make examples` and never pushed; pulsar is never released as a binary.

The answer, decided by the maintainer on 2026-12-04, is the practice most of
these projects share. The build line is
`CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /pulsar ./cmd/pulsar`,
where `VERSION` is `git describe --tags --always --dirty`; pulsar logs the
version when it starts listening and prints it with `pulsar version`. Since
January 2027 the Makefile's `build` writes the binary to `dist/`, and a binary that is not
stamped reports the version in `debug.ReadBuildInfo`.

It came with pulsar's first tag, `v0.1.0`. Under Semantic Versioning, 1.0.0 is
for software "being used in production" or with "a stable API on which users
have come to depend" ([semver.org FAQ](https://semver.org/#faq)), and pulsar
is neither.

Every project's build configuration was read at the head of its default
branch on 2026-12-03, at the commits in the table. Go's documentation was read
from the Go 1.27.4 toolchain and from go.dev on that day, and its quotations
found unchanged in Go 1.27.5 on 2026-12-23. Measurements were made on
2026-12-03 with Go 1.27.4, building `GOOS=linux GOARCH=amd64` on darwin, and
were not rerun. Base images, cache mounts, `-a` and `-installsuffix` are in
[containers.md](containers.md).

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
- GoReleaser's `-trimpath` is not a default; its
  [reproducible builds post](https://github.com/goreleaser/goreleaser/blob/9411188a16c5196d98b9a5b66278a4c76fa8ac8e/www/content/blog/reproducible-builds.md)
  adds it "to avoid changes from one machine to another".
- distroless's Go example builds with `CGO_ENABLED=0` and no other flag
  ([`examples/go/Dockerfile`](https://github.com/GoogleContainerTools/distroless/blob/ea457bda12b1f2c454bc8801f3aecb8c05bde2f9/examples/go/Dockerfile)).

## Why each flag

### `CGO_ENABLED=0`

Five of the ten projects and distroless's Go example set it, the `static` base
image needs it, and it is the input the Go reproducibility post, below, says
to remove.

### `-trimpath`

- It "remove[s] all file system paths from the resulting executable"
  (`go help build`).
- "Go 1.21.0 is the first Go toolchain with perfectly reproducible builds";
  for a program, "Disabling `cgo` removes the host C toolchain as a relevant
  input, and `-trimpath` removes the current directory."
  [Perfectly Reproducible, Verified Go Toolchains](https://go.dev/blog/rebuild),
  Russ Cox, 2023-08-28.
- Measured: two copies of pulsar's build context in different directories,
  built with `CGO_ENABLED=0 -trimpath`, gave the same SHA-256; without
  `-trimpath` they differed.

### `-ldflags="-s -w"`

- `-s`: "Omit the symbol table and debug information. Implies the -w flag,
  which can be negated with -w=0." `-w`: "Omit the DWARF symbol table."
  (`go doc cmd/link`; [pkg.go.dev/cmd/link](https://pkg.go.dev/cmd/link)). So
  `-s` alone has the same effect; both are written, as GoReleaser does by
  default. No Go documentation read here recommends either for release builds.
- Size, measured on pulsar (`linux/amd64`, `CGO_ENABLED=0 -trimpath`):

  | `-ldflags` | Bytes      | Change |
  | ---------- | ---------- | -----: |
  | none       | 22,204,185 |        |
  | `-w`       | 16,959,983 |   -24% |
  | `-s`       | 15,319,200 |   -31% |
  | `-s -w`    | 15,319,200 |   -31% |

- **Stack traces and panics keep function names and lines**, since the runtime
  reads its own function table, not the symbol table (measured,
  darwin/arm64). Build information survives too.
- **What it costs is precision in a binary scan.** "For binaries where the
  symbol information cannot be extracted, govulncheck reports vulnerabilities
  for all modules on which the binary depends."
  ([govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck),
  v1.10.0). Measured on a probe that calls no vulnerable function: the
  unstripped and `-w` binaries reported none, the `-s -w` binary one.
  `make govulncheck` scans source, not a binary, so this matters only to a
  scanner run on the image.
- **Debuggers need DWARF** ([Debugging Go Code with GDB](https://go.dev/doc/gdb)),
  and Grafana keeps it for eBPF probes, as quoted above.

### `-X main.version`

- `-X importpath.name=value` sets "the value of the string variable in
  importpath named name" (`go doc cmd/link`). Nine of the ten projects stamp
  this way, from Git in a build script.
- Since Go 1.24, "The `go build` command now sets the main module's version in
  the compiled binary based on the version control system tag and/or commit"
  ([Go 1.24 Release Notes](https://go.dev/doc/go1.24)). That needs the
  repository: in a copy of the Docker build context, which has no `.git`,
  `go version -m` showed `(devel)` and no `vcs` settings (measured). Hence
  `-X`, with `VERSION` passed as a build argument.
- A version is a string here, never compared, so Hydra's pseudo-version that
  sorts below every release does not arise.
- Showing it is common: Kubernetes' and Prometheus's `--version`, Caddy's
  `caddy version` and Dex's `dex version`; Prometheus and Dex also log it at
  startup.

## Considered and not taken

- **`-ldflags=-w` alone.** Keeps the symbols and drops DWARF, Docker CLI's
  compromise; three of the ten projects, against five that pass `-s`.
- **`debug.ReadBuildInfo` in place of `-X` in the image.** Caddy's way, but the
  image is built without `.git`, where it reports `(devel)`.
- **Commit and date beside the version.** `git describe` already names the
  commit when the build is not at a tag, and one string is what
  `pulsar version` has to print.
- **`-buildvcs=false`.** Without `.git` in the build context, the default,
  `auto`, already stamps nothing. The flag would guard against `.git` entering
  a context that `.dockerignore` limits to four paths.
- **`-tags netgo,osusergo`.** With cgo off the pure Go files are already
  selected on Linux: pulsar built with the tags was 16 bytes larger, the
  length of the recorded setting (measured). Docker CLI and moby pass them
  because they link cgo statically.
- **`-pgo`.** "Your production environment is the best source of
  representative profiles"
  ([Profile-guided optimization](https://go.dev/doc/pgo)); pulsar has no
  production, and none of the ten projects commits a profile.
- **`GOAMD64`, `GOARM64`, `-buildmode=pie`.** No project raises the levels,
  and a raised one fails on older CPUs; PIE appears only in cgo builds.
- **Google's Go style guides.** They govern source: the whole of the
  [Best Practices](https://github.com/google/styleguide/blob/gh-pages/go/best-practices.md)
  page, searched for these flags on 2026-12-23, mentions none of them.

## What would change this

- A scanner run on the image, or a debugger or eBPF probe attached to it,
  would be the reason to drop `-s`, or `-s` and `-w`.
- A production CPU profile would be the reason for `-pgo`.
- `.git` in the build context would reopen `debug.ReadBuildInfo` for the image.
- Go 1.28 would not: nothing in its
  [draft release notes](https://go.dev/doc/go1.28), read 2026-12-23, changes a
  flag pulsar passes.
