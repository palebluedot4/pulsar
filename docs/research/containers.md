# Container files: the Dockerfiles and the Compose stacks

Surveyed 2026-12-03. It asks whether pulsar's container files follow what
Docker, the Compose Specification, the Go project and distroless recommend
today, and what, if anything, should change. The files are `Dockerfile`,
`.dockerignore`, `conformance/runner/Dockerfile`, `conformance/compose.yaml`
and `examples/compose.yaml`, the only container files `git ls-files` lists,
read as `make conformance`, `make examples`, `make dockerfile-check` and the
CI jobs of the first two use them. Their purpose bounds the answer: two test
stacks, run by those targets on a developer's machine and in CI, and an image
that is never published. Pinning by tag and digest, and bumping by hand, are
settled (`docs/harness.md`, Versions) and not reopened here.

Sources are Docker's documentation at docs.docker.com, the Compose
Specification at commit `6b3a2a9` (2026-11-17), the distroless repository at
commit `ea457bd` (2026-12-01), the golang image's documentation in
`docker-library/docs` at commit `1d6aacd` (2026-12-03) and its Dockerfile in
`docker-library/golang` at `6aa5c5f`, Go's command documentation on
pkg.go.dev, and hadolint at its latest release, v2.15.1, and BuildKit v0.35.1
for what their checks match. Every page was read on 2026-12-03.

On the machine this was surveyed on, the Docker client is 29.9.3, Compose
v5.7.1 and Buildx v0.38.1; inside the sandbox none of them reaches the Docker
daemon (`permission denied while trying to connect to the docker API`), so
`docker build --check` could not run. `docker compose config --quiet`, which
needs no daemon, accepts both Compose files. hadolint 2.15.1 was already
installed and was run on both Dockerfiles.

## What pulsar has today

- `Dockerfile`: two stages. `golang:1.27.4-trixie` copies `go.mod` and
  `go.sum`, runs `go mod download`, copies `cmd/` and `internal/`, and runs
  `CGO_ENABLED=0 go build -trimpath`; the final stage is
  `gcr.io/distroless/static-debian13:nonroot` with the binary and an
  exec-form `ENTRYPOINT`. No `# syntax` directive, no cache mounts.
- `.dockerignore`: an allowlist, `*` then `!go.mod`, `!go.sum`, `!cmd/`,
  `!internal/`.
- `conformance/runner/Dockerfile`: `python:3.13.18-slim-trixie`, `pip
install --no-cache-dir --require-hashes --only-binary :all:`, three suite
  scripts fetched with `ADD --checksum=sha256:...` from a commit URL, and
  `COPY --chmod=755` of `run.sh`, which `ENTRYPOINT` runs in exec form.
- Both Compose files: a top-level `name`, no `version`, PostgreSQL with a
  `pg_isready` health check over TCP, and pulsar depending on it with
  `condition: service_healthy`. Configuration files are mounted `:ro`.
  `PULSAR_SECRET` is generated per run by the Makefile and passed as an
  environment variable. The conformance stack publishes no port; the
  examples stack publishes pulsar on `127.0.0.1:9080` alone. Both clients,
  `runner/run.sh` and the examples' `waitReady`, poll pulsar's `/readyz`
  before they start.

## Dockerfile syntax and BuildKit

- **`# syntax=docker/dockerfile:1`.** "Most users will want to set this
  parser directive to `docker/dockerfile:1`", which makes BuildKit pull the
  latest stable Dockerfile frontend before the build, so newer syntax works
  without upgrading the engine.
  [Dockerfile reference](https://docs.docker.com/reference/dockerfile/),
  read 2026-12-03. The tag `:1` floats; with `check=error=true` the same
  page recommends pinning the syntax "to a specific version". Without the
  directive, the frontend built into the builder parses the file. Both of
  pulsar's Dockerfiles already build that way in CI, with `ADD --checksum`
  and `COPY --chmod`.
- **Heredocs.** "Here-documents allow redirection of subsequent Dockerfile
  lines to the input of `RUN` or `COPY` commands"; the best-practices page
  offers them for running several commands "without chaining them".
  Dockerfile reference, as above;
  [Building best practices](https://docs.docker.com/build/building/best-practices/),
  read 2026-12-03. Neither Dockerfile has a multi-line `RUN`; the longest is
  `mkdir ... && chmod ...`.
- **Cache mounts.** Docker's cache guide gives, for Go:
  `RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build go build ...`.
  [Optimize cache usage in builds](https://docs.docker.com/build/cache/optimize/),
  read 2026-12-03. A cache mount outlives the layer: when any file under
  `cmd/` or `internal/` changes, the `go build` layer is invalidated and,
  today, compiles pulsar and every dependency from nothing. With the Go build
  cache mounted, a rebuild on the same machine compiles only what changed.
  Docker's example mounts the module cache too: with it, a change to
  `go.mod` downloads only the modules not already cached, where a
  `go mod download` layer without it downloads every module again. In CI the mount starts
  empty: "each GitHub-hosted runner is a new virtual machine"
  ([GitHub-hosted runners](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners),
  read 2026-12-03), and "BuildKit doesn't preserve cache mounts in the GitHub
  Actions cache by default"
  ([Cache management with GitHub Actions](https://docs.docker.com/build/ci/github-actions/cache/),
  read 2026-12-03). The golang image sets no `GOCACHE` and runs as root, so
  Go's default build cache there is `/root/.cache/go-build`, the target in
  Docker's example (the image's
  [Dockerfile](https://github.com/docker-library/golang/blob/6aa5c5f09346fb65fdefa941a23eb3cb25ba7b1a/1.27/trixie/Dockerfile)
  sets `GOTOOLCHAIN`, `GOPATH` and `PATH` only). How much time it saves on a
  rebuild was not measured: **UNVERIFIED**.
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
  read 2026-12-03. They matter when one build produces images for other
  platforms. pulsar's are built for the platform of the machine running
  `make conformance` or `make examples`, and used there.
- **Build checks.** "Invoking a build runs the checks by default, and
  displays any violations in the build output", as warnings with exit code
  0; `docker build --check` runs only the checks and exits non-zero on a
  violation; `# check=error=true` makes a build fail on one. They need
  Dockerfile 1.8 and Buildx 0.15.0 or later.
  [Checking your build configuration](https://docs.docker.com/build/checks/),
  read 2026-12-03. The rule list has 21 checks, one of them experimental.
  [Build checks](https://docs.docker.com/reference/build-checks/), read
  2026-12-03. Whether `docker compose build` prints them as `docker build`
  does was not confirmed: **UNVERIFIED**.
- **Attestations.** "Provenance attestations with the `mode=min` level are
  added to images by default", but the default `docker` driver supports them
  only with the containerd image store, and they serve someone deciding
  whether to trust an image they pull.
  [Build attestations](https://docs.docker.com/build/metadata/attestations/),
  read 2026-12-03. pulsar's images are built and run on the same machine and
  never pushed.

## Go images and the final stage

- **Docker's Go guide.** `https://docs.docker.com/guides/golang/` answers 404
  and docs.docker.com's sitemap lists no Go language guide on 2026-12-03.
  The Go Dockerfile Docker publishes now is the Docker Hardened Images
  migration example: a multi-stage build, "recommended for minimal, secure
  images", running
  `CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" --installsuffix cgo`.
  [Go](https://docs.docker.com/dhi/migration/examples/go/), read 2026-12-03.
  Its images need an account: "You must authenticate to `dhi.io`".
- **golang image.** The documented pattern copies `go.mod` and `go.sum`
  first and runs `go mod download` so that dependencies are re-downloaded
  only when they change, as pulsar's `Dockerfile` does. The Alpine variant
  "is highly experimental, and _not_ officially supported by the Go
  project".
  [golang `content.md`](https://github.com/docker-library/docs/blob/1d6aacdcfdf364ec863b914ce6636a2201b307d3/golang/content.md)
  and
  [`variant-alpine.md`](https://github.com/docker-library/docs/blob/1d6aacdcfdf364ec863b914ce6636a2201b307d3/golang/variant-alpine.md),
  read 2026-12-03. pulsar's build stage is the Debian (`trixie`) variant.
- **`CGO_ENABLED=0`.** "The cgo tool is enabled by default for native builds
  on systems where it is expected to work. It is disabled by default when
  cross-compiling as well as when ... the default C compiler ... cannot be
  found". [cgo](https://pkg.go.dev/cmd/cgo), read 2026-12-03. The golang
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
  install to. [go command](https://pkg.go.dev/cmd/go), read 2026-12-03.
- **`-ldflags="-s -w"`.** `-s` omits "the symbol table and debug
  information" and `-w` "the DWARF symbol table".
  [Command link](https://pkg.go.dev/cmd/link), read 2026-12-03. It shrinks
  the binary; no source read here calls it a security or correctness
  practice, and the linker's documentation describes it without
  recommending it.
- **distroless `static`.** "Statically compiled applications (Go) that do not
  require libc can use the `gcr.io/distroless/static` image", which holds
  CA certificates, a `/etc/passwd`, `/tmp` and tzdata.
  [base/README.md](https://github.com/GoogleContainerTools/distroless/blob/ea457bda12b1f2c454bc8801f3aecb8c05bde2f9/base/README.md),
  read 2026-12-03. Distroless's own Go example builds with `CGO_ENABLED=0`
  onto `static-debian13`
  ([examples/go/Dockerfile](https://github.com/GoogleContainerTools/distroless/blob/ea457bda12b1f2c454bc8801f3aecb8c05bde2f9/examples/go/Dockerfile)).
  Its README recommends naming the Debian release explicitly (`-debian13`),
  since an unsuffixed name will move to the next release; lists `latest`,
  `nonroot`, `debug` and `debug-nonroot` tags; and says the `:debug` images
  provide "a busybox shell".
  [README.md](https://github.com/GoogleContainerTools/distroless/blob/ea457bda12b1f2c454bc8801f3aecb8c05bde2f9/README.md),
  read 2026-12-03. The `nonroot` user is UID 65532
  ([common/variables.bzl](https://github.com/GoogleContainerTools/distroless/blob/ea457bda12b1f2c454bc8801f3aecb8c05bde2f9/common/variables.bzl)).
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
  [Compose Specification `spec.md`](https://github.com/compose-spec/compose-spec/blob/6b3a2a93e77c30ded1aa8264307e74d1208a6eae/spec.md),
  [Version and name](https://docs.docker.com/reference/compose-file/version-and-name/),
  read 2026-12-03. Both files set `name` and omit `version`.
- **`depends_on`.** "With short syntax, Compose does not wait for dependency
  services to be "healthy""; `condition: service_healthy` waits for the
  dependency's `healthcheck`.
  [Workload specification](https://docs.docker.com/reference/compose-file/workload-spec/)
  and [Control startup order](https://docs.docker.com/compose/how-tos/startup-order/),
  read 2026-12-03. pulsar waits on a healthy PostgreSQL. The runner's short
  dependencies on `nginx` and `pulsar` need no condition: `run.sh` polls
  pulsar's `/readyz`, and the suite's runner waits for the suite itself. The
  `docker compose run` reference speaks only of "linked services" being
  started first
  ([docker compose run](https://docs.docker.com/reference/cli/docker/compose/run/),
  read 2026-12-03); that it starts `depends_on` services is what `make
conformance` relies on, since it runs only `run --rm runner`, and its CI
  job passes.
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
  read 2026-12-03. pulsar handles SIGTERM itself
  (`signal.NotifyContext` in `cmd/pulsar/main.go`) and starts no child
  processes, and both targets stop their stacks with `down --timeout 0`,
  which gives no container time to stop before it is killed.
- **Secrets.** Docker advises caution with sensitive values in environment
  variables and suggests Compose secrets, which it mounts at
  `/run/secrets/<name>`, since environment variables "can also be printed in
  logs".
  [Environment variables best practices](https://docs.docker.com/compose/how-tos/environment-variables/best-practices/),
  [Secrets in Compose](https://docs.docker.com/compose/how-tos/use-secrets/),
  read 2026-12-03. pulsar reads `PULSAR_SECRET` only from its environment
  (`internal/config`), so a secret file would need a code change. In these
  stacks the value is random per run, never committed, and removed with the
  stack.
- **Published ports.** "Publishing container ports is insecure by default"
  because Docker publishes "to all host addresses"; with `127.0.0.1`, "only
  the Docker host can access the published container port".
  [Port publishing](https://docs.docker.com/engine/network/port-publishing/),
  read 2026-12-03. The examples stack binds `127.0.0.1:9080`; the
  conformance stack publishes nothing.
- **`develop`/`watch`** "automatically updates and previews your running
  Compose services as you edit and save your code"
  ([Compose Watch](https://docs.docker.com/compose/how-tos/file-watch/));
  **profiles** keep optional services, "those for debugging or development",
  off by default
  ([Profiles](https://docs.docker.com/compose/how-tos/profiles/)); both read
  2026-12-03. Every service in both stacks runs on every run, and no one
  edits code against them.

## Lint

- **hadolint 2.15.1** reports nothing in `Dockerfile`. In
  `conformance/runner/Dockerfile` it reports DL3020, "Use `COPY` instead of
  `ADD` for files and folders", on each of the three `ADD` lines. The rule
  accepts an `ADD` source only if it is an archive or starts with
  `https://` or `http://`
  ([DL3020.hs at v2.15.1](https://github.com/hadolint/hadolint/blob/v2.15.1/src/Hadolint/Rule/DL3020.hs),
  read 2026-12-03); the runner's sources start with `${SUITE_SCRIPTS}`, an
  `ARG` whose value is a GitLab URL, which hadolint does not expand. It is a
  false positive: these are remote files, the case Docker gives `ADD` for.
- **Build checks** could not run (no daemon). Read against the 21 rules by
  hand, neither Dockerfile violates one: stage names are lowercase and `AS`
  matches `FROM`'s case, `WORKDIR` is absolute, `ENTRYPOINT` is in JSON form,
  the one `ARG` is declared before use, and no `FROM` uses `--platform`.
  `SecretsUsedInArgOrEnv` matches names with a token such as `key`,
  `secret` or `token` between underscores
  ([validations.go at v0.35.1](https://github.com/moby/buildkit/blob/v0.35.1/frontend/dockerfile/dockerfile2llb/validations.go),
  read 2026-12-03), which `SUITE_SCRIPTS` has not. `CopyIgnoredFile` is
  skipped when `.dockerignore` "contains exclusions", as pulsar's does (same
  file). That no check fires is **UNVERIFIED** until `docker build --check`
  runs outside the sandbox.
- **Compose.** `docker compose config --quiet` exits 0 for both files, with
  `CONFORMANCE_USER` and `PULSAR_SECRET` set as the Makefile sets them.

## What pulsar takes from this

### `Dockerfile`

One change: mount Go's build and module caches, as Docker's cache guide
does for Go
([Optimize cache usage in builds](https://docs.docker.com/build/cache/optimize/)).
The first reading of this survey mounted the build cache alone; the module
cache was added on 2026-12-04, at the maintainer's request, to follow the
guide. A rebuild after a source change then compiles only what changed, on
a developer's machine; CI's runs are unchanged, starting from an empty cache
on a new virtual machine. The header comment also names `make examples`,
which builds the same image.

```diff
-# pulsar's image, as `make conformance` runs it: a static binary on a
-# distroless base, with no shell and no package manager.
+# pulsar's image, as `make conformance` and `make examples` run it: a static
+# binary on a distroless base, with no shell and no package manager.
@@
 COPY cmd ./cmd
 COPY internal ./internal
-RUN CGO_ENABLED=0 go build -trimpath -o /pulsar ./cmd/pulsar
+RUN --mount=type=cache,target=/go/pkg/mod \
+    --mount=type=cache,target=/root/.cache/go-build \
+    CGO_ENABLED=0 go build -trimpath -o /pulsar ./cmd/pulsar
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
read 2026-12-03); the `Dockerfile` itself is "still sent to the builder"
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
  own frontend already parses every instruction both files use today, and
  should the cache mount prove otherwise in CI, that is the time to add
  one. `:1` would be the only image the build pulls by a floating tag,
  against the pins in `docs/harness.md`, and a pinned `docker/dockerfile`
  would be one more image to bump for no feature pulsar uses.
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
- **SBOM and provenance attestations.** For images someone pulls and must
  trust; pulsar's are never pushed.
- **A `HEALTHCHECK` or Compose `healthcheck` on pulsar.** The image has
  nothing to probe with, and both clients already wait on `/readyz`.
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
