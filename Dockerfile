# pulsar's image, as `make conformance` and `make examples` run it: a static
# binary on a distroless base, with no shell and no package manager.
#
# Base images are pinned by tag and digest: the tag says which release, the
# digest is what is pulled. They are bumped by hand, with a changelog entry in
# docs/harness.md. The Go release must be the one go.mod names, which
# make dockerfile-check enforces.

FROM golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS build
WORKDIR /src
# Modules first, so that a change to the source reuses the cached download.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
	go mod download
COPY cmd ./cmd
COPY internal ./internal
# Go's module and build caches outlive these layers, so a rebuild downloads
# and compiles only what changed; CI starts with them empty. -s -w drops
# the symbol table and DWARF, and VERSION is what `pulsar version` prints:
# make conformance and make examples pass `git describe --tags --always
# --dirty`. Why: docs/research/containers.md and docs/research/go-build.md.
ARG VERSION=(devel)
RUN --mount=type=cache,target=/go/pkg/mod \
	--mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /pulsar ./cmd/pulsar

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /pulsar /pulsar
ENTRYPOINT ["/pulsar"]
