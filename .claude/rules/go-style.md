---
paths: ["**/*.go"]
---

# Go style

This file belongs to the template: do not edit it. A rule listed under
Departures in `AGENTS.md` does not apply here.

## Authorities

Where they disagree, the higher one wins.

1. The language spec; `gofmt`, `go vet` and `go fix`, run through golangci-lint.
2. go.dev/doc/comment, Go Code Review Comments and Go Test Comments; go.dev/doc/modules/layout and
   go.dev/blog/package-names for their topics.
3. Google's Go Style Guide: Guide, then Decisions, then Best Practices.
4. Effective Go, where the others are silent: it is no longer updated.

Not authorities: Uber's guide, blog posts, other projects' code.

## Rules no tool checks

- **GO-1** Wrap with `%w` only an error that callers may match, otherwise use `%v`: `%w` makes it part of the API. `%w`
  goes last, `"load config: %w"`, but a sentinel goes first, `"%w: bad header"`, so that the category is read first.
- **GO-2** Add only what the wrapped error lacks: `os` errors already name the path. Nothing to add: `return err`.
- **GO-3** Log an error or return it, never both: each caller would log it again.
- **GO-4** No interface before a second implementation or a caller that needs one, and never only for a mock. The
  package that uses it declares it; constructors return the concrete type, so that methods can be added later.
- **GO-5** `recover` only turns this package's own panic into an error. Going on after an unknown panic runs on state
  that may be corrupt.
- **GO-6** No `Get` prefix: `Count()`. For slow or failing work, `Fetch` or `Compute`, which warn the caller.
- **GO-7** One command: `main.go` at the root, other packages in `internal/`. `cmd/<name>/` only for a server, several
  commands, or commands beside a library. Split packages by what they provide, not by layer.
- **GO-8** A size hint only when the final size is known, not for an upper bound: it wastes memory and claims a
  measurement. An empty slice is `var s []T`; `[]T{}` only where `nil` would be encoded as `null`.
- **GO-9** Optional settings are a struct parameter. Functional options only when most callers pass none: they cost
  much more code.
- **GO-11** Only the `Test` function decides pass or fail: no `assertEqual`, no `checkX(t, …)`. Shared validation returns
  an error or a diff; helpers with `t` do setup. Otherwise the failure loses its context.
- **GO-12** Each subtest runs alone under `-run`. Steps that depend on each other share one body without `t.Run`; cases
  with different logic are separate `Test` functions.
- **GO-13** The comment of a `main` package names the command, `// Seedgen writes …` or `// Command seedgen …`, never
  `// Package main …`: it is the command's documentation.
- **GO-14** Subtest names read like identifiers, `empty_input`: the output rewrites spaces, and a slash splits the name
  under `-run`.
