---
checked: 2026-12-23
look_by: 2027-07-01
decides:
  - AGENTS.md
  - project.mk
watches: go
---

# Testing: the mix, its determinism, and what it does not show

Surveyed 2026-12-23. It asked whether pulsar's tests are what current
practice recommends for a Go server of this kind, built by agents, and what
was missing: the mix of tests, determinism, concurrency and failure tests,
fuzzing, coverage, requirement traceability, and tests that agents write.
Mutation testing, evals and AI practice have their own surveys
([mutation-testing-tools.md](mutation-testing-tools.md),
[evals.md](evals.md), [ai-development.md](ai-development.md)). #122, #125 and
#129 decided what to take from it.

pulsar was read at `452d652`, and what is said and counted of it is of that
commit unless a later issue is named. The guidance is the documentation shipped
with Go 1.27.5, go.dev, Go Test Comments at `golang/wiki` `1fbe55b`, Google's Go
style guide at `c0dac57`, and Google's _Software Engineering at Google_. Five
providers were read in source at their latest release tags: Dex `v2.46.1`, Ory
Hydra `v26.2.0`, Zitadel `v4.23.2`, Authelia `v4.39.28` and node-oidc-provider
`v9.16.3`. Measurements were made on 2026-12-23 on a copy of `452d652`, with Go
1.27.5 on 12 cores and the shared PostgreSQL 17.2 at its default of 100
connections. Anything not confirmed is marked **UNVERIFIED**.

## What is in force

- **The mix stays:** most tests call the server's `http.Handler` against a
  real PostgreSQL, with a database for each test and no mock of it, and
  `make conformance` and `make examples` go over the wire. More unit tests
  would repeat what the handler tests show.
- **`synctest` with real connections, `-race -shuffle=on`, no retries**, and
  `repocheck` for traceability.
- **Database failures in `internal/login` are tested** (#122), and mutation
  testing covers `internal/login` and `internal/guessing` too (#125).
- **`make fuzz`** runs the three fuzz targets by hand, a minute each (#125).
- **Races are tested by holding a lock**, and a run drops test databases over
  a day old (#129). `make db` starts a PostgreSQL with 300 connections.
- **No coverage gate, no Duvet, no gate on weakened tests, no scheduled
  fuzzing.** The reasons are below.

## The mix

Google's book gives "around 80%" unit, 15% integration and 5% end-to-end
tests, as "a very rough guideline"
([chapter 11](https://abseil.io/resources/swe-book/html/ch11.html)). By that
count pulsar is upside down: of 240 test functions, 154 are in
`internal/server`. The reason for a pyramid is that larger tests are slower
and flakier; here the whole suite takes about 25 seconds with the race
detector.

Other guidance favors what pulsar does:

- "our first choice for tests is to use the real implementations of the
  system under test's dependencies"; a real one "is preferred if it is fast,
  deterministic, and has simple dependencies"
  ([chapter 13](https://abseil.io/resources/swe-book/html/ch13.html)).
- Google's Go guide says to "prefer using the real underlying transport"
  between components
  ([Use real transports](https://google.github.io/styleguide/go/best-practices#use-real-transports)).
  Calling the handler directly stops one step short of that, because a
  listener blocked in the network would stop a bubble's clock
  (`internal/signing/rotation_test.go`). `cmd/pulsar`, the conformance suite
  and the examples cover the rest.

The five providers differ:

- **Dex:** `httptest.NewServer` over in-memory storage, and one storage test
  suite run on each backend
  ([`storage/conformance`](https://github.com/dexidp/dex/tree/v2.46.1/storage/conformance)).
- **Ory Hydra:** many tests per package, over SQLite by default; 44 of 190
  test files use generated mocks; no `-race` in CI
  ([`ci.yaml`](https://github.com/ory/hydra/blob/v26.2.0/.github/workflows/ci.yaml)).
- **Zitadel:** integration tests against a running server built with `-race`;
  `go-sqlmock` in 22 unit test files
  ([`apps/api/project.json`](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/api/project.json)).
- **Authelia:** unit tests with mocks (56 of 358 test files), and browser
  suites in Compose, retried up to twice
  ([`e2etests.sh`](https://github.com/authelia/authelia/blob/v4.39.28/.buildkite/steps/e2etests.sh)).
- **node-oidc-provider:** almost all over HTTP against a mounted provider,
  with an in-memory adapter
  ([`test/`](https://github.com/panva/node-oidc-provider/tree/v9.16.3/test)).

File counts are of `_test.go` files that import the mock library. pulsar's
shape is closest to node-oidc-provider's, whose package names a single
author, with a real database added.

## Determinism

**Clocks.** The `synctest` documentation advises "Avoid using the network.
Use a fake network implementation as needed", because a goroutine blocked on
I/O is not durably blocked, and the Go blog says such tests "usually cannot
use real network connections"
([Testing Time](https://go.dev/blog/testing-time)). pulsar departs from
this: its bubbles hold a pool of real PostgreSQL connections. It works
because time stands still while a query is in flight, which is what the
tests want, and the hazards met so far are written down where they apply
(`postgrestest.ResolveHost`). A fake database would lose more.

**`-count=1`** is right, and is Go's "idiomatic way to disable test caching
explicitly" (`go help test`): the cache cannot see a change in PostgreSQL. Since
January 2027 `make test` passes `-shuffle=on` instead, which also disables it, as it is
not among the flags that `go help test` lists as cacheable.

**`-shuffle`** is off by default. None of the four Go projects turns it on in
the files read, and six shuffled passes of pulsar's suite succeeded. With a
database for each test and `t.Parallel` nearly everywhere it can find little.
The survey suggested it as optional; `make test` passes it since January 2027, as the
template does.

**The race detector** "only finds races that happen at runtime"
([article](https://go.dev/doc/articles/race_detector)). It finds unsynchronized
memory, not two requests that both redeem a code; those need the tests in
the next section.

**Flaky tests.** Google reports a flaky rate of about 0.15% and says that
near 1% "the tests begin to lose value" (chapter 11). Authelia and
node-oidc-provider answer flakes with automatic retries, for their browser
and conformance suites. pulsar retries nothing, which keeps a flake visible.
Its one known source of flakes is the connection limit. At the default of
100, one run of the suite peaked at 71 to 74 connections and passed, while
runs with `-race -shuffle=on -count=5` failed in several packages with
SQLSTATE 53300; with `-count=3 -p 1` it passed. Connections were counted
about ten times a second, so a peak may have been missed. The failures do
not look like one cause: in one run a concurrency test reported statuses
`401: 3, 500: 4` where it wanted `401: 7`. An agent could spend a session on
that, or loosen the test.

## Concurrency and failure

No Go guidance found prescribes a method for races between requests. pulsar
uses two:

1. **Many at once, then count.** Eight requests redeem one code, refresh
   token or client assertion; exactly one may succeed. Dex makes 100
   updates of one refresh token at once and checks that none is lost
   ([`transactions.go`](https://github.com/dexidp/dex/blob/v2.46.1/storage/conformance/transactions.go)).
   It passes by luck if the requests never overlap, so since #129 a lock
   holds pulsar's eight until all of them wait for it.
2. **Force the order.** `serveWhileLocked` holds a row in the test's own
   transaction, waits until PostgreSQL reports a backend waiting on a lock,
   then commits. This one is deterministic. No equivalent was seen in the
   tests read of the five projects. #122 tests Login Sessions this way.

For failures, Google's book says to "write automated tests that simulate
common kinds of failures" (chapter 11, "Testing for Failure"). `FailOn`, a
trigger that raises, and `Hold`, a lock held past `lock_timeout`, make
PostgreSQL itself fail at one step. Zitadel's `go-sqlmock` and Authelia's
mocks return an error instead, which does not show what PostgreSQL does to
the rest of the transaction.

Still missing are tests of **a connection lost mid-request** and of **a
database that does not answer**. `FailOn` and `Hold` cover a statement that
fails, not a session that ends (`pg_terminate_backend`) or a query that hangs
with no `lock_timeout`, which production does not set. What should happen in
the second case depends on the timeouts that
[connection-pool.md](connection-pool.md) discusses.

## Fuzzing

Go's security practices recommend fuzzing
([best practices](https://go.dev/doc/security/best-practices)), and its
documentation leaves the time to the project: "it is up to you to decide how
long to run fuzzing" ([Go Fuzzing](https://go.dev/doc/security/fuzz/)). A
failing input is written to `testdata/fuzz`, to be committed as a regression
test. `-fuzz` takes one target in one package at a time, so three targets
are three commands.

- **OSS-Fuzz** accepts a project with "a significant user base and/or"
  one "critical to the global IT infrastructure"
  ([criteria](https://google.github.io/oss-fuzz/getting-started/accepting-new-projects/)).
  pulsar is neither.
- **ClusterFuzzLite** runs in a project's own CI, but its Go support is for
  the older go-fuzz form, "in the libFuzzer compatible mode only"
  ([Go integration](https://google.github.io/clusterfuzzlite/build-integration/go-lang/)),
  and the repository's last commit is from 2026-02-12.
- **The peers:** Dex and Hydra have no Go fuzz target, Zitadel three and
  Authelia four. None passes `-fuzz` in the CI files read.

Each target was run for 60 seconds with four workers and without the race
detector: 5.8 million inputs for `FuzzParse`, 1.5 million for
`FuzzAuthorizationRequest` and 0.8 million for `FuzzClientAssertion`. None
failed. That is weak evidence of absence, but the inputs these targets reach
are mostly parsed by the standard library and go-jose, not by pulsar. So
they are run by hand, not on a schedule.

## Coverage

Google's advice is to use it and not to trust it: a high number "does not
guarantee high quality in the test coverage", the value is "to highlight not
what's covered, but what's not covered", and a better technique to judge
assertions is mutation testing
([Code Coverage Best Practices](https://testing.googleblog.com/2020/08/code-coverage-best-practices.html)).
The same post does favor gating on it, and calls 90% "exemplary". Chapter 11
warns that a target becomes a ceiling, and that larger tests inflate the
number, which applies to pulsar's. Of the peers, Authelia fails a pull
request on it
([`.codecov.yml`](https://github.com/authelia/authelia/blob/v4.39.28/.codecov.yml)),
and Hydra and Zitadel upload it.

Measured with `-coverpkg` over `cmd` and `internal`, so that a test counts
for every package it runs: 93.0% of statements. Without `-coverpkg`,
`internal/oidc` shows 1.9%, so Go's default number is meaningless for this
layout. Coverage and mutation testing find different things. `internal/oidc`
had 96.2% coverage and a mutation score of 76.80% (2026-11-11, before #97's
tests), since coverage cannot tell that a covered line is unchecked. But in
under a minute coverage found the untested failures of `internal/login`,
which mutation testing, run only on the packages someone chose, had never
looked at.

So there is no gate or badge. The uncovered lines are worth a look, with
`-coverpkg`, when a package is finished or before a mutation run.

## Requirement traceability

This is recognized practice, mostly in safety-critical software: NASA's
handbook requires traces in both directions between requirements and
verification, for most classes of software
([SWE-052](https://swehb.nasa.gov/display/SWEHBVD/SWE-052+-+Bidirectional+Traceability)).
For protocols the closest match is AWS's
[Duvet](https://github.com/awslabs/duvet) (`v0.4.2`), "A requirements
traceability tool": comments quote the RFC's sentence beside the code and
beside the test. None of the five providers was seen to do it.

pulsar's version traces requirement to test and back. It does not show:

- **that the test checks the requirement.** A comment on an unrelated test
  passes. Mutation testing is the control for this, on the packages it
  covers.
- **that the clause list is complete.** A MUST nobody copied into
  `docs/requirements/` is invisible. The conformance suite and review are the
  only checks. #123 has since read seven specifications against their files,
  once and by hand. Duvet extracts the normative sentences from the
  specification itself, which is the part of it pulsar lacks.
- **where the requirement is implemented.** Duvet also links the code.
- **that the test still exists in strength.** 110 of the IDs, 265 then, were
  cited only once, so deleting that citation fails the gate; for the others,
  one of several tests can go unnoticed.

Duvet was rejected all the same: it would replace a working check of about
150 lines with a Rust tool, for the sake of finding clauses never listed.

## Tests written by agents

[ai-development.md](ai-development.md) has the main evidence. Added here,
each from its abstract:

- Of 86,156 test-file patches in agents' pull requests, "80.2% of test
  patches contain weak or no explicit oracle signals"
  ([arXiv 2606.18168](https://arxiv.org/abs/2606.18168), 2026-06-16). The
  measure is syntactic.
- Agents add mocks in 36% of their commits against 26% for others; the
  authors note such tests may be "less effective at validating real
  interactions"
  ([arXiv 2602.00409](https://arxiv.org/abs/2602.00409), 2026-01-30; no Go
  repositories).
- Tampering is real when a task is hard or impossible: ImpossibleBench
  records agents from "simple test modification to complex operator
  overloading" ([arXiv 2510.20270](https://arxiv.org/abs/2510.20270)), and
  EvilGenie saw "explicit reward hacking by both Codex and Claude Code"
  ([arXiv 2511.21654](https://arxiv.org/abs/2511.21654)). Neither measures
  how often it happens in ordinary work.

What answers each risk in pulsar:

- **A test that asserts little:** mutation testing, by hand, and `cmp.Diff`
  on whole responses.
- **A mock that agrees with the code:** no database mock.
- **A test weakened or deleted:** `AGENTS.md`'s rule, `repocheck` for a last
  citation, and review of each diff. A weakened assertion under a kept
  citation is visible only in review. A gate for this was rejected: no such
  failure is recorded in `docs/harness.md`, whose rule is to wait for one.
- **Code and test wrong together:** the conformance suite and `go-oidc` in
  the examples, neither written here. This matters most, and is where pulsar
  is ahead of what the studies describe.

## What would change this

- **The mix:** a suite too slow for the Stop hook.
- **Scheduled fuzzing:** a parser written here by hand, or a first real
  finding, would justify a weekly job.
- **A coverage gate:** a second contributor, whose tests the maintainer does
  not read in full.
- **A gate on weakened tests:** a recorded failure.
