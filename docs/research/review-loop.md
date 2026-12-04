# Review loop: repeating the bundled review, and where the procedure lives

Surveyed 2026-12-03 for a procedure the maintainer wants after each issue's
work: `mattpocock-skills:code-review` and `/security-review`, then the
bundled `/code-review high`, fixes, `/code-review medium`, fixes, then
`/code-review low` and fixes at most three times, stopping at the first
review that reports nothing and handing the decision to the maintainer if
the third `low` still finds something. It answers four questions. What
changed in the bundled `/code-review` between Claude Code 2.1.319
(2026-11-06, the version `docs/research/code-review-tools.md` read) and
now, and what do Anthropic and OpenAI say about re-running a review after
fixes, lowering effort, and stopping? Does `/security-review` share its
prompt with the `anthropics/claude-code-security-review` action, which
`docs/research/evals.md` and `docs/harness.md` leave unverified? Where
should a repository put a mandatory per-change procedure for coding
agents? Should the same procedure be written in both `AGENTS.md` and
`docs/harness.md`, or once and linked?

Sources, all read on 2026-12-03: Claude Code's documentation at
code.claude.com/docs (`.md` versions) and its changelog (latest entry
2.1.335, 2026-12-03); the Claude Code 2.1.334 binary on the maintainer's
machine (the Homebrew cask `claude-code@latest`, `claude --version`), whose
embedded prompts were read as text; `anthropics/claude-code-security-review`
at `main`, commit `0c6a49f` (2026-02-11); OpenAI's Codex documentation at
learn.chatgpt.com, the Codex Security plugin changelog and the OpenAI
cookbook; agents.md; Google's Antigravity documentation at
antigravity.google/docs; and AWS's Kiro documentation at kiro.dev/docs. The
documentation pages print no dates unless one is given below. This survey
records only what the earlier surveys do not already establish, or
corrects them. Anything not confirmed is marked **UNVERIFIED**, and an
absence that could not be confirmed is marked "(UNVERIFIED absence)".

## The bundled `/code-review` since 2.1.319

### Changelog

| Version, date       | Change, from the changelog                                                                                                                                                                                                                                                                                                    |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 2.1.328, 2026-11-19 | "Changed `/code-review` on most models to report only bugs and CLAUDE.md violations; run `/simplify` for reuse, simplification and efficiency cleanups"                                                                                                                                                                       |
| 2.1.328, 2026-11-19 | "Changed `/code-review` to mark each finding Important, Pre-existing or Nit on most models, and to end each summary with a suggested fix; a clean review's list now reads "Code review found no issues.""                                                                                                                     |
| 2.1.329, 2026-11-19 | "Changed `/code-review` with no target on most models to review the whole branch against the default branch, and fixed it losing the diff on multi-commit branches"                                                                                                                                                           |
| 2.1.329, 2026-11-19 | "Fixed `/code-review <pr number>` sometimes reviewing the checked-out branch instead of the pull request without saying so: it now reads the pull request with `gh pr diff`, or says when it can't"; `--fix` on a pull request number, and a pull request URL, "stop without reviewing when `gh pr diff` is refused or fails" |
| 2.1.329, 2026-11-19 | "Fixed the `/code-review` findings card often showing "high" for a review that ran at medium, on most models"                                                                                                                                                                                                                 |
| 2.1.333, 2026-11-30 | "Added REVIEW.md support to `/code-review`: local reviews now follow the root REVIEW.md on your repository's default branch"                                                                                                                                                                                                  |
| 2.1.334, 2026-12-01 | "Added folder-level REVIEW.md support to `/code-review`: local reviews also follow REVIEW.md files in folders above a committed change"                                                                                                                                                                                       |

Also since 2.1.319: `/ship` and `/steward` (the ship page requires
2.1.330), which run `/code-review` once and then watch the pull request
(below). 2.1.335, released on the day of this survey, fixes a "REVIEW.md wasn't
followed" message printed where only folders the change does not touch have
one; the local binary is one release behind it.

### What it does in 2.1.334

The documentation and the prompts in the binary disagree in places; where
they do, the binary is what ran.

| Question                   | Documentation (`code-review-local`, `commands`)                                                                                                                                                                                                         | The prompt in the 2.1.334 binary                                                                                                                                                                                                                                                                                                    |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| What no target reviews     | "your branch's commits ahead of its upstream branch plus your uncommitted changes. If the branch has no upstream, Claude compares against `main`, or against the previous commit"                                                                       | On the default recipes, "run `git diff origin/HEAD...HEAD` … the whole branch against the default branch", and "If there are uncommitted changes, or the range diff is empty, also run `git diff HEAD` and include the working-tree changes in scope — the review often runs before the commit". This matches the 2.1.329 changelog |
| A pull request number      | "`/code-review 1234`"                                                                                                                                                                                                                                   | Read with `gh pr diff` (2.1.329), so only what has been pushed is reviewed                                                                                                                                                                                                                                                          |
| REVIEW.md                  | "It doesn't read `REVIEW.md`"; `code-review-customize` repeats that "The `/code-review` command … reads your `CLAUDE.md` files and not `REVIEW.md`"                                                                                                     | Followed since 2.1.333, by the changelog. The documentation has not caught up. pulsar has no `REVIEW.md`, so this changes nothing here                                                                                                                                                                                              |
| Effort levels              | "At `low`, the review reports the findings it's most confident in, so you see fewer false positives. From `medium` through `max`, the review broadens coverage." The command's description: "from few high-confidence findings to many, some uncertain" | Each model has a table of recipes by level; see below                                                                                                                                                                                                                                                                               |
| Default number of findings | "reports up to `n` findings … in place of the review's usual limit. Where the review reports through the findings tool, the limit is 32." The usual limit is not documented                                                                             | At most 4 at `low` and 10 at `medium` and `high` on the default recipes (below); 32 where findings go through the findings tool                                                                                                                                                                                                     |
| `--comment`                | "posts the findings on a GitHub pull request as inline comments"                                                                                                                                                                                        | "post each finding as an inline PR comment via `mcp__github_inline_comment__create_inline_comment` … If that tool is not available in this session, fall back to `gh api` (repos/{owner}/{repo}/pulls/{pr}/comments) or print the findings instead"                                                                                 |
| `--fix`                    | "also asks Claude to apply the findings to your working tree after the review. Its edits go through your permission mode." A background review's edits fall "outside your session's checkpoints", so `/rewind` does not undo them                       | —                                                                                                                                                                                                                                                                                                                                   |
| Level with none typed      | Reuses "the last level from `low` through `max` you typed, even in an earlier session"; with none ever typed, "the session's current effort"                                                                                                            | Falls back to `medium` when neither exists                                                                                                                                                                                                                                                                                          |

**The recipes behind the levels.** The binary holds a table of recipes for
`claude-sonnet-5`, `claude-opus-4-8`, `claude-opus-5` and a `default` for
every other model. Opus 5.5 has no entry of its own, so it takes the
default, consistent with the 2.1.290 changelog's "models without tuned
review settings, including Opus 5.5 and Sonnet 5.5"; how the lookup
normalizes a model ID was not read, so this is **UNVERIFIED** beyond that
consistency. The default recipes:

| Level               | Recipe                      | What the prompt asks for                                                                                                                                                                                                                                                                                                                                                                      |
| ------------------- | --------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `low`               | `bugs-low-v1`               | "low effort → 1 diff pass (bugs) → no verify → ≤4 findings". One tool call reads the diff; test and fixture hunks are skipped ("test-file changes are not reviewed at this level"); "No subagents, no full-file reads"; only "runtime-correctness bugs visible from the hunk alone"; no CLAUDE.md conventions angle                                                                           |
| `medium` and `high` | `bugs-conventions-v1`       | The same recipe at both levels: "4 inline angles (bugs + conventions) → dedup (no verify) → ≤10 findings", run in the reviewer's own context ("do NOT spawn subagents for them"), "up to 6" candidates per angle, "reviewing for **recall** … Err on the side of surfacing". The level is passed to the model as its effort, so `medium` and `high` differ only in how hard the model reasons |
| `xhigh`             | `bugs-conventions-xhigh-v1` | Not read in detail                                                                                                                                                                                                                                                                                                                                                                            |
| `max`               | `bugs-conventions-max-v1`   | Not read in detail; the command's own guidance: "Use the max or ultra level only when the user, or instructions such as CLAUDE.md or a skill, explicitly ask for one … they are the costliest reviews and start many reviewer subagents"                                                                                                                                                      |

These recipes are undocumented internals of one release; the 2.1.328 and
2.1.329 entries show them changing within weeks, so nothing in pulsar
should depend on them beyond the release they were read in.

Severity, as the prompt defines it: "`important`: a bug that should be
fixed before merging because this change adds it or makes it worse";
"`nit`: a minor issue, worth fixing but not blocking: a broken CLAUDE.md
rule, or a bug that harms nobody"; "`pre_existing`: a bug that exists in
the codebase but that this change did not introduce". "A severity only
labels and orders a finding: never drop one for its severity."

Sources: <https://code.claude.com/docs/en/changelog>,
<https://code.claude.com/docs/en/code-review-local>,
<https://code.claude.com/docs/en/commands>,
<https://code.claude.com/docs/en/code-review-customize>,
<https://code.claude.com/docs/en/model-config>.

### Corrections to code-review-tools.md

- Its history table ends at 2.1.311; the entries above follow it. Its
  2.1.290 row ("Medium effort also reports cleanup and CLAUDE.md
  conventions findings") is superseded by 2.1.328: on most models the
  review now reports bugs and CLAUDE.md violations only, and `/simplify`
  is a separate bundled skill for cleanups ("The review doesn't look for
  correctness bugs").
- Its "Target: The branch" was, before 2.1.329, the commits ahead of the
  upstream branch. On a branch already pushed, a review with no target saw
  only unpushed commits and uncommitted changes. Since 2.1.329 it is the
  whole branch against the default branch.
- "It … doesn't read `REVIEW.md`" was true as read on 2026-11-09 and is no
  longer true of the binary from 2.1.333, though the documentation still
  says it.

### Re-running after fixes, lowering effort, and stopping

**Anthropic.** No Anthropic source found prescribes a sequence of local
reviews at falling effort, or a number of passes (UNVERIFIED absence). The
nearest statements:

| Source                                       | What it says                                                                                                                                                                                                                                                                                                  |
| -------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Code Review, the managed service: re-reviews | "A later review that starts on its own, such as after a push, focuses on what changed since the last review and posts fewer nits and pre-existing findings." "The next review of the pull request resolves its earlier thread when it judges the issue fixed"                                                 |
| Code Review: when not to re-review           | After a push, the check run may read "**Code review skipped — no new changes**: no Important finding from the earlier review is still open, so you don't need a new review", or "**Code review not repeated — earlier findings still open**: to start a new review, push a fix for an open Important finding" |
| Code Review: gating a merge                  | "`normal` is above zero: fail the job if you want to gate the merge. The `normal` key holds the count of Important findings, so Claude found at least one bug worth fixing before merge." A missing severity line is "no verdict rather than … zero findings"                                                 |
| Best practices: fixing every finding         | "A reviewer that's asked to find problems will always find _something_. If you fix every finding, you end up with extra abstraction layers and tests for cases that can't happen."                                                                                                                            |
| Best practices: where review sits            | `/code-review` is listed with "A request for evidence, `/goal`" as the non-deterministic way to decide "When it's done", against "Tests, typecheck, a `Stop` hook, CI" as the deterministic one                                                                                                               |
| `/code-review` in a host app                 | "When Claude fixes reported findings later in the session, it reports them again. Claude Code then marks each finding in the updated findings list as fixed, skipped, or no change needed." This is the findings tool of hosts such as the desktop app, not the terminal                                      |
| `/ship`                                      | One review, then a watch: "Claude reviews your change with `/code-review`", default level "`high`"; during the watch Claude "Works on the review findings that it judges to be problems". The page describes no second review of Claude's own fixes (UNVERIFIED absence)                                      |

On lowering effort, the only Anthropic text found is about the session,
not the review: "Lower it with `/effort low` when you're going back and
forth quickly and reviewing each result anyway" (best practices). The
review's own documentation says `low` trades coverage for confidence, and
the recipe table above shows what that means on Opus 5.5: a `low` pass is
narrower than `medium`, not a cheaper repeat of it.

**OpenAI.** No Codex documentation found re-runs `/review` after fixes or
lowers effort on later passes (UNVERIFIED absence); the Codex review page
describes one review, which "reports prioritized, actionable findings
without changing your working tree". What OpenAI does say about loops:

- The cookbook's "Build iterative repair loops with Codex" (no date or
  author printed): "The review phase reads the artifact and returns
  structured findings. It does not run validation and it does not edit
  files." "A production loop should decide when to stop on its own. A good
  loop usually stops for one of four reasons: validation passes, the loop
  reaches a maximum number of attempts, the remaining delta stops
  changing, or the next decision needs human review." "The loop converges,
  or it produces a clear handoff for a human reviewer." Its example runs
  three passes, "useful for teaching the pattern".
- The Codex Security plugin changelog, 0.1.20 (2026-08-17): deep scans
  "stop after four consecutive completed scans add no new findings, and
  limit a deep scan to 40 worker runs". 0.1.22 (2026-08-25) adds "a review
  after patching to the finding-remediation workflow".
- Already in `docs/research/ai-development.md`: the harness engineering
  post's loops ran "until all agent reviewers are satisfied" with no hard
  cap, and Codex's GitHub review flags only P0 and P1 issues.

Sources: <https://code.claude.com/docs/en/code-review-pull-requests>,
<https://code.claude.com/docs/en/best-practices>,
<https://code.claude.com/docs/en/ship-command>,
<https://learn.chatgpt.com/docs/code-review>,
<https://developers.openai.com/cookbook/examples/codex/build_iterative_repair_loops_with_codex>,
<https://learn.chatgpt.com/docs/security/plugin/changelog>.

## `/security-review`

### Documentation and changes

The commands page: "Analyze the changes on your current branch for
security vulnerabilities. Reviews the diff between your branch and origin's
default branch … Needs an `origin` remote". The errors page: it "builds its
review context by diffing your branch against `origin/HEAD`", and stops
before it starts when that ref is missing; in the maintainer's
clone `origin/HEAD` points to `origin/main`. The changelog since 2.1.319:

- 2.1.323 (2026-11-12): "Changed `/security-review` to ask before Claude
  runs it, and skills' inline git commands to stop in bare-repository
  worktrees and similar folders until you allow them, outside auto mode and
  bypass".
- 2.1.325 (2026-11-13): "Fixed `/security-review` and skills' inline git
  commands stopping with an error in worktrees of bare repositories,
  `--separate-git-dir` checkouts and Android `repo` checkouts".

### Whether it shares the action's prompt

**Verified for 2.1.334: the bundled command is the repository's
`.claude/commands/security-review.md`, with three changes; the GitHub
action does not run that file.**

The repository's README says: "By default, Claude Code ships a
`/security-review` slash command that provides the same security analysis
capabilities as the GitHub Action workflow", and to customize it, "Copy the
`security-review.md` file from this repository to your project's
`.claude/commands/` folder". That file has one commit, `c19afa7` "Initial
release" (2025-08-06).

The prompt embedded in the 2.1.334 binary, compared line by line with that
file:

| Line                | Repository file                                                                                       | Bundled in 2.1.334                                                                                                   |
| ------------------- | ----------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `allowed-tools`     | `Bash(git diff:*), Bash(git status:*), Bash(git log:*), Bash(git show:*), Bash(git remote show:*)`, … | The same five commands as `Bash(git diff *)`-style rules, each also as a `PowerShell(…)` rule                        |
| The diff it reviews | `` !`git diff --merge-base origin/HEAD` ``, the merge base against the working tree                   | `` !`git diff origin/HEAD...` ``, the merge base against `HEAD`: committed changes only                              |
| The final line      | "Your final reply must contain the markdown report and nothing else."                                 | Appended by code rather than kept in the text, or replaced by a variant that adds two closing lines in some sessions |

Apart from trailing whitespace, every other line is identical, including
the description, which is also
the one Claude Code lists for the skill: "Complete a security review of
the pending changes on the current branch". Whether 2.1.319 bundled the
same text was not checked; only 2.1.334 is installed (**UNVERIFIED** for
earlier releases).

The action is a Python program, not that command. `claudecode/prompts.py`
builds an audit prompt around the pull request's number, title, metadata
and diff from the GitHub API, and asks for JSON; `findings_filter.py`
drops findings by regular expression; `claude_api_client.py` sends each
remaining finding to a separate Claude call with a list of "HARD
EXCLUSIONS". The command instead asks the model itself to run one finder
sub-task and then one false-positive sub-task per finding, "as parallel
sub-tasks", dropping those "where the sub-task reported a confidence less
than 8", and to answer in Markdown. The wording overlaps heavily: of the
command's 108 lines longer than 30 characters, 53 appear verbatim in
`prompts.py`, among them "You are a senior security engineer conducting a
focused security review" and "MINIMIZE FALSE POSITIVES: Only flag issues
where you're >80% confident of actual exploitability". The two exclusion
lists overlap but differ: the command's also excludes, for example,
"Insecure documentation. Do not report any findings in documentation files
such as markdown files", and the action's excludes issues "that cause the
code to crash, but are not actually a vulnerability".

So the two catches Anthropic published, by the action
(`docs/research/evals.md`), are evidence for a sibling of the command, not
for the command itself.

Two consequences for the procedure follow from the bundled text:

- Uncommitted changes are not in the diff `/security-review` reviews; only
  `git status` lists them. Run it after committing.
- It reports only findings above its confidence threshold and skips
  documentation files, so a run that finds nothing on a docs-only change
  says little.

Sources: <https://code.claude.com/docs/en/commands>,
<https://code.claude.com/docs/en/errors>,
<https://github.com/anthropics/claude-code-security-review/blob/main/README.md>,
<https://github.com/anthropics/claude-code-security-review/blob/main/.claude/commands/security-review.md>,
<https://github.com/anthropics/claude-code-security-review/tree/main/claudecode>.

## Where a mandatory per-change procedure goes

### What each vendor says

| Vendor    | Always-loaded file                                                                                                                                                                                                                                                                                         | Procedure on demand                                                                                                                                                                                                                                                                                           | Enforced                                                                                                                                                                             |
| --------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Anthropic | `CLAUDE.md` (or `AGENTS.md`): "Keep it to facts Claude should hold in every session: build commands, conventions, project layout, "always do X" rules. If an entry is a multi-step procedure or only matters for one part of the codebase, move it to a skill or a path-scoped rule instead"               | Best practices, "Put team procedures in skills": "how _your_ team does a release … goes in a skill"; "For a workflow with side effects … add `disable-model-invocation: true`". The trigger table: "You paste the same playbook or multi-step procedure into chat for the third time → Capture it as a skill" | "If something has to happen every time, make it a hook, a deny rule, or a managed setting. `CLAUDE.md` is for guidelines, and Claude is allowed to decide a guideline doesn't apply" |
| OpenAI    | `AGENTS.md` "is the best place to encode how you and your team want Codex to work in a repository"; a good one covers "Engineering conventions and PR expectations" and "What done means and how to verify work". The review-and-test loop: "That guidance can come from either the prompt or `AGENTS.md`" | "if you keep reusing the same prompt or correcting the same workflow, it should probably become a skill"; skills suit "PR review against a checklist"                                                                                                                                                         | Review rules "don't replace tests, branch protections, or required approvals"                                                                                                        |
| agents.md | "Commit messages or pull request guidelines, security gotchas, large datasets, deployment steps: anything you'd tell a new teammate belongs here too." Its example has a "PR instructions" section                                                                                                         | —                                                                                                                                                                                                                                                                                                             | —                                                                                                                                                                                    |
| Google    | Antigravity, into which Gemini CLI was folded (`docs/research/ai-development.md`), loads `AGENTS.md` and `GEMINI.md` as always-on rules. "Write a **rule** for _constraints and invariants_ … Write a **skill** for _multi-step workflows_"                                                                | A `manual` rule loads only when mentioned, "ideal for release checklists or audit rubrics"; skills "Package multi-step procedures that load on demand"                                                                                                                                                        | Hooks "enforce rules, execute linters, or capture diagnostics", including at `Stop`                                                                                                  |
| AWS       | Kiro steering with `inclusion: always`: "Workspace-wide standards, technology preferences, security policies, and coding conventions"; `AGENTS.md` "always included"                                                                                                                                       | `inclusion: manual`, which also appears as a slash command: "Specialized workflows, troubleshooting guides, migration procedures"                                                                                                                                                                             | An Agent Stop hook to "Review changes made by agent and provide additional instructions"                                                                                             |

Jules, which `docs/research/ai-development.md` records as read-only from
2026-11-11, was not consulted. `CONTRIBUTING.md` is for people: agents.md
separates "README.md files are for humans … contribution guidelines" from
`AGENTS.md`'s "extra, sometimes detailed context coding agents need", and
no vendor source found tells an agent to read `CONTRIBUTING.md`
(UNVERIFIED absence); pulsar has none.

Anthropic also defines one repository file for pull request work:
`.claude/skills/steward/SKILL.md`, which `/ship`'s watch and PR Steward
"follow … as instructions, for example on which checks matter and how to
run the tests". It governs the watch after a pull request opens, not the
reviews before, and "Anyone who can merge to the repository can write that
file".

### Against pulsar's own rules

The vendors agree on a split: a short rule that must always hold goes in
the always-loaded file; a long procedure used now and then goes in a skill;
what must happen without exception goes in a hook or a gate. This
procedure sits between the first two. It is several steps, which points to
a skill, but it is pulsar's definition of done for every change, which
OpenAI and agents.md place in `AGENTS.md`, and it is short enough
(the four steps of "Before a pull request" become five) that the
context argument for a skill, "A long release procedure sitting in a skill
doesn't weigh on your unrelated bug fix", has little to save.

pulsar's rules decide the rest:

- **A skill** waits until "A recorded failure calls for one, and an eval
  … checks it" (`AGENTS.md`, "Deliberately not doing"), and the trigger in
  `docs/harness.md` is "The same procedure prompted repeatedly". Neither
  exists: the procedure is the maintainer's decision, not the answer to a
  failure. A skill would also be written under `.claude/skills/`, which the
  sandbox of agent sessions does not let them write.
- **A hook** cannot run the reviews: they are skills the model runs, and
  Anthropic's `prompt` and `agent` hooks ask "_another model_ to decide, so it isn't deterministic either". A
  command hook could only check that a record exists. The `main` ruleset
  already enforces the part that can be enforced, that every review thread
  is resolved.
- **A slash command** is now a skill in Claude Code, so the same rule
  applies.
- **`docs/harness.md`** is not loaded into an agent's context; `AGENTS.md`
  links it but does not import it. A procedure written only there would not
  reach the agent.

So the procedure goes in `AGENTS.md`, "Before a pull request", which is
where the current steps already are and where the existing `docs/harness.md`
rows point. If an agent skips or misorders the loop twice, that is the
trigger for a stronger control: an incident under "Incidents awaiting a
trigger", then a skill with its eval.

Sources: <https://code.claude.com/docs/en/memory>,
<https://code.claude.com/docs/en/best-practices>,
<https://code.claude.com/docs/en/features-overview>,
<https://code.claude.com/docs/en/ship-command>,
<https://learn.chatgpt.com/guides/best-practices>,
<https://learn.chatgpt.com/docs/third-party/github>, <https://agents.md/>,
<https://antigravity.google/docs/rules>,
<https://antigravity.google/docs/skills>,
<https://antigravity.google/docs/hooks>, <https://kiro.dev/docs/steering/>,
<https://kiro.dev/docs/hooks/types/>.

### Correction to harness.md's trigger table

"How controls are added" cites Anthropic for "The same procedure prompted
repeatedly → A skill". The features overview, as read on 2026-12-03, has
two rows for it: "You keep typing the same prompt to start a task → Save it
as a user-invocable skill" and "You paste the same playbook or multi-step
procedure into chat for the third time → Capture it as a skill". It also
says "A repeated mistake or a recurring review comment is a CLAUDE.md edit".
The table's meaning holds; only its wording is behind.

## Once, or in two files

No vendor source found recommends writing the same procedure in two
instruction files (UNVERIFIED absence). What they say points to one place
and links:

- Anthropic: "if two instructions contradict each other, Claude may pick
  one arbitrarily. Review your CLAUDE.md files … periodically to remove
  outdated or conflicting instructions." Imports "help you organize a long
  file but don't reduce its context cost". For the managed review's two
  files: "Put guidance you want applied in both places in `CLAUDE.md`, and
  keep `REVIEW.md` for rules specific to pull request review."
- OpenAI: "If `AGENTS.md` starts getting too large, keep the main file
  concise and reference task-specific markdown files for things like
  planning, code review, or architecture." The harness engineering post's
  `AGENTS.md` is a map into `docs/` (`docs/research/ai-development.md`).
- AWS: steering files "Link to live workspace files to keep Steering
  current" with `#[[file:…]]`. Google's rules take `@` references to files.
- agents.md: `AGENTS.md` should "complement existing README and docs".

pulsar already works this way: `AGENTS.md` says "This file is a map. Detail
lives where it is linked", and each review row in `docs/harness.md` cites
"step N in `AGENTS.md`" and gives the why and the evidence, which
`AGENTS.md` does not. The procedure belongs in `AGENTS.md` alone; the
`docs/harness.md` rows describe each control and point to its step.

Sources: <https://code.claude.com/docs/en/memory>,
<https://code.claude.com/docs/en/code-review-customize>,
<https://learn.chatgpt.com/guides/best-practices>,
<https://kiro.dev/docs/steering/>, <https://antigravity.google/docs/rules>,
<https://agents.md/>.

## What pulsar takes from this

Proposals for the maintainer to decide.

**1. `AGENTS.md`, "Before a pull request", replaced by:**

```markdown
## Before a pull request

1. Review the diff against its spec with `/mattpocock-skills:code-review`.
2. Commit, then run `/security-review`; it reviews committed changes only.
3. Open the pull request, then review it with the review bundled with
   Claude Code: `/code-review high --comment <number>`. Fix each finding or
   reply why not, push, and resolve its thread.
4. If it reported anything, do the same with `/code-review medium`, then
   with `/code-review low` until a review reports nothing, at most three
   times. If the third `low` still reports something, stop and ask the
   maintainer.
5. Keep a "Reviews" section in the pull request's description: for each
   review run, how many findings it reported, how many were fixed and how
   many were not changed, and why. Update it after each run. The maintainer
   adds the time they spent reviewing before merging.
```

Every bundled run names its level, so none depends on the level typed last,
and every run reviews the pull request, which it reads with `gh pr diff`:
fixes must be pushed before the next run sees them. `--comment` keeps each
finding as a thread, which the ruleset requires resolved and the "Reviews"
section counts.

**2. A decision the wording leaves to the maintainer: what "reports
nothing" means.** As proposed, any finding, including a Nit or a
Pre-existing one, continues the loop. Anthropic's managed review stops on a
narrower test: it skips a new review when "no Important finding from the
earlier review is still open", and its merge gate counts Important findings
only, after warning that "A reviewer that's asked to find problems will
always find _something_". If the maintainer prefers that test, step 4
becomes "If it reported an Important finding, …" and "until a review reports
no Important finding".

**3. What the levels do on Opus 5.5, for the maintainer's information.** In
2.1.334, `medium` runs the same recipe as `high` at lower model effort, and
`low` reads only the diff's hunks, skips test files and CLAUDE.md
conventions, and reports at most four findings. So the falling levels
narrow each pass: a clean `low` run means no correctness bug visible in a
non-test hunk, not that a `high` run would find nothing. These are internals
of one release and may change; the proposal does not depend on them.

**4. `docs/harness.md`.** Replace the bundled review's row and update two
others:

| Control                                                | Kind                | Why                                                                                                                                                                                                                                                                        | Evidence                                                                                                                                                                                                                                                                                                                                                                                  |
| ------------------------------------------------------ | ------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `/code-review --comment` (bundled) on PRs, repeated    | Sensor, inferential | Correctness review of the pull request, findings posted as inline comments: at `high`, then while each run finds something at `medium` and at `low` up to three times, the maintainer deciding after that; steps 3 and 4 in `AGENTS.md`, run locally until CI runs it (#1) | Maintainer's decision for the levels, their order and the cap. Vendor practice for reviewing again after fixes and for a capped loop that hands off to a person: Anthropic's Code Review re-reviews after a push and skips when no Important finding is open; OpenAI's repair loops stop at a maximum number of attempts or hand off to a human reviewer (`docs/research/review-loop.md`) |
| `/security-review` before a PR                         | Sensor, inferential | Anthropic runs it on its own pull requests; step 2 in `AGENTS.md`                                                                                                                                                                                                          | Vendor practice: Anthropic runs it on its own pull requests. The bundled command is `claude-code-security-review`'s own `security-review.md` with three changes; the two catches Anthropic published were by that repository's GitHub action, which runs a different prompt with much of the same wording (`docs/research/review-loop.md`)                                                |
| A "Reviews" section in each pull request's description | Record              | What each review run found, fixed and left unchanged, and the maintainer's review time; step 5 of "Before a pull request" in `AGENTS.md` (#4)                                                                                                                              | Unchanged                                                                                                                                                                                                                                                                                                                                                                                 |

The `mattpocock-skills:code-review` row keeps "step 1". The paragraph after
the table, "Running three reviews, in this order, is the maintainer's
decision", becomes "Running these reviews, in this order and at these
levels, is the maintainer's decision", and the rest of it still holds.

**5. A changelog entry in `docs/harness.md`:**

```markdown
- Maintainer's decision, 2026-12-03: "Before a pull request" repeats the
  bundled `/code-review` after fixes, at `high`, then `medium`, then `low`
  up to three times, stopping at the first run that reports nothing and
  asking the maintainer if the third `low` run still reports something.
  `/security-review` runs after committing, since it reviews committed
  changes only. The survey is `docs/research/review-loop.md`, which also
  establishes that the bundled `/security-review` is the
  `claude-code-security-review` repository's command with three changes.
```

**6. Not proposed:** a skill, a subagent or a hook for the loop, for the
reasons under "Against pulsar's own rules"; and a second copy of the steps
in `docs/harness.md`. The UNVERIFIED sentence about `/security-review` in
`docs/research/evals.md` ("Third-party skills and plugins") can point here.
