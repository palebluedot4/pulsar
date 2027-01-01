---
checked: 2026-12-23
look_by: 2027-07-01
decides:
  - Dockerfile
  - conformance/runner/Dockerfile
  - conformance/compose.yaml
  - examples/compose.yaml
---

# Container files: the Dockerfiles and the Compose stacks

Surveyed 2026-12-03; rechecked 2026-12-23. It asks whether pulsar's container
files follow what Docker, the Compose Specification, the Go project and
distroless recommend: `Dockerfile`, `.dockerignore`,
`conformance/runner/Dockerfile`, `conformance/compose.yaml` and
`examples/compose.yaml`. Their purpose bounds the answer: two test stacks,
run by `make conformance` and `make examples` on a developer's machine and in
CI, and an image that is never published. Pinning by tag and digest is
settled, and how pins are bumped is in
[dependency-updates.md](dependency-updates.md).

The answer: they do. One change was made, on 2026-12-04: the `Dockerfile`
mounts Go's build and module caches. The rest stayed as it was, and nothing
in the recheck argued against it.

Read for it, all again on 2026-12-23: Docker's documentation at
docs.docker.com, the Compose Specification at commit `2109aa2` (2026-12-14),
the distroless repository at commit `6e0856f` (2026-12-19), the golang image's
documentation at commit `1003688` (2026-12-22) and its Dockerfile at
`a7395c6`, Go's command documentation on pkg.go.dev, and hadolint v2.17.0 and
BuildKit v0.35.2 for what their checks match. The sandbox does not reach the
Docker daemon, so `docker build --check` was not run.

## `Dockerfile`

Two stages: a Debian golang image builds, and the binary alone goes on
`gcr.io/distroless/static-debian13:nonroot`, run by an exec-form `ENTRYPOINT`.

- **Cache mounts.** Docker's cache guide gives, for Go:
  `RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build ...`
  ([Optimize cache usage in builds](https://docs.docker.com/build/cache/optimize/)).
  A cache mount outlives the layer: when any file under `cmd/` or `internal/`
  changes, the `go build` layer is invalidated and, without a mount, compiles
  pulsar and every dependency from nothing. With the build cache mounted, a
  rebuild on the same machine compiles only what changed; with the module
  cache, a change to `go.mod` downloads only the modules not already cached.
  The golang image sets no `GOCACHE` and runs as root, so
  `/root/.cache/go-build` is Go's default there
  ([Dockerfile](https://github.com/docker-library/golang/blob/a7395c6849d5c2c1f2debcab49afee90fdaad822/1.27/trixie/Dockerfile)).
  In CI the mounts start empty: "each GitHub-hosted runner is a new virtual
  machine"
  ([GitHub-hosted runners](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners)),
  and "BuildKit doesn't preserve cache mounts in the GitHub Actions cache by
  default"
  ([Cache management with GitHub Actions](https://docs.docker.com/build/ci/github-actions/cache/)).
  From an empty cache, the `go build` step took 20.3 and 21.5 seconds in the
  two CI jobs of
  [the run of 2026-12-04](https://github.com/palebluedot4/pulsar/actions/runs/47243651166);
  how much a rebuild saves was not measured: **UNVERIFIED**.
- **Modules first.** The golang image's documented pattern copies `go.mod` and
  `go.sum` and runs `go mod download` before the source, so that dependencies
  are downloaded again only when they change
  ([golang `content.md`](https://github.com/docker-library/docs/blob/10036889f039c7f58e510790e7ce614cc533f160/golang/content.md)).
- **Debian, not Alpine.** The Alpine variant "is highly experimental, and
  _not_ officially supported by the Go project"
  ([`variant-alpine.md`](https://github.com/docker-library/docs/blob/10036889f039c7f58e510790e7ce614cc533f160/golang/variant-alpine.md)).
- **`CGO_ENABLED=0`.** "The cgo tool is enabled by default for native builds
  on systems where it is expected to work" ([cgo](https://pkg.go.dev/cmd/cgo)).
  The golang trixie image installs `gcc`, so without `CGO_ENABLED=0` the build
  could link against libc, which the `static` image lacks. The other build
  flags and the version stamp are in [go-build.md](go-build.md).
- **distroless `static`.** "Statically compiled applications (Go) that do not
  require libc can use the `gcr.io/distroless/static` image", which holds CA
  certificates, a `/etc/passwd`, `/tmp` and tzdata
  ([base/README.md](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/base/README.md)).
  distroless's own Go example builds with `CGO_ENABLED=0` onto
  `static-debian13`
  ([examples/go/Dockerfile](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/examples/go/Dockerfile)).
  Its README recommends naming the Debian release, since an unsuffixed name
  will move to the next one
  ([README.md](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/README.md)).
  It supports `static` on Debian 13 until a year after Debian 14's release
  ([SUPPORT_POLICY.md](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/SUPPORT_POLICY.md)).
- **Not root.** "If a service can run without privileges, use `USER` to change
  to a non-root user"
  ([Building best practices](https://docs.docker.com/build/building/best-practices/)).
  The `nonroot` tag does that without a `USER` line, as UID 65532
  ([common/variables.bzl](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/common/variables.bzl)).

`.dockerignore` is an allowlist of the module's four paths, which is what the
file is for: "avoid sending unwanted files and directories to the builder"
([Build context](https://docs.docker.com/build/concepts/context/)).

## `conformance/runner/Dockerfile`

It fetches the suite's scripts with `ADD --checksum`. "The `ADD` instruction
is best for when you need to download a remote artifact as part of your
build", with "built-in support for checksum validation" (Building best
practices).

hadolint 2.15.1 reports DL3020, "Use `COPY` instead of `ADD` for files and
folders", on each of the three `ADD` lines, and nothing else in either
Dockerfile. It is a false positive: the rule accepts a source that starts with
`https://`
([DL3020.hs at v2.17.0](https://github.com/hadolint/hadolint/blob/v2.17.0/src/Hadolint/Rule/DL3020.hs)),
and these start with `${SUITE_SCRIPTS}`, an `ARG` hadolint does not expand. If
hadolint became a gate, writing each URL in full would satisfy it.

## The Compose files

- **`name`, and no `version`.** The top-level `version` "is only informative
  you'll receive a warning message that it is obsolete if used"
  ([Compose Specification `spec.md`](https://github.com/compose-spec/compose-spec/blob/2109aa20513b6aa60c40c994b7b1496911734187/spec.md)).
- **`depends_on`.** "With short syntax, Compose does not wait for dependency
  services to be "healthy"";
  [`condition: service_healthy`](https://docs.docker.com/reference/compose-file/workload-spec/)
  waits for the dependency's `healthcheck`. pulsar waits so for PostgreSQL. The
  clients, `runner/run.sh` and the examples' `waitReady`, poll pulsar's
  `/readyz` before they start.
- **`PULSAR_SECRET` in the environment.** Docker suggests
  [Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/) for
  sensitive values, since environment variables "can also be printed in logs"
  ([Environment variables best practices](https://docs.docker.com/compose/how-tos/environment-variables/best-practices/)).
  pulsar reads the secret only from its environment, so a secret file would
  need a code change. In these stacks the value is random per run, never
  committed, and removed with the stack.
- **Ports.** "Publishing container ports is insecure by default" because
  Docker publishes "to all host addresses"; with `127.0.0.1`, "only the Docker
  host can access the published container port"
  ([Port publishing](https://docs.docker.com/engine/network/port-publishing/)).
  The examples stack binds `127.0.0.1:9080`; the conformance stack publishes
  nothing.
- **MongoDB 6.0** reached its end of life on 2025-07-31
  ([MongoDB lifecycle schedules](https://www.mongodb.com/legal/support-policy/lifecycles)).
  The conformance suite's own `docker-compose-prebuilt.yml` still names
  `mongo:6.0.13` at v5.3.6. pulsar runs 6.0.28, the newest 6.0 image on
  2026-12-29; here it holds one run's test data on a network that publishes no
  port.

## What Go projects do

The main Dockerfiles of fourteen Go projects, read on their default branches
on 2026-12-23: Dex, etcd, Prometheus (`Dockerfile.distroless`), kustomize, Ory
Hydra (`.docker/Dockerfile-distroless-static`), Caddy, cosign, Loki, Traefik,
golangci-lint (`build/buildx.Dockerfile`), CloudNativePG, Argo CD,
cert-manager and OPA.

- Six use a distroless base: Dex (as one of two), etcd, Prometheus, Hydra,
  Loki and CloudNativePG. Dex, etcd, CloudNativePG and Argo CD pin images by
  digest; Dex pins the same `static-debian13:nonroot` digest as pulsar.
- Two have a `# syntax` directive (Traefik and golangci-lint). None has a
  `HEALTHCHECK`, `check=error=true` or a cache mount; several only copy in a
  binary built outside Docker, so the last says little.
- GitHub code search finds hadolint in one of the thirteen repositories
  searched for it (Hydra, in a scan workflow that fails on errors only), and
  [dockerfmt](https://github.com/reteps/dockerfmt/releases/tag/v1.0.0) in none
  of the nine searched for that.

## Considered and not taken

- **A `# syntax=docker/dockerfile:1` directive.** "Most users will want to set
  this parser directive to `docker/dockerfile:1`", for newer syntax without
  upgrading the engine
  ([Dockerfile reference](https://docs.docker.com/reference/dockerfile/)). The
  builder's own frontend already parses every instruction both files use, the
  cache mounts included. `:1` would be the only image the build pulls by a
  floating tag, and a pinned one would be one more image to bump for no
  feature pulsar uses.
- **`# check=error=true`.** Docker runs its
  [build checks](https://docs.docker.com/build/checks/), as warnings, on every
  build, and `docker compose build` prints them; none fired in the CI run of
  2026-12-04. Failing on them would let a newer builder's new rule fail CI,
  and Docker recommends pinning the syntax with it, which the previous item
  declines.
- **Cross-compilation, `--link`, heredocs, bind mounts in place of `COPY`.**
  Each answers a need the builds do not have: images for another platform,
  `--cache-from`, multi-line `RUN`s, and build files left in a final image
  (only the runner's `requirements.txt`).
- **`-a`, `-installsuffix`.** From Docker's Hardened Images
  [example for Go](https://docs.docker.com/dhi/migration/examples/go/); the Go
  documentation recommends neither, and `-a` would defeat the build cache.
- **A Dockerfile linter or formatter in the gate.** hadolint would report
  three false positives, and few of the projects read run one.
- **SBOM and provenance attestations**
  ([Build attestations](https://docs.docker.com/build/metadata/attestations/)).
  For images someone pulls and must trust; pulsar's are never pushed.
- **Verifying distroless images with `cosign verify`** before building, which
  distroless recommends (its README). cosign is not among the tools
  `make setup` installs.
- **A `HEALTHCHECK` or Compose `healthcheck` on pulsar.** The image has no
  shell and no HTTP client to probe with, both clients already wait on
  `/readyz`, and none of the Go projects' Dockerfiles read has one.
- **`init`, `read_only`, `cap_drop`, `no-new-privileges`.** The
  [Compose reference](https://docs.docker.com/reference/compose-file/container-spec/)
  defines them without recommending them. pulsar handles SIGTERM itself and
  starts no child processes.
- **`develop` and profiles.** They serve development and optional services;
  every service in both stacks runs on every run.

## What would change this

Publishing the image; what that would need is in [releases.md](releases.md). A
feature that needs a newer Dockerfile syntax than the builder's own would bring
the `# syntax` directive.
