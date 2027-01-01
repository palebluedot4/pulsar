# AGENTS.md

pulsar is an OpenID Provider in Go. A person reviews the output as if a person wrote
it, and has to explain every line.

This file is a map. Detail lives in the files it names, and what pulsar
implements in `README.md`.

## Boundaries

- **Scale:** a reference implementation with one maintainer, which nobody runs in
  production. Size every design to this, and say what growth would change the choice.
- Ask before you push, deploy, pay for anything or turn on a metered service.
- This repository is public. No secret, personal detail or private name goes in
  it, commit messages included.
- Never weaken or delete a test to make it pass. If a requirement is wrong, say so
  and stop.

## Commands

- `make check`: the definition of done. Fast and offline; it also runs each time
  Claude stops.
- `make fmt`: formats and fixes everything in place.
- `make sqlc`: writes the Go code for changed queries.
- `make setup`: installs the pinned tools and the git hook. The user runs it.
- `make db`: starts a PostgreSQL for the tests. The user runs it, since the sandbox
  cannot reach Docker. `TEST_DATABASE_URL` names the server; while it is unset or
  the server is off, the tests fail and do not skip, so then ask for it.
- `make verify`: `make check`, and known vulnerabilities in what the code reaches.
  It needs the network, so the user or CI runs it.
- `make conformance`: four plans of the OpenID conformance suite against pulsar.
  `make examples`: the examples' tests against pulsar. Both need Docker, so the user
  runs them, and CI does on every pull request.
- `make help`: the rest.

Run `make check` before every commit. If a tool is missing, say so rather than
installing it.

## Where things are

What the tree does not say by itself:

- `internal/` is split by domain, never by layer, and never has a `util`.
  `internal/cmd/` holds the repository's own tools, `internal/harness/` the
  tests of its scripts.
- The tests of `cmd/pulsar/` drive `run`.
- `examples/` is a Go module of its own that must not require pulsar: its
  consumers reach pulsar over the wire.
- `docs/behavior.md` says what each endpoint does, `docs/configuration.md` the
  settings and the registry, `docs/operations.md` how to run it. Change them
  with the behavior.
- `docs/scope.md` lists what pulsar leaves out on purpose, and until when. Read it
  before you add a feature, an endpoint or a setting, or propose one.
- `docs/adr/` holds decisions, `docs/research/` the dated surveys they cite, and
  `GLOSSARY.md` the terms. `docs/agents/domain.md` says how to use them.
- `.claude/skills/right-sizing/` is the one skill written here; `evals/` says how it
  is measured.

## Requirements and tests

`docs/requirements/README.md` says which clauses of the specifications get an
ID. An entry quotes its source clause:

```markdown
- REQ-PKCE-4 (§4.6): "If the values are not equal, an error response
  indicating "invalid_grant" as described in Section 5.2 of [RFC6749] MUST
  be returned."
```

- A test cites the IDs it proves in a comment. `make repocheck` fails on an ID that
  no test cites, and on a citation of an ID that does not exist.
- The specifications in scope decide behavior, with RFC 9700 as the security
  baseline. Security work traces to a clause, not to an imagined attack.
- OAuth and OpenID endpoints answer errors in the form their specification
  defines (RFC 6749 §5.2), not RFC 9457.
- A deliberate departure is recorded: in an ADR when it is hard to reverse,
  otherwise beside the thing it changes.
- Integration tests use a real PostgreSQL, never a mock. Clocks use
  `testing/synctest`; a test that needs the same random values each time uses
  `testing/cryptotest.SetGlobalRandom`.

## Where rules are

`.claude/rules/` holds rules for one kind of file or one kind of work each: the
authorities on style in order, and only what no tool checks. Claude Code loads
the matching one when it opens a file. Before you write such a file through a
shell command, read it yourself. Where rules and authorities are silent, match
the surrounding file.

A file there that says that it belongs to the template is not edited here, and
neither is anything in `scripts/harness/`. A change belongs in the template.

### Research

The surveys behind the template's rules and tools are in
[nebula](https://github.com/palebluedot4/nebula/tree/main/docs/research). Look
there before you research a tool or a convention. What matters only to this project
goes in `docs/research/`: read `.claude/rules/research.md` before you write there.
What other projects need too belongs in nebula, which everyone can read.
Show the user the text of an issue for it, with no private name and no fact about
this project, its users or its data, and open it only when they agree.

### Exceptions to the checks

A check can be wrong for this project, for example where somebody else decides a name.
Then say which exception you would make, and make it once the user agrees. Keep it
narrow: one line before one directory, and that before the whole project. Write the
reason beside it. For one line, use the comment that the tool has for it, naming the
rule. For more, an update keeps what is in these places:

- Go: `.golangci.yml`, where its examples are.
- Markdown: a `.markdownlint.jsonc` in the directory, which extends the one at the root.
- Formatting: `.prettierignore`, or `.prettierrc.yaml` for an option of your own
  files, but not for Go and shell, which Prettier does not format.
- A whole check: `project.mk`, as in
  `CHECKS := $(filter-out markdown-lint,$(CHECKS))`. The format hook does not read this,
  and still runs its tools on each file that Claude edits. Nor does CI for
  `workflow-lint`.

### Departures

Rules of the template that do not apply here, by ID and with the reason. This
list wins.

- **GB-5**, for `-s -w` in the `Dockerfile`: they make the program 31% smaller, and
  `make govulncheck` reads the source, so it loses nothing. A vulnerability scan of the
  image, or a debugger attached to it, would change this (`docs/research/go-build.md`).

## Working

- Before calling a change finished, use the `review-change` skill. It picks the
  level, and for a small change that is no review.
  Also important in this project: what an endpoint accepts or answers, a lifetime,
  an entry in `docs/requirements/`, and a result accepted in `conformance/`.
- In a pull request, push once the review's fixes are done and not after each round:
  every push runs the conformance suite. Answer each thread before you resolve it.
- Before a run with nobody watching, write an ExecPlan: `docs/exec-plans/PLANS.md`.
- Issues and specs are GitHub issues: `docs/agents/issue-tracker.md`. The triage
  labels are in `docs/agents/triage-labels.md`. `gh api` runs in the sandbox, which
  cannot reach GitHub, so give the user the command.
- `docs/harness.md` says why each control on this work exists. Read it before you
  change one.
- Your sandbox cannot write some tracked files, such as those in `.claude/hooks/` and
  `scripts/harness/`: `docs/harness.md` names them. A `git switch` or `git rebase` that
  changes one leaves the old file there, and says "unable to unlink". So ask the user to
  run it, and never commit such a leftover.

## Dependencies

- Before you add or update a package, tool, action, skill or plugin, read
  `.claude/rules/dependencies.md`. It does not load by itself for a command.
- Where the standard library does not cover a need, a `golang.org/x` package that fits
  comes first, but not `x/exp`; then the most widely endorsed one, with the evidence in
  `docs/research/`.
- Routine updates need no question.
- Besides npm packages and the tools that the template pins, Dependabot does not see two
  things. The `go` line goes up in all three `go.mod` files together with the `golang`
  image. The conformance suite's images go up together with the scripts that
  `conformance/runner/Dockerfile` fetches.
- Held versions: PostgreSQL stays on 18, MongoDB on the version that the conformance
  suite names, and the runner's Python on its minor version.

## Commits

- Conventional Commits, without a scope: `fix: correct a link`.
- A body says why, when the title and the diff do not show it. Otherwise leave it
  out.
- No line credits an AI or a co-author: whoever commits a change answers for it.
- American English, as in the Go standard library and OAuth's own names. `make spell`
  catches common British spellings, not all of them.
- Every claim in a commit message or a document is literally true. "Passes the OpenID
  conformance suite for Basic OP" is a claim; "certified" or "compliant" is not, until
  it is.
