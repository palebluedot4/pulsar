# Harness

What shapes and checks the work of agents here. It is for whoever changes the
harness; ordinary work does not need it.

A **guide** steers before the work, and a **sensor** checks after it. Either is
**computational**, when a program decides, or **inferential**, when a model does
(<https://martinfowler.com/articles/harness-engineering.html>). The controls are
grouped by those four kinds, so that a gap shows. Prefer a computational control:
prose is a request and not a guarantee.

Each control says:

- **Why:** the failure it prevents, and who advises it or that it was the
  maintainer's decision.
- **Proof:** how we know that it works: a test, or what was seen and when.
- **Misses:** what gets past it.
- **Needs:** only where it asks something of the machine or of the user.
- **Remove when:** only where something could make it unnecessary.

Detail stays in a comment beside the control. There are no tables here: Prettier
aligns a table, so changing one cell can change every row.

Many controls come from a template, which `make template-update` follows. This
file is the project's own, so that it can say what is true here. "The template's
tests" are in the template's repository, which `.copier-answers.yml` names. pulsar
moved to the template in January 2027. What this file said before, with the
history of each control, is in
[its version of 16441b1](https://github.com/palebluedot4/pulsar/blob/16441b1/docs/harness.md).

## Guides, computational

### Permission rules, in `.claude/settings.json`

- **Why:** An accident that is hard to undo: a secret read, the commit hook
  skipped. A push asks first, and so does a release or a `gh` command that posts a
  file, which could be one that Claude may not read. Anthropic advises a deny rule for
  what must not happen. Five `gh` commands that only read are allowed, since they run
  outside the sandbox and would ask each time
- **Proof:** None yet in this project
- **Misses:** The same act written another way, such as `sh -c 'git push'`, or
  `git commit -m "fix: a" -n`. The rules match text. CI checks a pull request's
  commits again

### Sandbox, in `.claude/settings.json`

- **Why:** A command that writes or reaches further than its task. Anthropic advises
  a sandbox
- **Proof:** Seen on 2027-01-01: a command that deleted a file in `.claude/hooks/` was
  refused, `gh` could not reach GitHub's API, and the gate's tests reached a PostgreSQL
  on `localhost`. With earlier settings it kept a command from Docker's socket (seen
  2026-11-06)
- **Read-only in it,** because hooks run code from there, in the directory that the
  session started in: `.claude/hooks/`, `.githooks/`, `scripts/harness/`, `bin/` and
  `node_modules/`. Also the configuration that can name a plugin: `.prettierrc.yaml`.
  Claude Code itself adds `.claude/settings.json` and `.claude/skills/`
- **Misses:** File tools, hooks, `git push` and the `gh` commands under
  `excludedCommands` run outside it. They are named one by one, because others, such as
  `gh run download`, can write files that the hooks run. The largest gap is the Stop
  hook: it runs `make check`, and with it any test or script that Claude wrote, with
  the user's own rights. Seen on 2026-11-05, when that hook downloaded a file that the
  sandbox could not reach. Smaller ones are a file of this project that the
  configuration above names, such as a plugin, and a push from a linked worktree, which
  runs its `.githooks/`
- **Needs:** macOS, or Linux or WSL2 with `bubblewrap` and `socat`: Claude Code does
  not start here without it. The user runs what needs the network or Docker:
  `make setup`, `make template-update`, `make govulncheck`, `make db`,
  `make conformance`, `make examples` and every other `gh` command, such as `gh api`.
  The user also runs any Git command that changes a file that is read-only there, such
  as a switch to a branch with another version of it

### Shared tools in worktrees, in `.claude/settings.json`

- **Why:** Agents that work in parallel, each in a Git worktree that Claude Code makes.
  Without tools there, nothing can be checked or committed. `symlinkDirectories`, a
  setting of Claude Code for this, links those of the main checkout
- **Proof:** The template's tests run the whole gate in a worktree with such links
- **Misses:** A worktree made with `git worktree add` has no links. A branch that
  changes a dependency needs `make setup` in its worktree, which gives it tools of its
  own

## Guides, inferential

### `AGENTS.md`

- **Why:** An agent that guesses what the code does not show: the boundaries, and
  where things are explained. Anthropic and OpenAI
  both advise a short file. Claude Code reads it without a `CLAUDE.md`
- **Proof:** Only that the paths it names exist (`make harness-check` and
  `make repocheck`). Whether it improves the work is not measured
- **Misses:** A model can ignore any line of it, and nothing notices a sentence
  that has become false
- **Remove when:** A line goes once a tool enforces it, or a newer model does the
  same without it

### Rules, in `.claude/rules/`

- **Why:** Code in a style that the authorities advise against, a change larger
  than its task, a careless update, a README written from memory. Each file holds only
  what no tool checks, and most load only with the files they are about, so that
  `AGENTS.md` stays short. An update of the template corrects its rules, and never
  `AGENTS.md`. `harness.md` is pulsar's own, on the tests of its scripts; the others
  are the template's
- **Proof:** None. The sources of each rule are in the template's surveys
- **Misses:** A file written through a shell command does not load its rule, and work
  that starts with no file loads none: for both, `AGENTS.md` says under "Read first"
  what to open. Tools other than Claude Code load no rule at all
- **Remove when:** A linter gets the rule

### Shared surveys, `.claude/rules/shared-surveys.md`

- **Why:** The same thing done differently in each project, because nobody opened what was
  already found. It names the template's survey for each kind of work
- **Proof:** None yet in this project
- **Misses:** Claude can skip it, and without a network it cannot open a survey

### Skill `release`, in `.claude/skills/`

- **Why:** Release notes written from memory or from commit titles, and a tag on a commit
  that no check has passed. Anthropic advises a skill for a procedure
- **Proof:** None yet in this project. Its cases are in the template, and none of them
  runs a command
- **Misses:** Claude can forget to use it, although `AGENTS.md` names it

### Skill `right-sizing`, in `.claude/skills/`

- **Why:** A model that is asked which tool to use answers from its training and
  researches nothing. The skill has it read current primary sources, size the decision
  to the project and record both
- **Proof:** Its cases, in `evals/` beside it, last run on 2027-01-01: better in 5 of 5
  cases where a model without it researched nothing, and it fired in none of 9 runs where
  it should not
- **Misses:** A decision costs several times as much with it. Whether the decisions are
  better is not shown: they fitted the scale without it too
- **Remove when:** The model researches unasked

## Sensors, computational

### `make check`

- **Why:** Work called done that is not. One definition of done, the same for a
  person and an agent, fast enough for every stop. Anthropic advises giving an
  agent a check that it can run. `project.mk` adds pulsar's own checks, and the
  build, which the template leaves out
- **Proof:** For each of the template's checks, a file with one mistake must fail, in
  the template's tests. Of pulsar's own, `tidy-check`, `examples-lint` and `build` each
  failed on a planted mistake on 2027-01-01; the others are below
- **Misses:** What no check looks at, such as whether a document is true

### `make repocheck`, in `internal/cmd/repocheck/`

- **Why:** A requirement whose last test was removed, an ID defined twice or nowhere, a
  TODO without an issue, a link to a survey or a heading that is gone, and PostgreSQL
  images that differ between the tests, the suite and the examples. A review found a
  deleted definition that had passed
- **Proof:** Its tests, `internal/cmd/repocheck/main_test.go`
- **Misses:** Whether the test that cites a requirement would fail without it, which
  `make mutation` measures

### Spelling, `make spell`

- **Why:** British spellings in prose, configuration and SQL, which golangci-lint does
  not read. An audit found them in two documents (#10)
- **Proof:** Seen on 2027-01-01: a planted British spelling of "color" in a Markdown file failed. No test
  repeats it
- **Misses:** What its word list lacks: "judgement" passes

### Go releases that agree, `make dockerfile-check`

- **Why:** The `golang` image builds only with the release that `go.mod` names, and no
  check builds the image. The modules in `tools/` and `examples/` name the same one, so
  that a security fix in Go reaches them too. Two reviews found the gap (#15, #101)
- **Proof:** `internal/harness/gorelease_test.go` tests its script,
  `scripts/check-go-release.sh`
- **Misses:** Whether the image builds, which `make conformance` and `make examples`
  show

### Known vulnerabilities, `make govulncheck`

- **Why:** A dependency or a Go release with a vulnerability that pulsar's code reaches
- **Proof:** Seen in December 2026 (#121): with Go 1.27.4 it reported three in Go's
  standard library, and with a newer Go on the same code none. So it runs here with the
  release that `go.mod` names
- **Misses:** It runs on CI and by hand, so a quiet repository does not hear of a new
  one from it. Dependabot's alerts are for that

### Tests against PostgreSQL, in `internal/`

- **Why:** A mock accepts what PostgreSQL refuses, and shows no race between two
  requests. While `TEST_DATABASE_URL` is unset the tests fail and do not skip, so that
  a gate without a database cannot pass by testing less
- **Proof:** `internal/postgres/postgrestest/postgrestest_test.go`. Seen on 2027-01-01:
  with the server off, `make check` failed
- **Misses:** A role that may create databases may open others on the same server, and
  so may code that an agent writes. Use a server or a role for nothing but the tests
- **Needs:** PostgreSQL 18, which `make db` starts. The package's documentation says
  what the tests leave behind, and how to drop it

### Format hook, `.claude/hooks/format.ts`

- **Why:** A mistake found only at the gate, long after the edit that made it.
  Anthropic advises a hook for what must happen every time
- **Proof:** The template's tests. `make harness-check` runs it once here
- **Misses:** A file written by a shell command, which the gate then catches. What
  only the gate applies: options for Prettier anywhere but in `.prettierrc.yaml` at the
  root, and markdownlint's configuration in JavaScript. In a linked worktree it uses
  the tools and options of the directory that the session started in, without those
  for some paths

### Stop hook, `.claude/hooks/stop-check.sh`

- **Why:** An agent that finishes on a red gate. Anthropic's advice, as above
- **Proof:** The template's tests. Seen on 2027-01-01: it held Claude here while the
  tools were not installed
- **Misses:** It reports a failure once per tree and then lets go. A crash or a
  timeout lets go too. It runs after a commit, not before. It checks the worktree that
  Claude is in, and not those of its subagents
- **Needs:** `TEST_DATABASE_URL` in the environment that Claude Code starts with, or in
  `.claude/settings.local.json`

### Commit message hook, `.githooks/commit-msg`

- **Why:** Commit messages that drift from one format, and lines that credit an AI.
  The maintainer's decision: whoever merges a change answers for it. `README.md` says
  that agents built pulsar
- **Proof:** The template's tests. `make harness-check` runs it twice here
- **Misses:** A clone where `make setup` has not run, `--no-verify`, and whether
  the message is true. The commits before January 2027 follow older rules, and the ones
  up to #147 were rewritten on 2026-12-24 to remove such lines: a hash from before
  then is in the history of the tag `v0.2.1`, not in that of `main`

### Title check, `.github/workflows/commits.yml`

- **Why:** A squash merge can make a pull request's title the commit on `main`, and CI
  checks only the commits. An edited title runs it again, which a rerun of CI does not
  do (#7)
- **Proof:** `internal/harness/title_test.go` tests its script, `scripts/check-title.sh`.
  The workflow passed a title on 2027-01-01 (#157); none that it refuses has reached it
- **Misses:** Dependabot's titles, which cannot be configured to follow the rules

### Self-check, `scripts/harness/self-check.ts`

- **Why:** Hooks that stopped working without a word, a conflict marker left by an
  update, a path in `AGENTS.md` that no longer exists
- **Proof:** The template's tests
- **Misses:** Whether Claude Code calls the hooks at all

### Tests of pulsar's own scripts, in `internal/harness/`

- **Why:** A check that passes when it should fail looks like one that works. A commit
  check once let a wrong title through (7a1e276). In Go, as the other tests are, so
  that no second test runner is needed
- **Proof:** They run each script by its path, and make each step fail. On 2027-01-01
  ten mistakes were planted in the four scripts that came from recipes in `project.mk`,
  one at a time: nine failed at once, and the tenth after a case was added for it
- **Misses:** Docker and go-mutesting are fakes there, so a flag that the real one
  refuses passes; CI runs the first. The `fixture.sh` of an eval case has no test: the
  eval runs it, and a case whose fixture fails shows there

### CI, `.github/workflows/ci.yml`

- **Why:** A push that passed only on the machine it came from, or never ran the
  gate
- **Proof:** It ran on 2027-01-01 and passed (#157). It has caught nothing yet in this form
- **Misses:** macOS: it runs on Linux only, where Bash accepts syntax that Bash 3.2
  does not have

### The OpenID conformance suite, `make conformance`

- **Why:** pulsar's own tests share its author's reading of the specifications. The
  OpenID Foundation's suite does not: it checks the Config OP, Basic OP, Form Post
  Basic and RP-Initiated Logout plans over the wire. The maintainer's decision (#11)
- **Proof:** `conformance/README.md` has the recorded run. Its job in
  `.github/workflows/integration.yml` passed on 2027-01-01 (#157)
- **Misses:** What the four plans do not cover, and pages that a person has to judge.
  An entry in `conformance/` accepts a result, with its reason
- **Needs:** Docker, so the user or CI runs it

### The examples, `make examples`

- **Why:** pulsar could pass its own tests and still not work with the libraries that
  others use. A web app, an API, a command-line app and a worker use it over the
  network, with `golang.org/x/oauth2`, `go-oidc` and `go-jose`. The maintainer's
  decision (#70)
- **Proof:** `examples/README.md` says what its tests prove. Its job in
  `.github/workflows/integration.yml` passed on 2027-01-01 (#157)
- **Misses:** Every other client library
- **Needs:** Docker, so the user or CI runs it

### Mutation testing, `make mutation`

- **Why:** A test can cite a requirement and still pass when the code breaks it. This
  measures that on five packages where a bug costs most. The maintainer's decision (#5)
- **Proof:** `docs/mutation-testing.md` has the scores, and a reading of every mutant
  that lived. Its three scripts are tested in `internal/harness/`
- **Misses:** It is no gate: three of the packages took almost six hours, so it runs by
  hand. It shows weak tests, not missing requirements

### Fuzzing, `make fuzz`

- **Why:** An input that nobody thought of: one that sends a response to an
  unregistered URI, authenticates without a valid assertion, or crashes the registry's
  parser. Go's security guidance advises it
- **Proof:** None: it has found nothing that is recorded here
- **Misses:** `make check` runs only the seeds. Run it by hand when the code it reaches
  changes, and before a release

### Dependabot, `.github/dependabot.yml`

- **Why:** Pins that nobody moves. One pull request a month for what is at least seven
  days old, and a fix for a known vulnerability at once. Alerts for vulnerable and for
  malicious packages are on in GitHub's settings
- **Proof:** Seen: up to December 2026 it opened a pull request for each group (#106 to
  #112), before they were combined. The combined update ran twice by 2026-12-24 and
  found nothing to update
- **Misses:** npm packages, the tools in `scripts/harness/tools.ts`, the `go` line, and
  the conformance suite's images and scripts. For the distroless image the seven days
  do not hold

### Code scanning, secret scanning and Scorecard, on GitHub

- **Why:** Insecure code, a credential in a push, and weak spots in how the repository itself is kept: pins,
  permissions of workflows, protection of `main`. Common for an identity provider
  (`docs/research/go-dependencies.md`). CodeQL and secret scanning, which also refuses
  such a push, are on in GitHub's settings, and Scorecard is in
  `.github/workflows/scorecard.yml`
- **Proof:** CodeQL and Scorecard ran on `main` on 2026-12-31, and GitHub's API said on
  2027-01-01 that secret scanning is on. Whether one finds a planted mistake was not tried
- **Misses:** CodeQL and Scorecard are not required by the ruleset, so a pull request can merge before
  somebody reads what they report

### Rules on `main` and on tags, in GitHub's settings

- **Why:** Everything above is advice until something refuses a merge. A change reaches
  `main` only through a pull request with its checks green, its branch up to date and
  its threads resolved, and nobody can bypass that. A tag that starts with `v` cannot be
  moved or deleted, and a published release cannot be changed, because Go's module
  mirror keeps the first copy it sees (#133)
- **Proof:** Read from GitHub's API on 2027-01-01. A refusal was not tried
- **Misses:** No approval is required: agents use the maintainer's account, and GitHub
  lets nobody approve their own pull request. That holds until there is a second
  reviewer. The required checks are named by hand, so a renamed job blocks every merge

## Sensors, inferential

### Skill `review-change`, in `.claude/skills/`

- **Why:** What no program can judge: whether the change is what was asked for, and
  bugs that no test plants
- **Proof:** None yet in this project. It runs reviews that were counted here in
  December 2026, in 22 pull requests: `docs/research/review-loop.md`
- **Misses:** Claude can forget to use it, although `AGENTS.md` says when, and it
  chooses the level, which can be too low
- **Needs:** the [mattpocock-skills](https://github.com/mattpocock/skills) plugin for one
  of its reviews. Without it, the skill uses `/code-review` alone

### The maintainer reads and merges every pull request

- **Why:** pulsar handles logins, where a mistake that every tool passed costs most.
  The maintainer's decision. `.github/CODEOWNERS` asks for that review when somebody
  else opens one
- **Proof:** None
- **Misses:** The hooks have run an agent's code before anybody reads it

### Review on CI, `.github/workflows/claude-review.yml`, off

- **Why:** A review that does not depend on somebody starting it
- **Proof:** None: it has never run. The repository variable `AGENT_CI_ENABLED` turns it
  on, once there is a budget (#1)
- **Misses:** Everything while it is off. It would comment and not block, since a model
  reports false positives

## Keeping it true

- A control is added when a mistake repeats, and removed when its reason is gone.
- On how agents work, Anthropic's and OpenAI's guidance counts first, then Google's,
  then that of AWS. `docs/research/ai-development.md` has the sources.
- With each new default model, run `/doctor prompt-audit`, which looks for
  instructions that are outdated or contradict each other, and ask of every guide
  whether it is still needed. A guide assumes something that a model cannot do,
  and that goes stale.
- A skill written here is evaluated when it or the default model changes:
  `evals/README.md`. Hooks, gates and `AGENTS.md` are not; the evidence above stands
  for them (`docs/research/evals.md`).

## Left out, until

- **Squawk, a linter for migrations:** the first migration after a deployment whose
  data must survive.
- **A secret scanner before the push:** a credential that GitHub's missed.
- **A target for test coverage:** never. A covered line may still be unchecked, and a
  target becomes a ceiling (`docs/research/testing.md`).
- **Retries of a flaky test:** never. A retry hides the flake
  (`docs/research/testing.md`).
- **OSS-Fuzz, or fuzzing on a schedule:** many users for the first; for the second, a
  parser written here by hand, or a first real finding (`docs/research/testing.md`).
- **An accessibility tool:** more pages than seven, or ones that change often. Neither
  tool tried reported the one error that mattered (`docs/research/login-pages.md`).
- **More linters:** most projects surveyed run one, or an authority asks for it
  (`docs/research/linters.md`).
- **A scheduled run of `make govulncheck`:** a vulnerability that Dependabot's alerts
  did not report (`docs/research/dependency-updates.md`).
- **Ablation, each control with and without:** a control's value is disputed and its
  evidence cannot settle it (`docs/research/evals.md`).
- **The `superpowers` plugin:** its prompt is no longer always on, which conflicts with
  a short context (`docs/research/ai-development.md`).
- **A model of another vendor for review:** a blind spot that the reviews here share.
- **An agent that cleans up on a schedule:** the same clean-up is asked for a third
  time, and somebody will read its pull requests. Each run uses up the plan.
- **Agents that work for hours with nobody watching:** a container or a machine of their
  own. Until then the Stop hook runs the code they wrote with the user's own rights.
  `docs/exec-plans/PLANS.md` has the plan such a run needs.
- **More skills, or subagents, of this project's own:** the same procedure is asked for
  a third time.
