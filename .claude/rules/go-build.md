---
paths: ["**/go.mod", "**/main.go", "**/Dockerfile"]
---

# Go builds

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

`make build` holds the build line. Go stamps the version from the Git tag by
itself.

- **GB-1** Read the version from `debug.ReadBuildInfo`. Use `-X` only in an image build, and run the result once to see it: a
  misspelled variable name is ignored without an error.
- **GB-2** Build with `make build`. Never run a bare `go build ./...`; to see whether code compiles, use `go vet ./...`.
- **GB-3** Raise the Go version in the `go` line and in the Dockerfile together. Add no `toolchain` line.
- **GB-4** Do not send `.git` into an image build to get a version. Files hidden by `.dockerignore` count as deleted,
  so the version ends in `+dirty`.
- **GB-5** Add no other build flag without a reason in the commit message. `-s -w` is common in programs that users
  download. On one server it saves little, and `govulncheck` on the program can no longer tell which vulnerable
  functions are in it.
