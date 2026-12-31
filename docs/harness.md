# Harness

Every control that shapes how agents work in this repository, why it exists,
and the evidence behind it. A control without a reason is removed. Each
names its kind of evidence:

- **Eval**: measured here with and without it.
- **Tested**: its own tests show it does what it says.
- **Incident** or **Review finding**: added after a failure or a finding,
  named by its issue, pull request or commit.
- **Vendor practice**: what Anthropic, OpenAI, Google or AWS do or advise,
  cited from `docs/research/`.
- **Industry practice**: what comparable projects do or security bodies
  advise, cited in the same way.
- **Maintainer's decision**: chosen without outside evidence, and said so.

pulsar is a reference implementation, so it measures with an eval only
what nothing else can justify: a skill or subagent written here. Practices
the sources already establish are cited and used, not measured again
(`docs/research/evals.md`).

Controls are classified after Böckeler's harness engineering model
(<https://martinfowler.com/articles/harness-engineering.html>): **guides**
steer the agent before it acts, **sensors** check its output after;
each is **computational** (deterministic) or **inferential** (a model judges).
One control is neither: the "Reviews" section of a pull request's description
is a **record**, which checks nothing itself and keeps what the reviews
found.

This file says what is in force, and the main checks that were left out. How it
came to be is in the commits and pull requests it names. It kept a changelog
too until #125;
[the version of 71bd813](https://github.com/palebluedot4/pulsar/blob/71bd813/docs/harness.md#changelog)
has all of it.

## How controls are added

Only when a trigger appears (Anthropic, `docs/research/ai-development.md`):

| Trigger                                | Control                         |
| -------------------------------------- | ------------------------------- |
| The same mistake twice                 | A line in `AGENTS.md`           |
| The same procedure prompted repeatedly | A skill, written after its eval |
| Side-task output floods the session    | A subagent                      |
| It must happen every time              | A hook or a gate                |
| A second repository needs it           | A plugin                        |

Every addition gets a section under Controls whose Evidence names what
justified it, as one of the kinds above, and a pull request that explains it. A
rule that a gate can decide becomes a gate, not a line of instructions. A custom
skill, subagent or hook needs more: a recorded failure, and an eval that
can measure a skill or subagent, or tests for a hook (`AGENTS.md`,
"Deliberately not doing"). One departure: `right-sizing` became a plugin
before a second repository needed it, because `claude plugin eval` was
taken to evaluate only plugins. Claude Code 2.1.358 also evaluates a skill in
`.claude/skills/`, given its path (#150).

## Controls

Each is a section and not a row of a table, since Prettier aligns a table's
columns: an edit that widened one cell would re-pad every row.

### `AGENTS.md` (imported by `CLAUDE.md`)

- **Kind:** Guide, inferential
- **Why:** What an agent cannot discover from the code: authorities,
  conventions, what not to build
- **Evidence:** Vendor practice: a short map, a line added when the same
  mistake recurs (`docs/research/ai-development.md`). A controlled study
  found context files as a whole did not generally improve task success, at
  over 20% more cost (`docs/research/evals.md`); this one is not measured.
  Its layout section says only what the tree does not, since overviews did
  not help agents find files (`docs/research/ai-development.md`)

### `.claude/rules/`

- **Kind:** Guide, inferential
- **Why:** What matters to one part of the repository stays out of every
  other session: `research.md` says how long a survey lives and what it
  keeps, `harness.md` how scripts and their tests are written. Claude Code
  loads each when a file it names is read or edited. No other tool reads
  them, so everything else stays in `AGENTS.md`
- **Evidence:** Vendor practice: rules scoped by path (Anthropic,
  `docs/research/ai-development.md`); the rules themselves are the
  maintainer's decisions (#125), after `docs/research/research-lifecycle.md`
  and `docs/research/testing.md`

### Sandbox (`.claude/settings.json`)

- **Kind:** Guide, computational
- **Why:** The primary local control: writes and network are confined at the
  OS level. Apart from the commands listed under Deliberate weakenings,
  Claude cannot leave it (`allowUnsandboxedCommands: false`), and Claude Code
  does not start without it (`failIfUnavailable: true`), where by default it
  would run commands unconfined. Nothing sandboxed writes to `bin/` or
  `node_modules/`, whose programs the hooks run outside it; only installing
  a tool, outside the sandbox, does. Sandboxed commands run
  without asking (`autoAllowBashIfSandboxed: true`), except in auto mode,
  whose classifier reviews them like any other since Claude Code 2.1.345.
  Anthropic denies that the sandbox is a security boundary: file tools and
  hooks run outside it
- **Evidence:** Vendor practice: sandbox the agent and grant least
  privilege; "if credentials never enter the sandbox, they can't be
  exfiltrated" (Anthropic, `docs/research/ai-development.md`). Auto-allowing
  is the maintainer's decision; Anthropic's advice of December 2026 is to
  leave it off

### `attribution` in `.claude/settings.json`

- **Kind:** Guide, computational
- **Why:** The maintainer decides what is merged and answers for it, so commits
  and pull requests credit no agent, which Claude Code would do by default. The
  README says that agents built pulsar. The `Co-Authored-By` trailers of the
  commits up to #147 were removed from `main` on 2026-12-24, which gave its
  commits new hashes. A commit from before then that this repository names by
  its hash is in the history of the tag `v0.2.1`, and no longer in that of
  `main`. The descriptions of most pull requests before #147 still name Claude
  Code
- **Evidence:** Maintainer's decision, after industry practice (read
  2026-12-24). [Kubernetes](https://github.com/kubernetes/community/blob/81756d54774a144d25e2b8c292fe1691e2e561f8/contributors/guide/contributing.md#ai-guidance)
  holds the author "responsible for understanding and explaining your changes",
  allows no AI tool as a co-author nor an `assisted-by` trailer, and asks for
  the use of AI to be disclosed in the pull request instead. The Linux kernel
  holds the human submitter responsible, and
  [removed its `Assisted-by` trailer](https://github.com/torvalds/linux/commit/1e035297ffdadf2184c3c773b8c098e372324aaf)
  in October 2026, since a commit without one said nothing about how it was
  made

### Permission rules

- **Kind:** Guide, computational
- **Why:** Deny secrets, and edits to `bin/` and `node_modules/`; ask before
  `git push`; allow read-only `gh` commands, which run outside the sandbox
  and so are not auto-allowed as sandboxed commands are. A deny rule on
  `Edit` covers every built-in tool that edits files, and joins the
  sandbox's own `denyWrite`, which states the two directories again. Bash
  argument patterns are hints, not enforcement: `git push -f` evades the
  force-push deny but is still caught by the `git push` ask, and the denies
  of `git commit`'s `--no-verify`, `-n` and their abbreviations can be
  written around, `git commit -an` for one, which is why CI rechecks
  commits. They also refuse a commit whose message, given on the command
  line, has a word that begins with `-n`; give it in a file
- **Evidence:** Vendor practice: least privilege
  (`docs/research/ai-development.md`)

### PostToolUse `format.sh`

- **Kind:** Sensor, computational
- **Why:** Formatting never reaches a gate or a reviewer; Go via
  golangci-lint, Markdown, YAML and JSON via Prettier, Markdown also via
  markdownlint, shell via shfmt, one file at a time. A missing tool, or input
  it cannot read, blocks with the reason, since Claude is shown no other
  failure
- **Evidence:** Vendor practice: what must happen every time is a hook
  (Anthropic, `docs/research/ai-development.md`); tested
  (`internal/harness`)

### Prettier and `markdownlint-cli2` in `make check`

- **Kind:** Sensor, computational
- **Why:** Documents are a primary output here; Prettier formats,
  markdownlint lints what formatting cannot decide
- **Evidence:** Incident: the editor reported Markdown problems that
  `make check` did not (083a0db). Prettier, and pnpm for its supply-chain
  defaults, are the maintainer's decisions, as the most widely adopted

### `make setup` / `make tools`

- **Kind:** Guide, computational
- **Why:** One definition of the toolchain for a fresh machine and for CI;
  every tool pinned. `make setup` also runs `scripts/setup-plugins.sh`,
  which adds the marketplaces `extraKnownMarketplaces` declares and installs
  the plugins `enabledPlugins` enables, at project scope, and fails if an
  install changes the copy of a marketplace with auto-update off
- **Evidence:** Maintainer's decision: a fresh clone sets itself up
  (083a0db); incidents: plugins that did not load (#68), and installs that
  failed on a fresh machine (#92); the
  script is tested against a fake `claude` (`internal/harness`) and was run
  by hand against Claude Code 2.1.319 (`docs/research/code-review-tools.md`)

### `shellcheck` and `shfmt` in `make check`

- **Kind:** Sensor, computational
- **Why:** The harness is itself code; its scripts get the same scrutiny as
  Go. actionlint runs the same pinned ShellCheck on the shell in workflows
- **Evidence:** Review finding: an audit of the harness by a session that had
  not written it (083a0db)

### Tests of the harness scripts (`internal/harness`)

- **Kind:** Sensor, computational
- **Why:** A gate that passes when it should fail looks like a gate that
  works. Every script has a test: both hooks, `.githooks/commit-msg` under a
  real `git commit`, each script in `scripts/`, and `run.sh` of the
  conformance runner for the wait that `make conformance` never exhausts.
  They run by path, as their callers run them, in an environment built from
  nothing. In Go, as the other tests are, so that no second test runner is
  installed. What is left without a test is the Makefile's recipes: CI runs
  `verify`, `conformance` and `examples` on every pull request, and the
  maintainer runs the others by hand and sees them fail
- **Evidence:** Incidents: a commit check that let "feat: A new endpoint"
  through (7a1e276), and a Stop hook that cached a pass it had not seen
  (083a0db); review findings: gaps found by a survey of the tests (#125)

### `zizmor` in `make check` (`make workflow-check`)

- **Kind:** Sensor, computational
- **Why:** Agent workflows are the first here to handle a secret and
  untrusted pull request text; zizmor finds template injection, over-broad
  permissions and unpinned or impostor actions before they merge. Offline in
  `make check`; CI also runs its online audits, with a read-only token. Those
  can fail CI with no change here, when an advisory is published for a pinned
  action; that is intended
- **Evidence:** Maintainer's decision, toward #1 (#26)

### OpenSSF Scorecard (`.github/workflows/scorecard.yml`)

- **Kind:** Sensor, computational
- **Why:** Scores the repository's supply-chain hygiene, pinned actions,
  workflow permissions, branch protection and the rest, weekly and on every
  push to `main`, and publishes the result
- **Evidence:** Industry practice for an identity provider
  (`docs/research/go-and-terraform.md`, Repository supply-chain hygiene)

### `misspell -locale US` in `make check` (`make spell`)

- **Kind:** Sensor, computational
- **Why:** American English in prose, config and SQL, which golangci-lint's
  misspell does not read. It catches common British spellings, not every one
  ("judgement" passes)
- **Evidence:** Incident: an audit found British spellings in two documents
  that no gate had checked (#10)

### Stop `stop-check.sh` → `make check`

- **Kind:** Sensor, computational
- **Why:** An agent may not finish on a red gate; reported once per tree so it
  cannot loop. It hashes the tree through an index of its own, since two
  sessions may stop in one checkout at once. That index keeps the time of the
  real one, or Git could miss an edit made in the same second as the last
  `git add`. With `make -k`, a check that fails does not keep the others from
  running, so one stop reports more than the first; within a check, make still
  stops at the first command that fails. A failure is thus reported only once
  the rest have run: the whole gate took 43 seconds on the maintainer's machine
  (2026-12-31). Since #12 the gate's tests need a running PostgreSQL, named by
  `PULSAR_TEST_DATABASE_URL` in the environment Claude Code starts with;
  without either, they fail, not skip, so that a gate without a database cannot
  pass by testing less, and so does the hook. A failure writes a line to stdout
  as well as the output to stderr: with stdout blank and "No such file" on
  stderr, as a failing test can print, Claude Code takes the hook for missing
  and lets Claude stop. That is its documentation
  (<https://code.claude.com/docs/en/hooks>), not observed in a session. The
  hook does not hold an agent whose `make check` outlasts its `timeout`, 300
  seconds in `.claude/settings.json`: Claude Code cancels it and, "On most
  events", carries on, and the documentation names no exception for `Stop`
  (read 2026-12-29). CI is the gate that holds
- **Evidence:** Vendor practice: what must happen every time is a hook
  (Anthropic, `docs/research/ai-development.md`); tested (`internal/harness`);
  incident: a fingerprint that failed silently and cached a pass (083a0db);
  review findings: the gate could be skipped for a tree it had not checked,
  after a second session stopped in the same checkout (#155) or an edit in the
  same second as the last `git add` (#156), and only the first check to fail
  was reported (#155)

### `make check` / `make verify`

- **Kind:** Sensor, computational
- **Why:** The objective definition of done. `check` is fast enough for
  every stop; `verify` adds the build and `govulncheck`, which runs with the
  Go release `go.mod` names, since it judges the standard library of the
  release it runs with: on a machine with a newer Go it passed three
  vulnerabilities that the repository still built with
- **Evidence:** Maintainer's decision: the definition of done; incident: the
  vulnerabilities `govulncheck` did not report (#121)

### `main` ruleset

- **Kind:** Sensor, computational
- **Why:** Where enforcement actually lives: a pull request is required,
  `make verify`, `make conformance`, `make examples` and Conventional
  Commits must pass on an up-to-date branch, review threads must be
  resolved, history is linear (squash or rebase merges only), and force
  pushes and deletion are blocked, with no bypass
- **Evidence:** Review finding: an audit found the gates were advisory
  without it (083a0db); maintainer's decisions for the required
  `make conformance` (#11) and `make examples` (#70)

### `v*` tag ruleset

- **Kind:** Sensor, computational
- **Why:** A version stays what it was when it was tagged: moving or deleting
  a tag that starts with `v` is refused, with no bypass. The Go module mirror
  keeps the first copy it fetched, so a moved tag would name two contents.
  GitHub Releases are immutable too, a setting of the repository: the tag of
  one can be neither moved nor used again
- **Evidence:** Industry practice: "Don't change a tagged version of a module
  after publishing it" ([Go](https://go.dev/doc/modules/publishing)) (#133);
  for the releases, `docs/research/releases.md`

### `repocheck`

- **Kind:** Sensor, computational
- **Why:** Every requirement has a test, so removing a requirement's last
  test fails the gate; an ID is defined once, by its own entry, so that
  another entry's mention cannot stand in for one deleted. TODOs name
  issues. The paths `AGENTS.md` and `.claude/rules/` name exist, and so do
  the files, headings and surveys that Markdown links lead to: agents act on
  the first, and trimming surveys breaks the rest, which markdownlint checks
  only within one file. The `postgres` image is the same everywhere it is
  named, since the tests, the conformance suite and the examples must run on
  one, and nothing updates CI's
- **Evidence:** Tested (`internal/cmd/repocheck`); review findings: a
  deleted definition that passed (`docs/research/requirements.md`), and pins
  that nothing compared (#121)

### `sqlc diff` in `make check` (`make sqlc-check`)

- **Kind:** Sensor, computational
- **Why:** Query code is generated by sqlc and committed; the gate fails
  when it differs from what `sqlc.yaml`, the `queries.sql` files and the
  migrations generate
- **Evidence:** Maintainer's decision (#13)

### `make dockerfile-check` in `make check`

- **Kind:** Sensor, computational
- **Why:** The golang image pins `GOTOOLCHAIN=local`, so `Dockerfile` builds
  only with the Go release `go.mod` names, and `make verify` never builds
  it; the gate fails when the two differ, rather than the conformance job.
  It fails too when `tools/go.mod` or `examples/go.mod` names another
  release
- **Evidence:** Review findings (#15, #101)

### `make conformance` and its CI job

- **Kind:** Sensor, computational
- **Why:** The external oracle of #11: the OpenID Foundation's conformance
  suite checks pulsar over the wire, outside `go test`: the Config OP, Basic
  OP, Form Post Basic and RP-Initiated Logout plans. A warning or a skipped
  module fails it as a failure does, unless an entry in `conformance/`
  accepts it with a reason
- **Evidence:** Maintainer's decision (#11)

### `make examples` and its CI job

- **Kind:** Sensor, computational
- **Why:** The examples' Go tests, a module of their own, check over the
  wire that `golang.org/x/oauth2` and `go-oidc` work with pulsar, and that a
  Resource Server verifying pulsar's access tokens itself accepts and
  refuses them as RFC 9068 §4 says, outside `go test` of pulsar's module
- **Evidence:** Maintainer's decision (#70)

### `make mutation` (go-mutesting)

- **Kind:** Sensor, computational
- **Why:** `repocheck` sees that a test cites a requirement, not that it
  fails when the requirement is broken; mutation testing measures that, on
  the security-critical packages. Run by hand, never in a gate: three of the
  five took almost six hours. `make mutation` therefore runs those a branch
  changes, and `make mutation-all` every one
- **Evidence:** Maintainer's decision (#5), after the survey in
  `docs/research/evals.md`; tool chosen in #97
  (`docs/research/mutation-testing-tools.md`); scores in
  `docs/mutation-testing.md`; running it on what changed is common practice
  (`docs/research/ai-development.md`); `scripts/mutation-exec.sh` and
  `scripts/changed-packages.sh` tested (`internal/harness`)

### `make fuzz`

- **Kind:** Sensor, computational
- **Why:** Looks for an input that breaks what every input must satisfy: a
  response goes only to a registered redirect URI, only a verifiable
  assertion authenticates, and the registry parser returns a registry or an
  error. `go test` runs only the seeds. Run by hand, a minute for each of
  three targets, when the code they reach changes and before a release. A
  parser written here by hand, or a first real finding, would justify a
  scheduled job
- **Evidence:** Vendor practice: Go's security best practices recommend it
  (`docs/research/testing.md`)

### `golangci-lint` configuration

- **Kind:** Sensor, computational
- **Why:** Rules a tool can decide live in the tool, not in prose. Most
  linters are ones that most Go projects surveyed run or that an authority
  `AGENTS.md` names asks for; the rest stay because they cost nothing here
- **Evidence:** Vendor practice: deterministic checks over instructions
  (`docs/research/ai-development.md`); a survey of 30 Go projects'
  configurations (`docs/research/linters.md`)

### Conventional Commits hook and CI job

- **Kind:** Sensor, computational
- **Why:** One commit format, checked locally and in CI from one script. The
  hook lets through what Git writes itself, such as the `fixup!` commits a
  rebase folds away; CI does not, since what it checks would land on `main`.
  The CI job is a workflow of its own, so that editing a pull request's title
  runs it again. Dependabot's pull requests get its case and lengths
  (Versions)
- **Evidence:** Maintainer's decision; incident: a title that could not be
  fixed (#7); tested (`internal/harness`)

### Dependabot (`.github/dependabot.yml`)

- **Kind:** Sensor, computational
- **Why:** Proposes, in one pull request a month, a newer release of every
  pin it can see and is not told to ignore, seven days after it came out, so
  that a compromised one has time to be caught; and a fix for a known
  vulnerability at once. Versions, below, says what it cannot see, and that
  the distroless image does not wait. Up to 2026-12-24 the combined update
  had run twice, found nothing to update and opened no pull request
- **Evidence:** Industry practice: pin, automate the bump, and wait before
  taking it; one group across ecosystems is the maintainer's decision, as one
  comparable OpenID Provider does it (`docs/research/dependency-updates.md`)

### `CODEOWNERS`

- **Kind:** Sensor, inferential
- **Why:** GitHub asks the maintainer to review every pull request someone
  else opens. The ruleset does not require that review (Solo-maintainer
  exception, below)
- **Evidence:** Maintainer's decision

### `mattpocock-skills:code-review` (spec axis)

- **Kind:** Sensor, inferential
- **Why:** Fresh-context review of the commits against the spec, and against
  the rules this repository documents, which the bundled review hides as nits;
  step 2 of "Before a pull request" in `AGENTS.md`. The installed version
  reads only commits, so it runs after committing
- **Evidence:** Vendor practice: independent review against the spec by an
  agent that did not write the code (`docs/research/ai-development.md`).
  Measured here, from #66 to #113: 309 findings in 22 pull requests, 209 of
  them fixed
  (`docs/research/review-loop.md`). A third-party skill from the frozen
  official marketplace, kept on trust in its source

### `/security-review` before a PR

- **Kind:** Sensor, inferential
- **Why:** A review for vulnerabilities alone, when code or configuration
  changes; it reports nothing on documentation, and reads only commits. Step
  2 in `AGENTS.md`
- **Evidence:** Vendor practice: Anthropic runs it on its own pull requests.
  It has reported nothing in 21 runs here, by the end of #113.
  The bundled command is `claude-code-security-review`'s own
  `security-review.md` with three changes; the two catches Anthropic
  published were by that repository's GitHub action, which runs a different
  prompt with much of the same wording (`docs/research/review-loop.md`)

### `/code-review` (bundled) on PRs, repeated

- **Kind:** Sensor, inferential
- **Why:** Correctness review: once at `high` on the pull request, its
  findings posted as inline comments, then, only after an Important finding,
  at `medium` and at most twice, the maintainer deciding after that; steps 3
  to 5 in `AGENTS.md`, run locally until CI runs it (#1). The later rounds
  read the local commits, so that every round's fixes are pushed once and CI
  runs for them once. An Important finding is one without a label: since
  Claude Code 2.1.347 only the others have one
- **Evidence:** Vendor practice: Anthropic documents it as the review on any
  plan; bundled with Claude Code, so its version is the Claude Code version
  (`docs/research/code-review-tools.md`). Three rounds and then a person is
  Anthropic's published practice for its own reviews
  (`docs/research/review-loop.md`). Going from `high` to `medium` is the
  maintainer's decision; no source found lowers the level. Measured here,
  from #66 to #113: `high` reported 154 findings in 21 pull requests, 126 of
  them fixed. `medium` ran once by #113, and reported three nits; from #134 to
  #140 it ran six times and reported seven findings, six of them fixed. It
  also reads the fixes made after `high`, so this does not show how much
  `high` leaves

### Claude review workflow (`.github/workflows/claude-review.yml`)

- **Kind:** Sensor, inferential
- **Why:** The bundled `/code-review high` in CI, once a pull request opens or
  becomes ready, and not on every push, which would pay for each round again.
  Kept, but off for want of a budget: it runs only once the repository
  variable `AGENT_CI_ENABLED` is set, which is left to #1, closed as not
  planned until there is one. Until then the review runs locally. It comments
  and is not a required check, because a model reports false positives, and
  the ruleset already holds a pull request until every thread is resolved. It
  turns off the repository's hooks, whose `make check` would run the pull
  request's own `Makefile`
- **Evidence:** Maintainer's decision (#1). It has never run, so
  nothing in it is verified, the bundled command inside the action least of
  all: Anthropic documents the `code-review` plugin there
  (`docs/research/code-review-tools.md`)

### `right-sizing` skill (`plugins/right-sizing/`)

- **Kind:** Guide, inferential
- **Why:** Asked a decision plainly, models answered from training data
  without researching; the skill makes them fetch dated primary sources,
  size the decision and record the research. Enabled from `main` through
  this repository's own marketplace (`.claude-plugin/marketplace.json`), so
  sessions use the released version, not the working copy, and installed at
  project scope by `make setup`; before that install, it did not load at
  session start (#68)
- **Evidence:** Eval of 0.2.0 on Opus 5.6: research graders 0/96 → 48/48,
  fired on 18/18 decision questions and 0/9 non-decisions, no regression,
  six to seven times the estimated cost per decision
  (`plugins/right-sizing/evals/results.md`)

### The maintainer merges every pull request

- **Kind:** Sensor, inferential
- **Why:** Auth is where unsupervised agents are least trusted
- **Evidence:** Maintainer's decision

### A "Reviews" section in each pull request's description

- **Kind:** Record
- **Why:** What each review run found, fixed and left unchanged; step 6 of
  "Before a pull request" in `AGENTS.md` (#4). Every pull request since #66
  but Dependabot's has one
- **Evidence:** Vendor practice: review agents are judged by what their
  comments lead to, as Anthropic's Code Review counts comments resolved
  because a developer addressed the issue, and OpenAI reports 52.7%
  addressed with a code change (`docs/research/evals.md`)

Running these reviews, in this order and at these levels, is the
maintainer's decision. Review by an agent that did not write the code is
vendor practice, and Anthropic runs several narrowly focused review agents
on the grounds that reviewers whose blind spots differ catch each other's
mistakes. No source found
measures what each added review contributes, and measuring it here, by
replaying the three reviews on about 20 past pull requests, would cost more
than a reference implementation warrants (`docs/research/evals.md`). Each
pull request's description records what each review found and what was
changed (`AGENTS.md`, "Before a pull request"), so their yield can be read
from the pull requests without a separate experiment.

**Solo-maintainer exception.** GitHub does not let a pull request's author
approve it, and agents here act through the maintainer's own account, so the
ruleset cannot require an approving review. Human review is the maintainer
reading and merging each pull request; the ruleset guarantees that nothing
reaches `main` any other way. This holds until there is a second reviewer or
agents get an identity of their own.

## Checks left out

Each was considered; the survey named has the evidence:

- **A coverage gate.** A covered line may still be unchecked, which mutation
  testing shows and coverage does not, and a target becomes a ceiling
  (`docs/research/testing.md`).
- **OSS-Fuzz.** It takes projects with many users or critical to
  infrastructure, and pulsar is neither (`docs/research/testing.md`).
- **Retries of a flaky test.** A retry hides the flake
  (`docs/research/testing.md`).
- **An accessibility tool.** Seven small pages that rarely change do not repay
  a browser in the gate, and neither tool tried reported the login error that
  a screen reader would not announce (`docs/research/login-pages.md`).
- **More linters.** Fewer than half of the 30 projects surveyed run `gofumpt`,
  `unparam`, `wastedassign`, `decorder`, `grouper`, `funcorder` or
  `paralleltest`, and no authority `AGENTS.md` names asks for them.
  `gofumpt`, `wastedassign`, `decorder` and `grouper` would report nothing here
  (`docs/research/linters.md`; the
  [table of 9a12de6](https://github.com/palebluedot4/pulsar/blob/9a12de6/docs/research/linters.md#adoption)
  has the count of each linter, and the text below it those of the
  formatters).

## Deliberate weakenings

Each loosening of the sandbox, and the need that forced it:

- **`enableWeakerNetworkIsolation: true`.** Without it, Go's TLS
  verification fails under macOS Seatbelt (`x509: OSStatus -26276`), so no
  module can be downloaded; tested 2026-11-05, with the egress proxy a plain
  CONNECT tunnel (certificates not re-signed). This is outside the documented
  purpose, a MITM proxy with a custom CA; the documented fix for Go tools
  failing TLS on macOS is `excludedCommands`, which would take every `go`
  command out of the sandbox. The cost: a potential exfiltration path through
  the macOS trust service.
- **`excludedCommands`: `gh *`, `git push *`.** They need the maintainer's
  GitHub credentials, which never enter the sandbox. `git push` still asks
  first; read-only `gh` commands in the allow list do not.
- **`excludedCommands`: `docker compose *`.** The conformance suite runs in
  Docker Compose (#15), and inside the sandbox a command cannot reach the
  Docker daemon's socket (`connect: operation not permitted`, observed
  2026-11-06). Outside it, nothing confines what Compose does: a compose
  file can bind-mount any host path into a container, so this exclusion
  reaches every file an agent could write a compose file to mount. No allow
  rule matches it, so each such command asks first. The exclusion matches
  the command as written: `make conformance`, `make examples`, `make db`,
  `make db-stop`, or `docker compose` behind a `VAR=value` prefix, still runs
  inside the sandbox and fails there, so the maintainer runs those targets. The
  setting is read when a session starts.
- **`network.allowLocalBinding: true`.** Tests start servers on loopback.
- **`filesystem.allowWrite`: `~/go` and the Go and golangci-lint caches.**
  The Go toolchain and the linter write their module and build caches there.
  `~/go/bin` is one place a planted executable could land.
- **`network.allowedDomains`: `proxy.golang.org`, `sum.golang.org`,
  `vuln.go.dev`.** Module downloads, checksum verification and govulncheck's
  vulnerability database.
- **Hooks run outside the sandbox.** Claude Code runs hooks with the
  maintainer's permissions, and both hooks execute files agents can edit:
  - The Stop hook runs `make check`, which executes the Makefile and every Go
    test, so code an agent writes runs unsandboxed, with full network, the
    next time it stops. Observed 2026-11-05, when the Stop hook downloaded
    golangci-lint from GitHub, which the sandbox cannot reach.
  - The format hook, after every edit of a Go file, evaluates the Makefile,
    running any `$(shell …)` in it, for the path of golangci-lint. The same
    risk, more often. golangci-lint, Prettier and markdownlint are in `bin/`
    and `node_modules/.bin/`, which agents may not write; shfmt runs through
    `go tool`, from `tools/go.mod` and Go's caches, which they may.

  Accepted for now because these hooks are the harness's main sensors; the
  change that closes the gap is running them inside the sandbox, and it waits
  for a measured need. Reading every pull request before it merges protects
  `main`, not the machine: by the time a pull request is read, the hooks have
  already run.

## The test database

The gate's tests need a real PostgreSQL (#11, Testing Decisions), which
`PULSAR_TEST_DATABASE_URL` names; nothing else tells the tests where it is.
Three consequences follow; none is a sandbox setting.

- **Where it comes from.** Any PostgreSQL 18 server does. On a machine
  without one, `make db` starts one in Docker and prints the URL to set
  (`internal/postgres/postgrestest/compose.yaml`): the image CI uses, on
  `127.0.0.1:5433`, with room for 300 connections, since two runs at once
  exhaust PostgreSQL's default of 100. It starts empty every time, and
  `make db-stop` deletes it. The maintainer runs both, since the sandbox
  cannot reach Docker; sandboxed tests do reach the server once it runs, and
  `make check` passed against it there (observed 2026-12-24). The tests do
  not start it themselves, as Testcontainers would have them do: they would
  then need Docker, and fail in the sandbox.
- **What sandboxed code reaches.** Sandboxed tests reached Postgres.app on
  `localhost:5432` with no setting of their own (observed 2026-11-05). The
  role in `PULSAR_TEST_DATABASE_URL` needs `CREATEDB`, and an agent can use
  it on every database that role may open on that server, not only the
  test databases; a role used for nothing but these tests limits that.
- **What the tests leave behind.** Each test's database is dropped when the
  test ends, unless its test binary is killed first. Its name says when it
  was created, `pulsar_test_<time>_<random>`, and each later run drops those
  over a day old that nothing is connected to, for up to two seconds in each
  test binary (#129). Two kinds stay until they are dropped by hand:
  databases named before #129, `pulsar_test_<random>`, whose age nothing
  tells; and template databases, `pulsar_template_<hash>`, which are kept
  between runs, one per distinct set of migrations, so they accumulate as
  migrations change. While no tests run, list what is left and drop what is
  not wanted:

  ```sh
  psql "$PULSAR_TEST_DATABASE_URL" -Atc \
    "SELECT datname FROM pg_database WHERE datname LIKE 'pulsar\_template\_%' OR datname LIKE 'pulsar\_test\_%'"
  psql "$PULSAR_TEST_DATABASE_URL" -c 'DROP DATABASE pulsar_template_<hash> WITH (FORCE)'
  ```

  A template dropped this way is rebuilt by the next test that needs it.

## Versions

Every tool, action, image and module is pinned, but for Node.js: CI names only
its major version, 24, and a developer's machine has whatever is installed.
What is pinned moves to a release at least seven days old, unless it fixes a
vulnerability or is the distroless image, for which Dependabot finds no
publication date, so it does not wait: its log says "No verified registry
publication date source for gcr.io; skipping cooldown". Dependabot proposes
what it can see in one pull request a month: the Go modules, the actions, the
base images, and the Compose files' PostgreSQL. The rest is added to that pull
request by hand, on its branch, which Dependabot then leaves alone:

- **The `go` line** of the three `go.mod` files, with the `golang` image.
  `make dockerfile-check` fails while they differ. A fix in the standard
  library raises the `go` line rather than adding a `toolchain` line: pulsar
  is no module's dependency, so the line need not stay at the oldest release
  that compiles it, and it is what `setup-go`, `make dockerfile-check` and
  `GOTOOLCHAIN=auto` read.
- **CI's `postgres` service image** in `.github/workflows/ci.yml`, with the
  Compose files'; `make repocheck` fails while they differ. A new major
  version is a decision: 18 was chosen because 19 had had only its first
  release and pgx v5.13.0 named 14 to 18 for its tests (#121). pgx v5.14.0
  added 19, so only the first reason still holds.
- **`GOLANGCI_LINT_VERSION`, `SHELLCHECK_VERSION` and `ZIZMOR_VERSION`** in the
  Makefile, the last two with their digests.
- **The Node tools and pnpm.** Dependabot supports pnpm 12, but is reported to
  fail when `packageManager` pins another pnpm 12 than its own image has
  ([dependabot-core#17187](https://github.com/dependabot/dependabot-core/issues/17187));
  its first security updates here failed, for a cause not established
  (`docs/research/dependency-updates.md`). Its alerts, from
  `pnpm-lock.yaml`, still arrive.
- **The conformance suite.** Its images and its runner's scripts move together:
  the scripts are fetched from the commit that the images' release tags, each
  verified by its sha256. MongoDB stays on the major and minor version the
  suite names, at its newest patch image. The runner's Python
  packages are pinned by hash in `conformance/runner/requirements.txt`, for
  one minor version of Python.

The official marketplace is frozen with `"autoUpdate": false`: plugins stay
at whatever version was last installed, which is not a pin to a recorded
version, and change only when updated on purpose, in a pull request that says
so. `autoUpdate` alone does not hold it: `claude plugin install
name@marketplace`, the form `make setup` uses, refreshes that marketplace
whatever its `autoUpdate` says. As observed with Claude Code 2.1.319, and
documented as read on 2026-11-11,
`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` stops that refresh
(`docs/research/code-review-tools.md`). `make setup` sets it, and fails if
an install changes the copy of a marketplace with auto-update off anyway
(#92).

This repository's own marketplace, `pulsar`, does update itself: it only ever
moves to what has merged on `main`, and a plugin's new version takes effect
when its `version` is bumped, which makes the bump the release. Every eval
result and ExecPlan outcome records the Claude Code version, model IDs and
the commits on `main` it ran against; `make eval` sets
`DISABLE_AUTOUPDATER=1` so Claude Code cannot update during a run.

A vulnerable transitive dependency is patched with an override in
`pnpm-workspace.yaml` when its fixed version is in the range its dependent
requires, or when the tool never calls the package, as with katex. Where the
dependent pins one exact version, as markdownlint does re2js, a later release
of the same major version counts as in range if `make check` passes with it.
The advisory and the condition for removing the override are beside it.
Otherwise, when the vulnerable code is not reachable from how the tool is
used, the alert is dismissed as "vulnerable code not actually used", with the
evidence in the dismissal.

Dependabot's commits are checked with `scripts/check-commit-msg.sh
--dependabot`, which CI passes only for pull requests that `dependabot[bot]`
opened. That mode still requires a known type and no trailing period, but
allows a capitalized first word and a header past 72 characters, so
Dependabot's commits can land on `main` as `build: Bump <module> from
<version> to <version>`. Neither can be configured. Dependabot capitalizes
when every recent human commit in the 100 it reads has a colon followed by
a capital somewhere in its message, unless the most recent Dependabot commit
among those 100 sets the case instead, so which rule applies depends on the
commits landed since its previous run. Module paths with pseudo-versions exceed
72 characters in any case. Read from
dependabot-core's
[`PrNamePrefixer`](https://github.com/dependabot/dependabot-core/blob/0e024a6d20eaa5b8728f5cfe3b9c340a35145663/common/lib/dependabot/pull_request_creator/pr_name_prefixer.rb#L78-L85)
at `0e024a6`.

Tools are installed by the maintainer, outside the sandbox, with `make setup`.
Inside it, pnpm cannot switch to the version `package.json` pins (it fails to
take a store lock), and the release binaries come from GitHub, which the
sandbox does not reach. Agents only run tools already installed.

## Incidents awaiting a trigger

Failures that have happened once and have no control yet. A second
occurrence of the same failure is the trigger for one (How controls are
added, above).

- 2026-11-06, #34: the forked reviewer of `/code-review` reported checking
  two findings by running a small Go program. Afterward the repository's
  `go.mod` held only `module t` and `go 1.27`, as `go mod init t` writes, so
  the program was most likely run in the working tree. The main session
  found it when the next test failed to build, and restored the file from
  git; nothing had been committed. The sandbox allows writes anywhere in
  the working tree, so nothing stopped it. A second occurrence calls for a
  line in `AGENTS.md`, or for reviewers that cannot write to the working
  tree.
- 2026-12-28, #149: the first pass over the pinned versions did not report
  that sqlc, one of the Go tools, had a newer release, though one too new to
  take yet. A second pass found it. The likely cause is that `tools/go.mod`
  marks every tool `// indirect`, which a query for direct dependencies
  leaves out. The skill planned for the procedure (#150) was not written:
  without one, Opus 5.6 moved such a tool in all nine eval runs that had one
  to move, and three sessions asked about this repository's own pins missed
  none on a list made by hand. The evals reached only Go modules, and the
  miss was not reproduced; #150 describes the cases and gives the results. A
  second occurrence calls for a script that lists the pins with their newest
  releases, since a test can check what a script covers.
