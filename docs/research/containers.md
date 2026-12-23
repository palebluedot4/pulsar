# Container files: the Dockerfiles and the Compose stacks

Surveyed 2026-12-03, rechecked 2026-12-23. It asks whether pulsar's
container files follow what Docker, the Compose Specification, the Go
project and distroless recommend today, and what, if anything, should
change. The files are `Dockerfile`, `.dockerignore`,
`conformance/runner/Dockerfile`, `conformance/compose.yaml` and
`examples/compose.yaml`, the only container files `git ls-files` lists, read
as `make conformance`, `make examples`, `make dockerfile-check` and the CI
jobs of the first two use them. Their purpose bounds the answer: two test
stacks, run by those targets on a developer's machine and in CI, and an
image that is never published. Pinning by tag and digest, and bumping by
hand, are settled (`docs/harness.md`, Versions) and not reopened here.

Sources are Docker's documentation at docs.docker.com, the Compose
Specification at commit `2109aa2` (2026-12-14), the distroless repository at
commit `6e0856f` (2026-12-19), the golang image's documentation in
`docker-library/docs` at commit `1003688` (2026-12-22) and its Dockerfile in
`docker-library/golang` at `a7395c6`, Go's command documentation on
pkg.go.dev, and hadolint v2.17.0 and BuildKit v0.35.2, the latest releases,
for what their checks match. Every page was read again on 2026-12-23.

On the machine this was surveyed on, the Docker client is 29.9.3, Compose
v5.7.1 and Buildx v0.38.1; inside the sandbox none of them reaches the
Docker daemon, so `docker build --check` could not run.
`docker compose config --quiet`, which needs no daemon, accepts both Compose
files. hadolint 2.15.1, the version installed, was run on both Dockerfiles,
on both dates.

## What pulsar has today

- `Dockerfile`: two stages. `golang:1.27.5-trixie` copies `go.mod` and
  `go.sum`, runs `go mod download`, copies `cmd/` and `internal/`, and runs
  `CGO_ENABLED=0 go build -trimpath` with `-ldflags`
  ([go-build.md](go-build.md)), both `RUN`s with Go's caches mounted; the
  final stage is `gcr.io/distroless/static-debian13:nonroot` with the binary
  and an exec-form `ENTRYPOINT`. No `# syntax` directive.
- `.dockerignore`: an allowlist, `*` then `!go.mod`, `!go.sum`, `!cmd/`,
  `!internal/`.
- `conformance/runner/Dockerfile`: `python:3.13.18-slim-trixie`,
  `pip install --no-cache-dir --require-hashes --only-binary :all:`, three
  suite scripts fetched with `ADD --checksum=sha256:...` from a commit URL,
  and `COPY --chmod=755` of `run.sh`, which `ENTRYPOINT` runs in exec form.
- Both Compose files: a top-level `name`, no `version`, PostgreSQL with a
  `pg_isready` health check over TCP, and pulsar depending on it with
  `condition: service_healthy`. Configuration files are mounted `:ro`.
  `PULSAR_SECRET` is generated per run by the Makefile and passed as an
  environment variable. The conformance stack publishes no port; the
  examples stack publishes pulsar on `127.0.0.1:9080` alone. Both clients,
  `runner/run.sh` and the examples' `waitReady`, poll pulsar's `/readyz`
  before they start.

## The pinned images on 2026-12-23

Read from the registries and, for the suite, its repository's tags:

| Image                                         | Pinned digest still the tag's? | Newer release                                            |
| --------------------------------------------- | ------------------------------ | -------------------------------------------------------- |
| `golang:1.27.4-trixie`                        | Yes                            | `1.27.5-trixie`; `1.28rc1-trixie` is a release candidate |
| `gcr.io/distroless/static-debian13:nonroot`   | Yes                            | None                                                     |
| `python:3.13.18-slim-trixie`                  | No; rebuilt 2026-12-19         | None in 3.13; `3.14.11` in 3.14                          |
| `postgres:17.12`                              | No; rebuilt 2026-12-22         | None in 17; `18.7` in 18                                 |
| `mongo:6.0.13`                                | Yes                            | `6.0.28`; the suite's own Compose file has `6.0.13`      |
| `conformance-suite:release-v5.3.5`, and nginx | Not compared                   | `release-v5.3.6`                                         |

#121 has since moved Go to 1.27.5, PostgreSQL to 18.7 and Python to its
rebuilt image. The conformance suite, and the MongoDB it names, wait for
#131.

- **Go 1.27.5** (released 2026-12-08) "includes security fixes to the
  encoding/json, encoding/json/v2, mime, mime/multipart, and net/http
  packages" ([Release history](https://go.dev/doc/devel/release), read
  2026-12-23). The golang tag and `go.mod` move together
  (`make dockerfile-check`).
- **Conformance suite v5.3.6** (2026-12-22): "This release includes a
  security fix. If you run your own instance of the conformance suite, we
  recommend updating to v5.3.6."
  ([release notes](https://gitlab.com/openid/conformance-suite/-/releases/release-v5.3.6),
  read 2026-12-23). The three runner scripts are byte for byte those of
  v5.3.5, so their checksums stay and only the commit in `SUITE_SCRIPTS`
  (`20a8e959e9502c3a48a04c895b06f17afcf9c02e`) and the two images move. Its
  [!2440](https://gitlab.com/openid/conformance-suite/-/merge_requests/2440)
  stops failing an ID Token that omits a voluntarily requested `acr`;
  pulsar never returns `acr`, so whether an accepted result changes needs a
  run. Its
  `docker-compose-prebuilt.yml` still names `mongo:6.0.13`, although MongoDB
  6.0 reached its end of life on 2025-07-31
  ([MongoDB lifecycle schedules](https://www.mongodb.com/legal/support-policy/lifecycles),
  read 2026-12-23); here it holds one run's test data on a network that
  publishes no port.
- **distroless** still publishes Debian 13 images only, and supports
  `static` on Debian 13 until a year after Debian 14's release
  ([SUPPORT_POLICY.md](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/SUPPORT_POLICY.md),
  read 2026-12-23).

## Dockerfile syntax and BuildKit

- **`# syntax=docker/dockerfile:1`.** "Most users will want to set this
  parser directive to `docker/dockerfile:1`", which makes BuildKit pull the
  latest stable Dockerfile frontend before the build, so newer syntax works
  without upgrading the engine. The latest is
  [1.29.0](https://github.com/moby/buildkit/releases/tag/dockerfile%2F1.29.0)
  (2026-11-11), whose notes list no instruction or flag pulsar would use.
  [Dockerfile reference](https://docs.docker.com/reference/dockerfile/),
  read 2026-12-23. The tag `:1` floats; with `check=error=true` the same
  page recommends pinning the syntax "to a specific version". Without the
  directive, the frontend built into the builder parses the file. Both of
  pulsar's Dockerfiles already build that way in CI, with `ADD --checksum`
  and `COPY --chmod`.
- **Heredocs.** "Here-documents allow redirection of subsequent Dockerfile
  lines to the input of `RUN` or `COPY` commands"; the best-practices page
  offers them for running several commands "without chaining them".
  Dockerfile reference, as above;
  [Building best practices](https://docs.docker.com/build/building/best-practices/),
  read 2026-12-23. Neither Dockerfile has a multi-line `RUN`; the longest is
  `mkdir ... && chmod ...`.
- **Cache mounts.** Docker's cache guide gives, for Go:
  `RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build ...`.
  [Optimize cache usage in builds](https://docs.docker.com/build/cache/optimize/),
  read 2026-12-23. A cache mount outlives the layer: when any file under
  `cmd/` or `internal/` changes, the `go build` layer is invalidated and,
  without a mount, compiles pulsar and every dependency from nothing. With
  the Go build cache mounted, a rebuild on the same machine compiles only
  what changed. Docker's example mounts the module cache too: with it, a
  change to `go.mod` downloads only the modules not already cached, where a
  `go mod download` layer without it downloads every module again. In CI the
  mount starts empty: "each GitHub-hosted runner is a new virtual machine"
  ([GitHub-hosted runners](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners),
  read 2026-12-23), and "BuildKit doesn't preserve cache mounts in the
  GitHub Actions cache by default"
  ([Cache management with GitHub Actions](https://docs.docker.com/build/ci/github-actions/cache/),
  read 2026-12-23). The golang image sets no `GOCACHE` and runs as root, so
  Go's default build cache there is `/root/.cache/go-build`, the target in
  Docker's example (the image's
  [Dockerfile](https://github.com/docker-library/golang/blob/a7395c6849d5c2c1f2debcab49afee90fdaad822/1.27/trixie/Dockerfile)
  sets `GOTOOLCHAIN`, `GOPATH` and `PATH` only). From an empty cache, the
  `go build` step took 20.3 and 21.5 seconds in the two CI jobs of
  [the run of 2026-12-04](https://github.com/palebluedot4/pulsar/actions/runs/47243651166);
  how much a rebuild saves was not measured: **UNVERIFIED**.
- **Bind mounts.** "Bind mounts are more efficient than `COPY` for including
  files from the build context", and they "don't persist in the final
  image". Building best practices, as above. In pulsar's `Dockerfile` the
  copied files are in the build stage only, which the final image never
  includes; in the runner, `requirements.txt` stays in `/tmp`.
- **`COPY --link`.** Files "remain independent on their own layer", which
  lets a build "reuse already built layers in subsequent builds with
  `--cache-from` even if the previous layers have changed". Dockerfile
  reference, as above. pulsar's builds use no `--cache-from`.
- **`ADD --checksum`.** For HTTP sources, the checksum is "the SHA-256
  content digest, formatted as `sha256:<hash>`" (Dockerfile reference), and
  "The `ADD` instruction is best for when you need to download a remote
  artifact as part of your build", with "built-in support for checksum
  validation" (Building best practices). The runner does exactly this.
- **`--platform=$BUILDPLATFORM`, `TARGETOS`, `TARGETARCH`.** Docker's
  multi-platform guide adds them so that the golang stage runs natively and
  cross-compiles, instead of emulating with QEMU, which "can be much slower
  than native builds".
  [Multi-platform builds](https://docs.docker.com/build/building/multi-platform/),
  read 2026-12-23. They matter when one build produces images for other
  platforms. pulsar's are built for the platform of the machine running
  `make conformance` or `make examples`, and used there.
- **Build checks.** "Invoking a build runs the checks by default, and
  displays any violations in the build output", as warnings with exit code
  0; `docker build --check` runs only the checks and exits non-zero on a
  violation; `# check=error=true` makes a build fail on one. They need
  Dockerfile 1.8 and Buildx 0.15.0 or later.
  [Checking your build configuration](https://docs.docker.com/build/checks/),
  read 2026-12-23. The rule list has 21 checks, one of them experimental.
  [Build checks](https://docs.docker.com/reference/build-checks/), read
  2026-12-23. `docker compose build` prints them too, as `#N WARN: ...`:
  Compose runs `buildx bake --progress rawjson` and displays the statuses
  with BuildKit's own printer
  ([build_bake.go at v5.1.3](https://github.com/docker/compose/blob/v5.1.3/pkg/compose/build_bake.go),
  the version on CI's runner;
  [printer.go](https://github.com/moby/buildkit/blob/v0.35.2/util/progress/progressui/printer.go)).
- **Attestations.** "Provenance attestations with the `mode=min` level are
  added to images by default", but the default `docker` driver supports them
  only with the containerd image store, an SBOM needs `--sbom=true`, and both
  serve someone deciding
  whether to trust an image they pull.
  [Build attestations](https://docs.docker.com/build/metadata/attestations/),
  read 2026-12-23. pulsar's images are built and run on the same machine and
  never pushed.

## Go images and the final stage

- **Docker's Go guide.** `https://docs.docker.com/guides/golang/` answers 404
  and docs.docker.com's sitemap lists no Go language guide on 2026-12-23.
  The Go Dockerfile Docker publishes now is the Docker Hardened Images
  migration example: a multi-stage build, "recommended for minimal, secure
  images", running
  `CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" --installsuffix cgo`.
  [Go](https://docs.docker.com/dhi/migration/examples/go/), read 2026-12-23.
  Its images need an account: "You must authenticate to `dhi.io`".
- **golang image.** The documented pattern copies `go.mod` and `go.sum`
  first and runs `go mod download` so that dependencies are re-downloaded
  only when they change, as pulsar's `Dockerfile` does. The Alpine variant
  "is highly experimental, and _not_ officially supported by the Go
  project".
  [golang `content.md`](https://github.com/docker-library/docs/blob/10036889f039c7f58e510790e7ce614cc533f160/golang/content.md)
  and
  [`variant-alpine.md`](https://github.com/docker-library/docs/blob/10036889f039c7f58e510790e7ce614cc533f160/golang/variant-alpine.md),
  read 2026-12-23. pulsar's build stage is the Debian (`trixie`) variant.
- **`CGO_ENABLED=0`.** "The cgo tool is enabled by default for native builds
  on systems where it is expected to work. It is disabled by default when
  cross-compiling as well as when ... the default C compiler ... cannot be
  found". [cgo](https://pkg.go.dev/cmd/cgo), read 2026-12-23. The golang
  trixie image installs `gcc`, so without `CGO_ENABLED=0` pulsar's build
  could link against libc, which the `static` image lacks.
- **`-trimpath`** removes "all file system paths from the resulting
  executable". **`-buildvcs`** defaults to `auto`, which stamps version
  control information only if "the main package, the main module containing
  it, and the current directory are all in the same repository"; `.git` is
  outside the build context, so nothing is stamped, and pulsar reads no build
  information. **`-a`** forces "rebuilding of packages that are already
  up-to-date", which would defeat a build cache mount. **`-installsuffix`**
  names a package installation directory, which pulsar's build does not
  install to. [go command](https://pkg.go.dev/cmd/go), read 2026-12-23.
- **`-ldflags="-s -w"`.** `-s` omits "the symbol table and debug
  information" and `-w` "the DWARF symbol table".
  [Command link](https://pkg.go.dev/cmd/link), read 2026-12-23. It shrinks
  the binary; no source read here calls it a security or correctness
  practice, and the linker's documentation describes it without
  recommending it.
- **distroless `static`.** "Statically compiled applications (Go) that do
  not require libc can use the `gcr.io/distroless/static` image", which
  holds CA certificates, a `/etc/passwd`, `/tmp` and tzdata.
  [base/README.md](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/base/README.md),
  read 2026-12-23. Distroless's own Go example builds with `CGO_ENABLED=0`
  onto `static-debian13`
  ([examples/go/Dockerfile](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/examples/go/Dockerfile)).
  Its README recommends naming the Debian release explicitly (`-debian13`),
  since an unsuffixed name will move to the next release; lists `latest`,
  `nonroot`, `debug` and `debug-nonroot` tags; and says the `:debug` images
  provide "a busybox shell".
  [README.md](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/README.md),
  read 2026-12-23. The `nonroot` user is UID 65532
  ([common/variables.bzl](https://github.com/GoogleContainerTools/distroless/blob/6e0856fa61503fea861c0dbd87278c1ccca3a51e/common/variables.bzl)).
  Docker says the same of users in general: "If a service can run without
  privileges, use `USER` to change to a non-root user" (Building best
  practices); the `nonroot` tag does that without a `USER` line.
- **Signatures.** "All distroless images are signed by cosign with ephemeral
  keys (keyless)", and the project recommends "verifying any distroless
  image you use before building your image". distroless README, as above.

pulsar's two stages are what these sources describe: a Debian golang build
stage, modules downloaded in their own layer, `CGO_ENABLED=0`, and the
binary alone on `static-debian13:nonroot`, run in exec form.

## Compose

- **`version` and `name`.** The top-level `version` "is only informative
  you'll receive a warning message that it is obsolete if used", and Compose
  validates against the most recent schema it implements; `name` is the
  project name.
  [Compose Specification `spec.md`](https://github.com/compose-spec/compose-spec/blob/2109aa20513b6aa60c40c994b7b1496911734187/spec.md),
  [Version and name](https://docs.docker.com/reference/compose-file/version-and-name/),
  read 2026-12-23. Both files set `name` and omit `version`.
- **`depends_on`.** "With short syntax, Compose does not wait for dependency
  services to be "healthy""; `condition: service_healthy` waits for the
  dependency's `healthcheck`.
  [Workload specification](https://docs.docker.com/reference/compose-file/workload-spec/)
  and
  [Control startup order](https://docs.docker.com/compose/how-tos/startup-order/),
  read 2026-12-23. pulsar waits on a healthy PostgreSQL. The runner's short
  dependencies on `nginx` and `pulsar` need no condition: `run.sh` polls
  pulsar's `/readyz`, and the suite's runner waits for the suite itself. The
  `docker compose run` reference speaks only of "linked services" being
  started first
  ([docker compose run](https://docs.docker.com/reference/cli/docker/compose/run/),
  read 2026-12-23); that it starts `depends_on` services is what
  `make conformance` relies on, since it runs only `run --rm runner`, and
  its CI job passes.
- **Health checks.** pulsar's image has no shell and no HTTP client, and
  pulsar has no health subcommand, so a `healthcheck` on pulsar would need
  one; its clients already poll `/readyz`, and `docker compose up --wait`
  ([docker compose up](https://docs.docker.com/reference/cli/docker/compose/up/))
  would add nothing for the examples, whose tests wait the same way.
- **`init`** "runs an init process (PID 1) inside the container that
  forwards signals and reaps processes"; **`read_only`**, **`cap_drop`** and
  **`security_opt: no-new-privileges`** are defined, but the reference does
  not present them as recommendations.
  [Container specification](https://docs.docker.com/reference/compose-file/container-spec/),
  read 2026-12-23. pulsar handles SIGTERM itself (`signal.NotifyContext` in
  `cmd/pulsar/main.go`) and starts no child processes, and both targets stop
  their stacks with `down --timeout 0`, which gives no container time to
  stop before it is killed.
- **Secrets.** Docker advises caution with sensitive values in environment
  variables and suggests Compose secrets, which it mounts at
  `/run/secrets/<name>`, since environment variables "can also be printed in
  logs".
  [Environment variables best practices](https://docs.docker.com/compose/how-tos/environment-variables/best-practices/),
  [Secrets in Compose](https://docs.docker.com/compose/how-tos/use-secrets/),
  read 2026-12-23. pulsar reads `PULSAR_SECRET` only from its environment
  (`internal/config`), so a secret file would need a code change. In these
  stacks the value is random per run, never committed, and removed with the
  stack.
- **Published ports.** "Publishing container ports is insecure by default"
  because Docker publishes "to all host addresses"; with `127.0.0.1`, "only
  the Docker host can access the published container port".
  [Port publishing](https://docs.docker.com/engine/network/port-publishing/),
  read 2026-12-23. The examples stack binds `127.0.0.1:9080`; the
  conformance stack publishes nothing.
- **`develop`/`watch`** "automatically updates and previews your running
  Compose services as you edit and save your code"
  ([Compose Watch](https://docs.docker.com/compose/how-tos/file-watch/));
  **profiles** keep optional services, "those for debugging or development",
  off by default
  ([Profiles](https://docs.docker.com/compose/how-tos/profiles/)); both read
  2026-12-23. Every service in both stacks runs on every run, and no one
  edits code against them.

## Lint

- **hadolint 2.15.1** reports nothing in `Dockerfile`. In
  `conformance/runner/Dockerfile` it reports DL3020, "Use `COPY` instead of
  `ADD` for files and folders", on each of the three `ADD` lines. The rule
  accepts an `ADD` source only if it is an archive or starts with `https://`
  or `http://`, unchanged in the latest release, 2.17.0 (2026-12-18)
  ([DL3020.hs at v2.17.0](https://github.com/hadolint/hadolint/blob/v2.17.0/src/Hadolint/Rule/DL3020.hs),
  read 2026-12-23); the runner's sources start with `${SUITE_SCRIPTS}`, an
  `ARG` whose value is a GitLab URL, which hadolint does not expand. It is a
  false positive: these are remote files, the case Docker gives `ADD` for.
  hadolint's rule for a missing `HEALTHCHECK`, DL3057, has the default
  severity "Ignore"
  ([README at v2.17.0](https://github.com/hadolint/hadolint/blob/v2.17.0/README.md)).
- **Build checks.** None fires with the builder on CI's runner (Docker
  29.4.2). The conformance and examples jobs of
  [the run of 2026-12-04](https://github.com/palebluedot4/pulsar/actions/runs/47243651166)
  built both Dockerfiles with `docker compose build`, and neither log has a
  `WARN:` line, where Compose would print a violation (above).
  `docker build --check` itself was not run (no daemon). The rules read by
  hand agree: stage names are lowercase and `AS` matches `FROM`'s case,
  `WORKDIR` is absolute, `ENTRYPOINT` is in JSON form, both `ARG`s are
  declared before use, and no `FROM` uses `--platform`.
  `SecretsUsedInArgOrEnv` matches names with a token such as `key`, `secret`
  or, since Dockerfile 1.29, `psw` between underscores
  ([validations.go at v0.35.2](https://github.com/moby/buildkit/blob/v0.35.2/frontend/dockerfile/dockerfile2llb/validations.go),
  read 2026-12-23), which `VERSION` and `SUITE_SCRIPTS` have not.
  `CopyIgnoredFile` is skipped when `.dockerignore` "contains exclusions",
  as pulsar's does (same file).
- **dockerfmt** reached
  [1.0.0](https://github.com/reteps/dockerfmt/releases/tag/v1.0.0) on
  2026-11-14. It checks with BuildKit's parser that each formatted
  instruction means what the original did, and leaves it alone otherwise.
- **Compose.** `docker compose config --quiet` exits 0 for both files, with
  `CONFORMANCE_USER` and `PULSAR_SECRET` set as the Makefile sets them.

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
  dockerfmt in none of the nine searched for that.

A Dockerfile linter or formatter is therefore not common practice among
these projects, and pulsar has two Dockerfiles with nothing for either to
fix.

## What pulsar takes from this

### `Dockerfile`

One change, made on 2026-12-04: mount Go's build and module caches, as
Docker's cache guide does for Go
([Optimize cache usage in builds](https://docs.docker.com/build/cache/optimize/)).
The first reading of this survey mounted the build cache alone; the module
cache was added on 2026-12-04, at the maintainer's request, to follow the
guide. A rebuild after a source change then compiles only what changed, on a
developer's machine; CI's runs are unchanged, starting from an empty cache
on a new virtual machine.

```dockerfile
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath ... ./cmd/pulsar
```

`go mod download` takes the same `/go/pkg/mod` mount. The linker flags
and the version the build line also gained are
[go-build.md](go-build.md)'s.

`RUN --mount` is parsed by the frontend built into the builder, without a
`# syntax` directive. The Docker on CI's runner accepts it: the conformance
and examples jobs built the image on 2026-12-04, in pull request #113.

Stays, as the sources above recommend: the two stages; the Debian golang
image, pinned to `go.mod`'s release; `go.mod` and `go.sum` copied and
downloaded before the source; `CGO_ENABLED=0` and `-trimpath`;
`static-debian13:nonroot`, which runs as UID 65532 without a `USER` line;
the exec-form `ENTRYPOINT`.

### `.dockerignore`

No change. The allowlist keeps the context to the module, which is what
`.dockerignore` is for ("avoid sending unwanted files and directories to the
builder", [Build context](https://docs.docker.com/build/concepts/context/),
read 2026-12-23); the `Dockerfile` itself is "still sent to the builder"
though excluded (same page).

### `conformance/runner/Dockerfile`

No change. `ADD --checksum` for remote files is Docker's recommendation, and
`pip --no-cache-dir --require-hashes` satisfies hadolint's pip rules. The
DL3020 finding is a false positive; it would matter only if hadolint became
a gate, and then writing each URL in full on its `ADD` line, instead of
through `SUITE_SCRIPTS`, would satisfy the rule without an ignore comment.

### `conformance/compose.yaml` and `examples/compose.yaml`

No change. Both already have `name` and no `version`; PostgreSQL's health
check runs over TCP and gates pulsar through `service_healthy`; the clients
wait on `/readyz`; mounts are read-only; the examples' port is published on
loopback only and the conformance stack publishes none; the per-run
`PULSAR_SECRET` never leaves the machine and is removed with the stack.

### Considered and not taken

- **A `# syntax=docker/dockerfile:1` directive.** Docker recommends it for
  most users, for newer syntax without upgrading the engine. The builder's
  own frontend already parses every instruction both files use, the cache
  mounts included. `:1` would be the only image the build pulls by a
  floating tag, against the pins in `docs/harness.md`, and a pinned
  `docker/dockerfile` would be one more image to bump for no feature pulsar
  uses.
- **`# check=error=true`.** Docker runs build checks, as warnings, on every
  build. Failing on them would let a newer builder's new rule fail CI, and
  Docker recommends pinning the syntax with it, which the previous item
  declines.
- **Cross-compilation, `--link`, heredocs, bind mounts in place of
  `COPY`.** Each answers a need
  the builds do not have: images for another platform, `--cache-from`,
  multi-line `RUN`s, and build files left in a final image (only the
  runner's `requirements.txt`).
- **`-a`, `-installsuffix`.** From Docker's Hardened Images example; the
  Go documentation read here recommends neither, and `-a` would defeat the
  build cache. The example's `-ldflags="-s -w"` was declined here too, and
  later taken for the reasons in [go-build.md](go-build.md).
- **A Dockerfile linter or formatter in the gate.** hadolint would report
  three false positives, and few of the projects read run one (above).
- **SBOM and provenance attestations.** For images someone pulls and must
  trust; pulsar's are never pushed.
- **A `HEALTHCHECK` or Compose `healthcheck` on pulsar.** The image has
  nothing to probe with, both clients already wait on `/readyz`, and none of
  the Go projects' Dockerfiles read has one.
- **`init`, `read_only`, `cap_drop`, `no-new-privileges`, Compose secrets,
  `develop`, profiles.** The Compose reference defines the hardening
  attributes without recommending them, and the rest serve development or
  optional services, as above; secrets would also need pulsar to read a
  file.
- **Outside these files.** Docker's best practices name Dependabot's
  `docker` ecosystem for keeping digests current (Building best
  practices); `make dockerfile-check` ties the golang tag to `go.mod`, and
  the suite's images move with the runner's script hashes, so an image bump
  alone would fail or be half done. distroless recommends verifying its
  images with `cosign verify` before building; that belongs to the hand
  bump in `docs/harness.md`, and cosign is not among the tools `make setup`
  installs.

## Rechecked 2026-12-23

Changed:

- Latest releases: Dockerfile frontend 1.29.0; BuildKit v0.35.1 ->
  [v0.35.2](https://github.com/moby/buildkit/releases/tag/v0.35.2)
  (2026-12-10), which fixes nine security advisories, among them a crafted
  local build context writing outside BuildKit's state directory; hadolint
  v2.15.1 ->
  [v2.17.0](https://github.com/hadolint/hadolint/releases/tag/v2.17.0);
  Compose v5.7.1 ->
  [v5.8.1](https://github.com/docker/compose/releases/tag/v5.8.1), whose
  [v5.8.0](https://github.com/docker/compose/releases/tag/v5.8.0) added a
  top-level `jobs` element for one-shot and scheduled work, which these
  stacks do not need; Docker Engine
  [29.10.2](https://github.com/moby/moby/releases/tag/docker-v29.10.2).
- Pinned images, not covered before -> the table above: a newer Go patch
  release with security fixes, a newer conformance suite with one, and
  rebuilt Python and PostgreSQL images under the same tags.
- Whether `docker compose build` prints build checks: UNVERIFIED -> it does,
  from the source of Compose and BuildKit.
- That no build check fires: UNVERIFIED -> none does, from CI's logs.
- `What pulsar has today` and the `Dockerfile` section described the file
  before its cache mounts -> as it is now.
- Added: what fourteen Go projects do, dockerfmt, and distroless's support
  policy.

Confirmed unchanged: every quotation from Docker's documentation, the golang
image's and distroless's; the 21 build checks; and the conclusions, none of
which the new releases argue against. Not checked: `docker build --check`
(no daemon), the time a rebuild saves, hadolint 2.17.0 run on these files
(its rule was read instead), and the digests of the suite's two images.
