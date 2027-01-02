# AGENTS.md

pulsar is an OpenID Provider in Go. A person reviews the output as if a person wrote
it, and has to explain every line.

This file is a map. Detail lives in the files it names, and what pulsar
implements in `README.md`.

## Boundaries

- **Scale:** a reference implementation with one maintainer, which nobody runs in
  production. Size every design to this, and say what growth would change the choice.
- Ask before you push, publish, deploy, pay for anything, turn on a metered service
  or make an exception to a check.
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
- `docs/adr/` holds decisions, `docs/research/` the dated surveys they cite, and
  `GLOSSARY.md` the terms. `docs/agents/domain.md` says how to use them.
- `.claude/skills/right-sizing/` is the one skill written here; `evals/` says how it
  is measured.

## Read first

Claude Code loads a rule by itself when it opens a file that the rule is about. A
command such as `go get` opens none, and other agents load no rule. So read the file
yourself before you:

- add or propose a feature, an endpoint or a setting: `docs/scope.md`, which lists what
  pulsar leaves out on purpose, and until when
- add or change a requirement: `docs/requirements/README.md`
- release a version, or write its notes: `.claude/skills/release/SKILL.md`. Here,
  also run `make fuzz` before the tag
- add or update a package, tool, action, skill or plugin: `.claude/rules/dependencies.md`,
  then Dependencies below
- make an exception to a check: `.claude/rules/exceptions.md`
- write a skill: `.claude/rules/skills.md`
- set up or change what other projects have too, such as CI, the Dockerfile or the GitHub
  page: `.claude/rules/shared-surveys.md`, which names the survey to read
- research a tool or a convention: `.claude/rules/research.md`
- write a README: `.claude/rules/readme.md`
- write any other file through a shell command: its rule in `.claude/rules/`
- change a hook, a permission or another control: `docs/harness.md`
- open or triage an issue, or write a spec: `docs/agents/issue-tracker.md` and
  `docs/agents/triage-labels.md`
- start a run with nobody watching: `docs/exec-plans/PLANS.md`, for the plan it needs

Where rules and authorities are silent, match the surrounding file. What says that it
belongs to the template, and `scripts/harness/`, is not edited here: a change belongs in
the template.

## Requirements and tests

An entry in `docs/requirements/` quotes its source clause:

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

## Dependencies

- Where the standard library does not cover a need, a `golang.org/x` package that fits
  comes first, but not `x/exp`; then the most widely endorsed one, with the evidence in
  `docs/research/`.
- Besides npm packages and the tools that the template pins, Dependabot does not see two
  things. The `go` line goes up in all three `go.mod` files together with the `golang`
  image. The conformance suite's images go up together with the scripts that
  `conformance/runner/Dockerfile` fetches.
- Held versions: PostgreSQL stays on 18, MongoDB on the version that the conformance
  suite names, and the runner's Python on its minor version.

## Working

- Before calling a change finished, use the `review-change` skill. These count as
  important here too: what an endpoint accepts or answers, a lifetime, an entry in
  `docs/requirements/`, and a result accepted in `conformance/`.
- In a pull request, push once the review's fixes are done and not after each round:
  every push runs the conformance suite. Answer each thread before you resolve it.
- Your sandbox cannot write some tracked files, such as those in `.claude/hooks/` and
  `scripts/harness/`: `docs/harness.md` names them. Ask the user to run a `git switch` or
  `git rebase` that changes one: in the sandbox it says "unable to unlink" and leaves the
  old file there, which you never commit.
- The sandbox cannot reach GitHub either. A `gh` command that `.claude/settings.json`
  does not list under `excludedCommands`, such as `gh api`, is for the user to run.
- Every claim in a commit message, a release or a document is literally true. Open its
  source; if you find none, say so. "Passes the OpenID conformance suite for Basic OP" is
  a claim; "certified" or "compliant" is not, until it is.
- Conventional Commits, without a scope: `fix: correct a link`. The hook checks the
  form. A body says why, when the title and the diff do not show it.
- No line credits an AI or a co-author: whoever commits a change answers for it.
- American English, as in the Go standard library and OAuth's own names. `make spell`
  catches common British spellings, not all of them.

## Departures

Rules of the template that do not apply here, by ID and with the reason. This
list wins.

- **GB-5**, for `-s -w` in the `Dockerfile`: they make the program 31% smaller, and
  `make govulncheck` reads the source, so it loses nothing. A vulnerability scan of the
  image, or a debugger attached to it, would change this (`docs/research/go-build.md`).
