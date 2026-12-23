# AGENTS.md

pulsar is an OpenID Provider in Go. The provider is the artifact; the subject
is the method: agents build it, under a harness in which every control names
the evidence behind it. Output is reviewed as if a person wrote it, by a
person who will have to explain every line.

This file is a map. Detail lives where it is linked.

## Commands

| Command            | What it does                                                                                                                                                                                                                                                           |
| ------------------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `make check`       | Tidy, stale generated query code, the Dockerfile's Go release, lint and formatting, spelling, requirement traceability, workflow lint, tests against PostgreSQL at `PULSAR_TEST_DATABASE_URL`. Runs when an agent stops, unless that working tree was already checked. |
| `make verify`      | `check`, plus reachable vulnerabilities and a build. CI runs this.                                                                                                                                                                                                     |
| `make fmt`         | Formats Go, Markdown, YAML, JSON and shell in place.                                                                                                                                                                                                                   |
| `make conformance` | The OpenID conformance suite's Config OP, Basic OP, Form Post Basic and RP-Initiated Logout plans against pulsar, in Docker Compose. CI runs it too. It cannot reach Docker inside the sandbox; ask the maintainer to run it.                                          |
| `make examples`    | The examples' tests against pulsar in Docker Compose. CI runs it too. It cannot reach Docker inside the sandbox; ask the maintainer to run it.                                                                                                                         |

Work is not done until `make verify` passes. Run `make help` for the rest.
Tools are installed by `make setup`, which the maintainer runs outside the
sandbox; if one is missing, say so rather than installing it.

## Where things live

| Path                                                              | Contents                                                                                                     |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| `cmd/pulsar/`                                                     | `main` and `run`; wiring, signals, shutdown. Tests drive `run`.                                              |
| `internal/`                                                       | Packages split by domain, never by layer, never `util`.                                                      |
| `internal/cmd/`                                                   | Repository tools, e.g. `repocheck`.                                                                          |
| `internal/harness/`                                               | Tests for the harness scripts: the Claude Code hooks, the commit check, the plugin setup, the mutant runner. |
| `plugins/`                                                        | Skills packaged as plugins, each with its eval cases and `results.md`.                                       |
| `conformance/`                                                    | The conformance suite's stack, configuration and expected results; see its README.                           |
| `tools/go.mod`, `package.json`                                    | Pinned Go and Node tools for the gates.                                                                      |
| `examples/`                                                       | Consumers, a separate Go module that must not require pulsar; they reach it over the wire.                   |
| `docs/behavior.md`, `docs/configuration.md`, `docs/operations.md` | What each endpoint does; the settings and registry; how to run it. The README links here.                    |
| `docs/research/`                                                  | Dated surveys with sources. Decisions cite them.                                                             |
| `docs/adr/`                                                       | Decisions, written through `/grill-with-docs`.                                                               |
| `docs/requirements/`                                              | Requirement IDs, see below.                                                                                  |
| `docs/exec-plans/`                                                | Plans for unattended runs; format in `docs/exec-plans/PLANS.md`.                                             |
| `docs/harness.md`                                                 | Every control in this harness, why it exists, and its evidence.                                              |
| `docs/mutation-testing.md`                                        | How `make mutation` measures test strength, and the scores recorded.                                         |
| `evals/`                                                          | How evals are run. Skill evals live with each plugin.                                                        |
| `docs/agents/`                                                    | Configuration read by the engineering skills.                                                                |

## Requirements and tests

A requirement in scope gets an ID in `docs/requirements/`, quoting its source
clause. `docs/requirements/README.md` says which clauses get one:

```markdown
- REQ-PKCE-4 (RFC 7636 §4.6): If the values are not equal, an error response
  indicating "invalid_grant" MUST be returned.
```

A test cites the IDs it proves in a comment. `repocheck` fails the gate on an
ID no test cites, or a citation of an ID that does not exist. Never weaken or
delete a test to make it pass; if a requirement is wrong, say so and stop.

## Authorities

Where they disagree, the higher one wins. A deliberate departure is
recorded: in an ADR when it is hard to reverse, otherwise beside the thing
it changes (sandbox settings, for example, in `docs/harness.md`).

- **Behavior:** the specifications in scope, with RFC 9700 as the security
  baseline. Security work traces to a clause, not to an imagined attack.
- **Go:** the language spec, `gofmt`, `go vet` and `go fix`; then Effective
  Go; Go Code Review Comments; Go Test Comments; go.dev/doc/comment; then the
  Google Go Style Guide (Guide, then Decisions, then Best Practices).
- **Terraform:** HashiCorp's style guide and standard module structure.
- **How agents work here:** Anthropic and OpenAI guidance first, then Google,
  then AWS. Sources are in `docs/research/ai-development.md`.

## Conventions a tool does not fully check

- American English, as in the Go standard library and OAuth's own names.
  `make spell` catches common British spellings, not all of them.
- Tests are table-driven with `t.Run` where cases share a shape, and
  sequential scenarios where each step depends on the last. They compare with
  `cmp.Diff` and report `Func(args) = got, want`. Clocks use
  `testing/synctest`; key generation uses
  `testing/cryptotest.SetGlobalRandom`. Integration tests use a real
  PostgreSQL, never a mock.
- OAuth and OpenID endpoints answer errors in the form their specification
  defines (RFC 6749 §5.2), not RFC 9457.
- Dependencies: the standard library when it covers the need; otherwise the
  most widely endorsed package, with the evidence in `docs/research/`.
- Every claim in a README, doc, commit or PR is literally true. "Passes the
  OpenID conformance suite for Basic OP" is a claim; "certified" or
  "compliant" is not, until it is.
- Commits follow Conventional Commits. A `TODO` names its issue: `TODO(#12)`.

## Before a pull request

1. Review the diff against its spec with `/mattpocock-skills:code-review`.
2. Commit, then run `/security-review`; it reviews committed changes only.
3. Open the pull request, then review it with the review bundled with
   Claude Code: `/code-review high --comment <number>`. Fix each finding or
   reply why not, push, and resolve its thread.
4. If it reported an Important finding, do the same with
   `/code-review medium`, then with `/code-review low` until a review
   reports no Important finding, at most three times. If the third `low`
   still reports one, stop and ask the maintainer.
5. Keep a "Reviews" section in the pull request's description: for each
   review run, how many findings it reported, how many were fixed and how
   many were not changed, and why. Update it after each run. The maintainer
   adds the time they spent reviewing before merging.

## Unattended runs

Before running without a human in the loop, write an ExecPlan
(`docs/exec-plans/PLANS.md`) that answers: what does done look like; how is
it checked; what may be touched; what stops it (`--max-turns`,
`--max-budget-usd`); who signs off. Its Outcomes section records turns, cost,
result and human review time.

## Deliberately not doing

| Not doing                                                                                  | Until                                                                                                                                                                                                                                                                     |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Using this provider in production                                                          | Never; it is a reference implementation.                                                                                                                                                                                                                                  |
| Sign-up, password reset, MFA, social login, SAML, admin UI                                 | Never; no authoritative spec, so no objective done.                                                                                                                                                                                                                       |
| Implicit and hybrid flows, front-channel logout, session management                        | Never; discouraged by RFC 9700 or fragile in current browsers.                                                                                                                                                                                                            |
| A page where an End-User reviews and withdraws what they allowed                           | A consumer needs one; it departs, deliberately, from OpenID Connect Core §16.18's SHOULD, see `docs/requirements/openid-connect-core-1.0.md`.                                                                                                                             |
| Dynamic Client Registration                                                                | MCP deprecated it for Client ID Metadata Documents.                                                                                                                                                                                                                       |
| FAPI 2.0: PAR, DPoP, mTLS                                                                  | Never; it needs PAR and sender-constrained tokens, a large addition beyond the Basic OP profile. Not sender-constraining access tokens departs, deliberately, from RFC 9700 §2.2.1's SHOULD: a leaked access token is usable until it expires, at most ten minutes later. |
| Introspection (RFC 7662)                                                                   | A consumer in `examples/` needs one; access tokens are JWTs that Resource Servers verify themselves, including those issued to the worker.                                                                                                                                |
| Signing with ES256 or EdDSA beside RS256                                                   | A consumer needs one, and for EdDSA, go-jose supports `Ed25519`; OpenID Connect Core §15.1 and RFC 9068 §2.1 require only RS256, and RFC 9864 deprecates `EdDSA` for `Ed25519`, which go-jose can neither sign nor verify; see `docs/research/signing-algorithms.md`.     |
| Back-Channel Logout                                                                        | A Client must learn of a logout without the browser; it needs `sid` and calls from the OP to every Client.                                                                                                                                                                |
| Client ID Metadata Documents, token exchange (RFC 8693), MCP authorization beyond RFC 8707 | A consumer needs one; Client ID Metadata Documents also depart from ADR 0001's static registry.                                                                                                                                                                           |
| Custom skills, subagents or hooks beyond `docs/harness.md`                                 | A recorded failure calls for one, and an eval (a skill or subagent) or a test (a hook) checks it.                                                                                                                                                                         |
| Ablation of harness controls (with and without each)                                       | A control's value is disputed and its named evidence cannot settle it; see `docs/research/evals.md`.                                                                                                                                                                      |
| obra/superpowers                                                                           | Its always-on prompt conflicts with lean context; see `docs/research/ai-development.md`.                                                                                                                                                                                  |
| A second vendor's model for review                                                         | Calibration shows a systematic blind spot.                                                                                                                                                                                                                                |
| Agents running in CI                                                                       | #1.                                                                                                                                                                                                                                                                       |

## Agent skills

### Issue tracker

Issues and specs live in this repo's GitHub Issues. See
`docs/agents/issue-tracker.md`.

### Triage labels

The five canonical triage roles use their default label names. See
`docs/agents/triage-labels.md`.

### Domain docs

Single-context: `GLOSSARY.md` and `docs/adr/` at the repo root. See
`docs/agents/domain.md`.
