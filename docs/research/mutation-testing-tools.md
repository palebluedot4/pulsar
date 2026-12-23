# Mutation testing tools for Go

Surveyed 2026-11-11; rechecked 2026-12-23, after gremlins' first releases in
a year fixed two of the defects it was rejected for. Context: one maintainer
measuring the strength of the tests of three security-critical packages,
`internal/oidc`, `internal/registry` and `internal/signing`, whose checks
are mostly conditions joined by `&&` and `||`, many of them in `case`
clauses. It is a measurement run by hand, not a gate (#5), so a run of hours
is acceptable; what matters is that every check is measured and that every
status is true. The tests use one shared PostgreSQL, so mutants run one at a
time. Follows the first run with gremlins (`docs/mutation-testing.md`) and
#97.

## Findings

### Practice

- Google runs mutation testing on the code a change touches, at code
  review, in ten languages including Go, with five operators: arithmetic
  replacement (AOR), logical connector replacement (LCR: `a && b` becomes
  `a || b`, `true`, `false`, `a` or `b`), relational replacement (ROR),
  unary insertion (UOI) and statement block removal (SBR).
  [Practical Mutation Testing at Scale: A view from Google](https://ar5iv.labs.arxiv.org/html/2102.11378),
  §II-B, IEEE TSE 2021, accessed 2026-11-11, primary.
- It marks "arid" nodes and does not mutate them: calls to functions whose
  name starts with `log`, sleeps and deadlines, capacity hints. Developers
  first rated 85% of mutants unproductive; suppressing these, mostly
  logging, timing and configuration flags, raised the productive share to
  89%. Same source, §I and §III.
- It does not aim to kill every mutant: a developer marks each one surfaced
  "Please Fix" or "Not useful". Same source, §II-D.
- Thoughtworks Technology Radar Vol. 35 puts mutation testing in Adopt, as a
  guardrail for tests written by AI, and advises targeting packages because
  full runs are slow (`docs/research/evals.md`, "Issue #5"). It names no Go
  tool.
- No Go tool is a standard: the Go project ships none, and the candidates
  below are each maintained by one person or one team.

### Candidates

| Tool                                                                  | Stars | Last commit | Last release        | Notes                                                                 |
| --------------------------------------------------------------------- | ----: | ----------- | ------------------- | --------------------------------------------------------------------- |
| [go-gremlins/gremlins](https://github.com/go-gremlins/gremlins)       |   537 | 2026-12-23  | v0.10.1, 2026-12-22 | The first run's tool, then at v0.6.0; seven releases since 2026-12-01 |
| [avito-tech/go-mutesting](https://github.com/avito-tech/go-mutesting) |   291 | 2026-10-02  | v2.3.1, 2025-12-26  | A fork of zimmski/go-mutesting, kept by Avito                         |
| [gtramontina/ooze](https://github.com/gtramontina/ooze)               |   291 | 2026-08-19  | v0.3.1 tag          | A library, run from a test behind a build tag                         |
| [zimmski/go-mutesting](https://github.com/zimmski/go-mutesting)       |   680 | 2021-06-10  | v1.2, 2021-06-10    | Unmaintained; the original of Avito's fork                            |
| [sivchari/gomu](https://github.com/sivchari/gomu)                     |    78 | 2026-12-23  | v0.3.0, 2026-10-17  | Created 2025-07; not examined                                         |
| gomutants, gomagi, mutago, gooze and others                           |  < 25 | 2026        | —                   | Created in 2026; too young to rely on                                 |

Counts from the GitHub API, 2026-12-23, primary; "last commit" is the default
branch's, except gomu's, which is its last push.

- **gremlins** at v0.6.0, which the first run used, never ran a mutant in
  the condition of a `case` clause
  ([#298](https://github.com/go-gremlins/gremlins/issues/298)), counted one
  that did not compile as killed
  ([#321](https://github.com/go-gremlins/gremlins/issues/321)), and could
  run cached test results in integration mode
  ([#272](https://github.com/go-gremlins/gremlins/issues/272)). All three
  are closed: `case` conditions
  ([#325](https://github.com/go-gremlins/gremlins/pull/325)) and `-count=1`
  in [v0.7.0](https://github.com/go-gremlins/gremlins/releases/tag/v0.7.0)
  (2026-12-01), and build failures told from failing tests
  ([#342](https://github.com/go-gremlins/gremlins/pull/342)) in
  [v0.8.0](https://github.com/go-gremlins/gremlins/releases/tag/v0.8.0)
  (2026-12-06); since v0.9.0 it type-checks each candidate and does not
  generate one the compiler would reject. It applies mutants with
  `go test -overlay`, so the working tree is not changed (v0.8.0), can run the tests
  of dependent packages (`--cross-package`) or of the whole module
  (`--integration`), and tells a timeout or a killed build from a kill. Its
  operators still replace one token: boundary, negation, arithmetic,
  increment, sign, `&&`↔`||` and assignments, all on by default, and loop
  control and bitwise, off
  ([mutations](https://github.com/go-gremlins/gremlins/blob/v0.10.1/docs/docs/usage/mutations/index.md)).
  None removes a statement or replaces a term of `&&` or `||`; both are
  planned, dropping a term for v0.12.0
  ([#481](https://github.com/go-gremlins/gremlins/issues/481)) and statement
  removal for v0.13.0
  ([#358](https://github.com/go-gremlins/gremlins/issues/358),
  [#476](https://github.com/go-gremlins/gremlins/issues/476)). It is still
  in 0.x, and flags and scores change between minor releases
  ([upgrading](https://github.com/go-gremlins/gremlins/blob/v0.10.1/docs/docs/upgrading.md)).
  Read 2026-12-23, primary.
- **avito-tech/go-mutesting** runs every mutant, covered or not. Its
  operators include statement removal and the emptying of `if`, `else` and
  `case` bodies (Google's SBR), replacing each term of an `&&` or `||` with
  `true` or `false` (most of LCR), boundary changes, arithmetic, and integer
  increments; its README, read 2026-11-11, primary. Its negation mutator
  (`==`↔`!=`, `<`↔`>=`) is written but not registered in the binary
  ([#55](https://github.com/avito-tech/go-mutesting/issues/55), open since
  2026-05-24, with a one-line fix in #56 unmerged). It writes each mutant
  over the source file and restores it afterwards, and its built-in exec
  runs only the mutated package's tests and reads `go test`'s exit code 1
  as killed, whether the tests failed, the build failed or a test timed out
  (`cmd/go-mutesting/main.go` at `9ce5f73`, read 2026-11-11, primary).
  An external exec command replaces the built-in one and decides each
  status itself. Avito merges its own changes, the last on 2026-10-02 for
  Go 1.27; the outside pull requests opened since May 2026 are open or were
  closed unmerged.
- **ooze** copies the repository to a temporary directory for each mutant
  (`internal/fsrepository` at `87c15dc`), so the working tree is never
  changed. Its operators cover comparison boundaries and negation
  (`==`↔`!=`), replacing a term of `&&` or `||`, arithmetic, bitwise,
  integer increments and loops; it removes no statement or branch. It is
  run as a test that imports it, so it would be a dependency of a test
  module, and it prints its results instead of writing a machine-readable
  report. Its [readme](https://github.com/gtramontina/ooze), read
  2026-11-11, primary. Whether it skips uncovered code was not checked.
  UNVERIFIED.
- One team comparing the same three tools for its CI chose gremlins as the
  primary tool with Avito's go-mutesting as a cross-check, ruling out ooze
  and the original go-mutesting
  ([Backblaze/blazer#97](https://github.com/Backblaze/blazer/issues/97),
  2026-10-06, secondary): it runs on pull requests and needs a diff mode,
  which pulsar does not.

### Measured here

The runs on pulsar are the original survey's, with gremlins v0.6.0.

On `validPKCEValue` alone (`internal/oidc/pkce.go`), go-mutesting ran 20
mutants in 304 seconds; 3 lived, each replacing one bound of a character
range in a `case` condition with `true`, which no test notices. gremlins
listed that condition's mutants as not covered and ran none.

Over the three packages, on the same code as gremlins' run of 2026-11-10,
go-mutesting through `scripts/mutation-exec.sh` ran all 1,366 mutants in 5
hours 41 minutes, against gremlins' 397 run, 125 not run, in 79 minutes; 224
did not compile and were skipped. 280 lived, against gremlins' 20, and at
every line where a gremlins mutant lived, one lived here too, on that line
or in the body of the `if` it begins. Six killed mutants drawn at random
were run again by hand: each failed tests of the behavior it changed. The
run and the class of each mutant that lived are in
`docs/mutation-testing.md`.

On 2026-12-23, gremlins v0.10.1 with Go 1.27.5 on a scratch module holding a
copy of `validPKCEValue`'s conditions and a test of five inputs ran all 24
mutants it generated, 19 of them in `case` conditions, and reported none as not
covered. It was not run on pulsar itself.

## Decision

avito-tech/go-mutesting, pinned by commit in `tools/go.mod`, run through
`scripts/mutation-exec.sh`, replaces gremlins, which is removed; the full
run confirmed what the run on `validPKCEValue` showed.

It is the only candidate that measures every check #5 names: it runs the
`case` conditions gremlins skips, and it has the two operators Google
reports as productive that gremlins lacks, statement block removal and
replacing a logical term. Its defects are each answered outside it: the
exec script runs every package's tests, builds the mutant first so that
one that does not compile is skipped rather than killed, and reports
timeouts and a full database apart from kills; a working tree of its own
holds the file it rewrites. What is left is the missing negation of
comparisons, which neither the exec nor the configuration can add; at each
line where a gremlins negation mutant lived, a go-mutesting mutant lived
too. The cost is time: almost six hours, against 79 minutes, for more than
three times the mutants.

Rejected: gremlins, which cannot run the `case` conditions and counts
mutants that do not compile as killed, until #298 and #321 are fixed in a
release. ooze, which removes no statements and reports no machine-readable
results, though it is the safest of the three to run. The original
go-mutesting, unmaintained. The tools created in 2026, too young.

Mutants in logging calls follow Google's arid nodes: one whose only effect
is whether a line is logged is recorded, not tested.

Revisit when go-mutesting registers its negation mutator or stops
merging changes, when gremlins releases fixes for #298 and #321, or when
ooze gains statement removal; or if mutation testing moves into a gate,
where a diff mode and run time would decide.

### The condition to revisit is met

gremlins has released the fixes for #298 and #321, so the decision above is
due for another look. The evidence on each side, as of 2026-12-23:

- **For gremlins now:** its two false-status defects are fixed; it negates
  comparisons, which go-mutesting's binary does not; it needs no working tree
  of its own; and it is actively developed, where go-mutesting has had no
  commit since 2026-10-02 and #56, the one-line fix that registers its
  negation mutator, is still unmerged.
- **For go-mutesting still:** it has the two operators of Google's set that
  gremlins lacks, statement removal and replacing a logical term, which the
  decision rests on. The rate of gremlins' change,
  seven releases in December 2026 with new defaults, also makes its scores
  hard to compare from one run to the next.

So the reason that decided it holds until gremlins ships #481 and #358;
v0.13.0, if it brings both, is the time to compare the two on pulsar again.
Until then a gremlins run beside go-mutesting's would add only the negation
of comparisons.

## Rechecked 2026-12-23

Changed:

- gremlins v0.6.0 -> v0.10.1; #298, #321 and #272 open -> closed, fixed in
  v0.7.0 and v0.8.0 (links above).
- Stars and dates in the table; zimmski/go-mutesting's last commit
  2024-07-04 -> 2021-06-10, the earlier date having been its last push.
- New candidate: sivchari/gomu.

Confirmed unchanged: go-mutesting's head is still `9ce5f73`, with
[#55](https://github.com/avito-tech/go-mutesting/issues/55) and
[#56](https://github.com/avito-tech/go-mutesting/pull/56) open; ooze's is
still `87c15dc`; Go ships no mutation testing tool.

Not rechecked: Google's paper, the Technology Radar volume, and Backblaze's
comparison, which predates gremlins' fixes. Whether ooze skips uncovered code
is still UNVERIFIED.
