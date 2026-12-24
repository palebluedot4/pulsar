# Testing: the mix, its determinism, and what it does not show

Surveyed 2026-12-23. It asks whether pulsar's tests are what current
practice recommends for a Go server of this kind, built by agents, and what
is missing: the mix of tests, determinism, concurrency and failure tests,
fuzzing, coverage, requirement traceability, and tests that agents write.
Mutation testing, evals and AI practice have their own surveys
([mutation-testing-tools.md](mutation-testing-tools.md),
[evals.md](evals.md), [ai-development.md](ai-development.md)) and are linked
rather than repeated. #122 took up the missing tests of `internal/login`;
#125 added `make fuzz` and settled which packages mutation testing covers by
default, and #129 changed the tests' database and the tests of races.

pulsar was read at `452d652`, and what is said and counted of it is of that
commit unless a later issue is named. The guidance is the documentation shipped
with Go 1.27.5, go.dev, Go Test Comments at `golang/wiki` `1fbe55b`, Google's Go
style guide at `c0dac57`, and Google's _Software Engineering at Google_. Five
providers were read in source at their latest release tags: Dex `v2.46.1`, Ory
Hydra `v26.2.0`, Zitadel `v4.23.2`, Authelia `v4.39.28` and node-oidc-provider
`v9.16.3`. Measurements were made on 2026-12-23 on a copy of `452d652`, with Go
1.27.5 on 12 cores and the shared PostgreSQL 17.2 at its default of 100
connections. Anything not confirmed is marked **UNVERIFIED**.

## What pulsar has today

- **240 test functions, 154 of them in `internal/server`.** Those call the
  server's `http.Handler` with an `httptest.ResponseRecorder`, against a real
  PostgreSQL. They speak HTTP requests and responses, but open no socket.
  `cmd/pulsar`'s tests drive `run` with a real listener. `internal/oidc` has
  two tests of its own and `internal/login` none.
- **Over the wire:** `make conformance` and `make examples`, both required
  in CI.
- **A database for each test**, cloned from a migrated template
  (`internal/postgres/postgrestest`), and no mock of it.
- **Clocks** under `testing/synctest` in 16 test files.
- **`make test`** is `go test -race -count=1 ./...`. In pulsar's own module
  every top-level test calls `t.Parallel` except one that sets environment
  variables and one that uses `cryptotest.SetGlobalRandom`, neither of which
  may be parallel. No test is skipped.
- **Three fuzz targets:** `FuzzParse` (the registry file),
  `FuzzAuthorizationRequest` and `FuzzClientAssertion`. No Makefile target
  or workflow passes `-fuzz`, so only their seeds run.
- **Coverage** is not measured. **Mutation testing** is run by hand over
  `internal/oidc`, `internal/registry` and `internal/signing`
  (`docs/mutation-testing.md`).
- **`repocheck`** fails the gate unless each of the 265 requirement IDs, 318
  since #123, is cited by a test.

## The mix

Google's book gives "around 80%" unit, 15% integration and 5% end-to-end
tests, as "a very rough guideline"
([chapter 11](https://abseil.io/resources/swe-book/html/ch11.html)). By that
count pulsar is upside down. The same chapter sorts tests by what they may
touch, and a test that uses a database on `localhost` is a medium one. The
reason for a pyramid is that larger tests are slower and flakier; here the
whole suite takes about 25 seconds with the race detector.

Other guidance favors what pulsar does:

- "our first choice for tests is to use the real implementations of the
  system under test's dependencies"; a real one "is preferred if it is fast,
  deterministic, and has simple dependencies"
  ([chapter 13](https://abseil.io/resources/swe-book/html/ch13.html)).
- Google's Go guide says to "prefer using the real underlying transport"
  between components
  ([Use real transports](https://google.github.io/styleguide/go/best-practices#use-real-transports)).
  Calling the handler directly stops one step short of that. The reason is
  recorded in `internal/signing/rotation_test.go`: a listener blocked in the
  network would stop a bubble's clock. `cmd/pulsar`, the conformance suite
  and the examples cover the rest.
- Go Test Comments prescribes `cmp`, tables, and messages that name function
  and input, not a mix; the `AGENTS.md` conventions follow it.

What the five providers do:

| Provider           | Protocol tests                                                                     | Database                                                             | In CI                                                                                 |
| ------------------ | ---------------------------------------------------------------------------------- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| Dex                | `httptest.NewServer` over in-memory storage                                        | One storage test suite run on each backend, PostgreSQL and MySQL too | `-race`; conformance by a script for a person to run                                  |
| Ory Hydra          | Many per package, over SQLite by default; 44 of 190 test files use generated mocks | PostgreSQL, MySQL and CockroachDB unless `-short`                    | Conformance; end-to-end; coverage uploaded; no `-race`                                |
| Zitadel            | Integration tests against a running server built with `-race`; the rest unit tests | Real in integration tests; `go-sqlmock` in 22 unit test files        | `-race`; coverage uploaded; no conformance run found                                  |
| Authelia           | Unit tests with mocks (56 of 358 test files); browser suites in Compose            | Mocked in unit tests; real in suites                                 | `-race`; conformance as a suite; coverage gated; suites retried up to twice           |
| node-oidc-provider | Almost all over HTTP against a mounted provider                                    | In-memory adapter                                                    | The suite again mounted in four frameworks; conformance, retried once; property tests |

Sources: each repository at its tag, in its CI configuration and test tree:
Dex
[`ci.yaml`](https://github.com/dexidp/dex/blob/v2.46.1/.github/workflows/ci.yaml)
and
[`storage/conformance`](https://github.com/dexidp/dex/tree/v2.46.1/storage/conformance);
Hydra
[`ci.yaml`](https://github.com/ory/hydra/blob/v26.2.0/.github/workflows/ci.yaml);
Zitadel
[`apps/api/project.json`](https://github.com/zitadel/zitadel/blob/v4.23.2/apps/api/project.json);
Authelia
[`e2etests.sh`](https://github.com/authelia/authelia/blob/v4.39.28/.buildkite/steps/e2etests.sh);
node-oidc-provider
[`test/`](https://github.com/panva/node-oidc-provider/tree/v9.16.3/test) and
[`conformance.yml`](https://github.com/panva/node-oidc-provider/blob/v9.16.3/.github/workflows/conformance.yml).
File counts are of `_test.go` files that import the mock library.

pulsar's shape is closest to node-oidc-provider's, whose package names a
single author, with a real database added. None of the four Go projects
imports `testing/synctest`; Dex passes a `now` function instead.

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

One hazard was not handled until #129. `startReplica` in
`internal/signing/rotation_test.go` opened its pool, then loaded the keys, and
registered the cleanup that closes the pool only after that. When loading
failed, the pool's goroutine outlived the bubble and `synctest` panicked with
"deadlock: main bubble goroutine has exited but blocked goroutines remain".
That ended the test binary, hid the real error among goroutine dumps, and
left the other tests' databases behind. It happened twice in the runs
below.

**`-count=1`** is right, and is Go's "idiomatic way to disable test caching
explicitly" (`go help test`): the cache cannot see a change in PostgreSQL.
Zitadel disables caching for the same kind of reason.

**`-shuffle`** is off by default and prints its seed when on
(`go help testflag`). None of the four Go projects turns it on in the files
read. Six shuffled passes of pulsar's suite succeeded. With a database for
each test and `t.Parallel` nearly everywhere it can find little, but it
costs nothing.

**The race detector** "only finds races that happen at runtime"
([article](https://go.dev/doc/articles/race_detector)). It finds unsynchronized
memory, not two requests that both redeem a code; those need the tests in
the next section.

**Flaky tests.** Google reports a flaky rate of about 0.15% and says that
near 1% "the tests begin to lose value" (chapter 11). Authelia and
node-oidc-provider answer flakes with automatic retries, for their browser
and conformance suites. pulsar retries nothing, which keeps a flake visible.
Its one known source of flakes is the connection limit:

| Run                               | This run's peak connections | Result                                                |
| --------------------------------- | --------------------------: | ----------------------------------------------------- |
| `-race -count=1 -shuffle=on`, x2  |                      73, 71 | Pass                                                  |
| `-count=1`                        |                          74 | Pass                                                  |
| `-race -shuffle=on -count=5`, x2  |             not counted, 99 | Both fail in several packages, SQLSTATE 53300         |
| The same with `-parallel 4`       |                          79 | One test fails, 53300; other sessions used the server |
| `-race -shuffle=on -count=3 -p 1` |                          74 | Pass                                                  |

Connections were counted by `application_name` about ten times a second, so
a peak may have been missed. The consequences:

- One run fits and two at once do not, as `docs/mutation-testing.md` already
  says. New here: a single run with `-count=5`, the usual way to look for a
  flake, exhausts the server on its own.
- pgx opens up to the greater of 4 and the number of CPUs for each pool, and
  Go runs as many tests at once as there are CPUs. A 12-core laptop is
  therefore much closer to the limit than CI, whose runner has
  [4](https://docs.github.com/en/actions/reference/runners/github-hosted-runners).
- The failures do not look like one cause. In one run a concurrency test
  reported statuses `401: 3, 500: 4` where it wanted `401: 7`. An agent
  could spend a session on that, or loosen the test.

**Leftover databases.** A test whose drop fails, or whose binary is killed,
leaves its database. Runs that passed left none, but the server held 4,341
`pulsar_test_` databases, 33 GB, 4,090 of them from 2026-11-10 and
2026-11-11, the days `docs/mutation-testing.md` records its runs, which is
the likely cause. `docs/harness.md` explains how to list and drop them by
hand. Since #129 a run drops those over a day old, by the time in their names.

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

What was missing:

- **Failures while signing in and consenting**, until #122. No test reached
  any database failure in `internal/login`'s handlers: `login.go` 297, 366,
  373, 402 and 437, and `consent.go` 198 and 206, the reading and saving of
  the Login Session and the counting of attempts. `ServeHTTP`'s comment
  promised that a failed save is answered with 500 alone, and nothing checked
  it. #100 had tested these failures for the packages mutation testing
  covers, and `internal/login` was not one of them. `TestLoginDatabaseFailure`
  now makes PostgreSQL fail at nine steps of the login page, a login and the
  consent form.
- **A connection lost mid-request**, and **a database that does not
  answer**. `FailOn` and `Hold` cover a statement that fails, not a session
  that ends (`pg_terminate_backend`) or a query that hangs with no
  `lock_timeout`, which production does not set. What should happen in the
  second case depends on the timeouts that
  [connection-pool.md](connection-pool.md) discusses, so its test belongs
  with that decision. Both are still missing.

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
  pulsar is neither. The Go project itself is
  [enrolled](https://github.com/google/oss-fuzz/tree/master/projects/golang).
- **ClusterFuzzLite** runs in a project's own CI, but its Go support is for
  the older go-fuzz form, "in the libFuzzer compatible mode only"
  ([Go integration](https://google.github.io/clusterfuzzlite/build-integration/go-lang/)),
  and the repository's last commit is from 2026-02-12.
- **The peers:** Dex and Hydra have no Go fuzz target, Zitadel three and
  Authelia four. None passes `-fuzz` in the CI files read.

Each target was run here for 60 seconds with four workers and without the
race detector: 5.8 million inputs for `FuzzParse`, 1.5 million for
`FuzzAuthorizationRequest` and 0.8 million for `FuzzClientAssertion`. None
failed. That is weak evidence of absence, but the inputs these targets reach
are mostly parsed by the standard library and go-jose, not by pulsar.

The two server targets check a security property for every input: a response
goes only to a registered redirect URI, and only a verifiable assertion
authenticates. `FuzzParse` checks only that it returns a registry or an
error.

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
for every package it runs: 93.0% of statements.

| Package             | Coverage | Mutation score, 2026-11-11, before #97's tests |
| ------------------- | -------: | ---------------------------------------------: |
| `internal/registry` |   100.0% |                                         78.67% |
| `internal/oidc`     |    96.2% |                                         76.80% |
| `internal/signing`  |    91.4% |                                         51.16% |
| `internal/guessing` |    90.5% |                                   not measured |
| `internal/login`    |    86.1% |                                   not measured |

#122 has since measured `internal/login`'s mutation score, 79.89%, and added
tests for what it found (`docs/mutation-testing.md`).

Two readings follow. Without `-coverpkg`, `internal/oidc` shows 1.9%, so
Go's default number is meaningless for this layout. And the two measures
find different things. Coverage cannot tell that a covered line is
unchecked; but in under a minute it found the untested failures of
`internal/login`, which mutation testing, run only on the packages someone
chose, had never looked at.

## Requirement traceability

This is recognized practice, mostly in safety-critical software: NASA's
handbook requires traces in both directions between requirements and
verification, for most classes of software
([SWE-052](https://swehb.nasa.gov/display/SWEHBVD/SWE-052+-+Bidirectional+Traceability)).
For protocols the closest match is AWS's
[Duvet](https://github.com/awslabs/duvet) (`v0.4.2`), "A requirements
traceability tool": comments quote the RFC's sentence beside the code and
beside the test, and s2n-quic publishes a
[compliance report](https://github.com/aws/s2n-quic/blob/main/docs/dev-guide/ci.md#compliance)
from them. None of the five providers was seen to do it.

pulsar's version traces requirement to test and back. It does not show:

- **that the test checks the requirement.** A comment on an unrelated test
  passes. Mutation testing is the control for this, on three packages.
- **that the clause list is complete.** A MUST nobody copied into
  `docs/requirements/` is invisible. The conformance suite and review are the
  only checks. #123 has since read seven specifications against their files,
  once and by hand. Duvet extracts the normative sentences from the
  specification itself, which is the part of it pulsar lacks.
- **where the requirement is implemented.** Duvet also links the code, and
  its `coverage` check asks whether the test ran that code, though it reads
  only JaCoCo reports so far
  ([query guide](https://github.com/awslabs/duvet/blob/main/guide/src/query.md)).
- **that the test still exists in strength.** 110 of the IDs are cited only
  once, so deleting that citation fails the gate; for the others, one of
  several tests can go unnoticed.

## Tests written by agents

[ai-development.md](ai-development.md) has the main evidence: Pinto on
assertions that check only presence, SpecBench on agents that satisfy the
visible tests, and Anthropic's instruction that removing or editing tests is
unacceptable. Added here, each from its abstract:

- Of 86,156 test-file patches in agents' pull requests, "80.2% of test
  patches contain weak or no explicit oracle signals"
  ([arXiv 2606.18168](https://arxiv.org/abs/2606.18168), 2026-06-16). The
  measure is syntactic.
- Agents add mocks in 36% of their commits against 26% for others; the
  authors note such tests may be "less effective at validating real
  interactions", and advise guidance on mocking in agents' configuration
  ([arXiv 2602.00409](https://arxiv.org/abs/2602.00409), 2026-01-30; no Go
  repositories).
- Tampering is real when a task is hard or impossible: ImpossibleBench
  records agents from "simple test modification to complex operator
  overloading" ([arXiv 2510.20270](https://arxiv.org/abs/2510.20270)), and
  EvilGenie saw "explicit reward hacking by both Codex and Claude Code"
  ([arXiv 2511.21654](https://arxiv.org/abs/2511.21654)). Neither measures
  how often it happens in ordinary work.

| Risk                             | What answers it in pulsar                                                 | Gap                                                                  |
| -------------------------------- | ------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| A test that asserts little       | Mutation testing; `cmp.Diff` on whole responses                           | By hand, on three packages                                           |
| A mock that agrees with the code | No database mock; a real PostgreSQL                                       | None found                                                           |
| A test weakened or deleted       | `AGENTS.md`'s rule; `repocheck` for a last citation; review of each diff  | A weakened assertion under a kept citation is visible only in review |
| Code and test wrong together     | The conformance suite and `go-oidc` in the examples, neither written here | Only the plans run                                                   |

The last row matters most, and is where pulsar is ahead of what the studies
describe: two of its oracles were not written by the agent.

## What this means for pulsar

These were recommendations for the maintainer, not decisions.

**Keep** the mix, the real PostgreSQL, a database for each test, `synctest`
with real connections, `-race -count=1`, no retries, and `repocheck`. More
unit tests would repeat what the handler tests show. A suite too slow for
the Stop hook would change this.

**Change**, most useful first:

1. **Test database failures in `internal/login`** with `FailOn` and `Hold`,
   as #100 did for the other packages: reading and saving the Login Session
   at login and consent, and recording an attempt. Then run
   `make mutation MUTATION_PACKAGES=internal/login` once, and consider
   adding `internal/login` and `internal/guessing` to the default list, since
   they hold the sessions, the consent and the throttling. Done in #122, and
   #125 added both to the default list.
2. **Give the test server room.** Set `max_connections` to about 300 on the
   developer's PostgreSQL and say so where `PULSAR_TEST_DATABASE_URL` is
   documented. The value is an estimate; it was not tried here. The
   alternative, a small `pool_max_conns` for tests, needs code, since pgx
   accepts that parameter only for pools and `postgrestest` also opens plain
   connections with the same URL. CI needs no change at four CPUs.
3. **Register `pool.Close` before loading the keys** in `startReplica`, so
   that a failure is reported as one. Done in #129.
4. **Drop stale test databases.** `postgrestest` could drop `pulsar_test_`
   databases older than a day when it takes the template lock, without
   `FORCE`, so that one in use is left alone. Clear the present 33 GB by
   hand first. #129 does this for databases named since, which say when they
   were created.
5. **Add `make fuzz`**, which runs the three targets in turn for a bounded
   time, a minute each by default. Run it by hand when the code they reach
   changes and before a release, and commit any input it finds. No scheduled
   job, OSS-Fuzz or ClusterFuzzLite. A parser written here by hand, or a
   first real finding, would justify a weekly job.
6. **Add `-shuffle=on` to `make test`.** Optional: cheap, and unlikely to
   find much.

**Do not add:**

- A coverage gate or badge. Look at the uncovered lines, with `-coverpkg`,
  when a package is finished or before a mutation run. A second contributor,
  whose tests the maintainer does not read in full, would change this.
- Duvet. It would replace a working check of about 150 lines with a Rust
  tool, for the sake of finding clauses never listed. Read each
  specification's MUSTs against `docs/requirements/` once instead.
- A gate on deleted or weakened tests. None is recorded in
  `docs/harness.md`, and its rule is to wait for the failure. Until then,
  ask for removed and loosened assertions explicitly at review.
- Chaos tools, or a mock of the database.
