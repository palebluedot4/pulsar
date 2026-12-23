# Review loop: how many reviews, at what level, and where the procedure lives

Surveyed 2026-12-03 for the procedure in "Before a pull request" in
`AGENTS.md`: a review against the spec, `/security-review`, then the bundled
`/code-review` at `high`, `medium`, and `low` up to three times. Rechecked on
2026-12-23. It answers four questions. What does each bundled review do
today? What do the vendors and published measurements say about repeating a
review, capping the rounds, lowering the level and adding reviewers? Where
does a mandatory per-change procedure go? And is pulsar's procedure still the
best supported one for a repository with one maintainer? Which tools exist,
their versions and how they update is `docs/research/code-review-tools.md`.

Sources, read on 2026-12-23: Claude Code's documentation at
code.claude.com/docs, its changelog (latest entry 2.1.357, 2026-12-23) and
the prompts embedded in the 2.1.356 binary; Anthropic's posts at claude.dev;
`anthropics/claude-code-security-review` at `a0362462011c` (2026-12-22);
OpenAI's Codex documentation and cookbook; GitHub's Copilot documentation and
blog; Kiro's and Antigravity's documentation; agents.md; four arXiv papers;
and the "Reviews" sections of pulsar's own pull requests. Anything not
confirmed is marked **UNVERIFIED**, and an absence that could not be
confirmed is marked "(UNVERIFIED absence)".

## What the levels of `/code-review` do in 2.1.356

The documentation says only that `low` reports the findings the review is
"most confident in" and that "From `medium` through `max`, the review
broadens coverage". The binary says more:

| Level    | What the prompt asks for                                                                                                                                                                                                       |
| -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `low`    | "1 diff pass (bugs) → no verify". One tool call reads the diff; test and fixture hunks are skipped, "test-file changes are not reviewed at this level"; "No subagents, no full-file reads"; bugs "visible from the hunk alone" |
| `medium` | No recipe of its own was found in 2.1.356. In 2.1.334 it was `high`'s recipe at a lower model effort; that this still holds is **UNVERIFIED**                                                                                  |
| `high`   | "4 inline angles (bugs + conventions) → dedup (no verify)": three angles for bugs and one for `CLAUDE.md`, in the reviewer's own context                                                                                       |
| `xhigh`  | Six inline angles, then a sweep for what they missed                                                                                                                                                                           |
| `max`    | The six angles as independent finders, a verification vote on each candidate, then the sweep; run it only when asked                                                                                                           |

These are undocumented internals of one release, and that Opus 5.6 gets
these default recipes is inferred, not read. What the documentation and the
binary agree on is enough: a `low` run is a narrower review, not a cheaper
repeat of `high`. It cannot tell whether a fix is right in the code around
it, and it does not read a changed test.

Two changes since the survey alter what a run reports. On Opus 5.5 or later,
nits and pre-existing bugs are hidden below `max` (2.1.348 in the terminal,
2.1.352 in VS Code), and a finding with no label is an important one
(2.1.347). So "a review reports no Important finding" now means, by default,
that it lists nothing unlabeled, and usually that it lists nothing.

Sources: <https://code.claude.com/docs/en/code-review-local>,
<https://code.claude.com/docs/en/changelog>.

## Repeating a review

### What the vendors say

| Source                                                                       | Rounds and stopping                                                                                                                                                                                                         | Scope or level of a later round                                                                                                                                             |
| ---------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anthropic, "How the Claude Code team does code review" (2026-10-15)          | "Review has to converge." "A round cap. After three rounds, the reviewer asks the author to step back and reconsider the approach." Several rounds by default "can be worthwhile on a risky change, but not on every PR"    | "Diff-only re-review after the first few passes"; "No repeats of findings already posted". To others: "Cap review rounds; after the first few, re-review only the new diff" |
| Anthropic, "How the Claude Code team thinks about verification" (2026-11-16) | "If a check is still failing after three rounds, Claude stops and brings in a human."                                                                                                                                       | "We point each pass at context from earlier rounds and past failures rather than re-checking everything from scratch. It's cheaper and finds more."                         |
| Anthropic, "Our PRs doubled every 45 days" (2026-12-08)                      | Works to lower the number of rounds, and counts it                                                                                                                                                                          | "later rounds focus on the new changes, without reopening findings that were already closed"; Important findings "rather than nits or pre-existing issues"                  |
| Anthropic, Code Review (documentation)                                       | After a push that changes no line, skips the review when "no Important finding from the earlier review is still open"                                                                                                       | A review after a push "focuses on what changed since the last review and posts fewer nits and pre-existing findings"                                                        |
| Anthropic, "Unhobbling agent harnesses" (Lance Martin, 2026-12-08)           | "Run checks on finished work against clear completion criteria." "Send specific verification failures back to Claude, and limit retries." "Avoid redundant verification instructions or intermediate quality review steps." | —                                                                                                                                                                           |
| Anthropic, `/ship`                                                           | One review, `high` by default, then a watch that fixes what comes in; no second review of its fixes is described (UNVERIFIED absence)                                                                                       | —                                                                                                                                                                           |
| OpenAI, "Build iterative repair loops with Codex" (cookbook, undated)        | A loop stops when "validation passes, the loop reaches a maximum number of attempts, the remaining delta stops changing, or the next decision needs human review"                                                           | None found (UNVERIFIED absence). Codex on GitHub "flags only P0 and P1 issues"                                                                                              |
| GitHub, Copilot code review                                                  | Reviews once unless set to review new pushes; a re-review "may repeat the same comments again"                                                                                                                              | Lite "for frequent review while you're iterating", then Balanced and Max "as you get closer to final"; the level can also follow the change's risk                          |
| AWS, Kiro reviewer (Preview, 2026-12-01)                                     | "Fix until clean: Kiro fixes the findings and reviews again until nothing blocks", up to 20 iterations a review                                                                                                             | None found (UNVERIFIED absence)                                                                                                                                             |
| Google                                                                       | No guidance on repeated agent reviews found (UNVERIFIED absence)                                                                                                                                                            | —                                                                                                                                                                           |

Three things follow:

- **Reviewing again after fixes is common practice, and three rounds is the
  published cap.** Anthropic gives it twice.
- **Later rounds narrow in scope, not in level.** Anthropic reviews the new
  diff. No vendor source found lowers the effort from round to round
  (UNVERIFIED absence), and GitHub orders its tiers the other way: light
  while the change is moving, thorough before the merge.
- **The stop is a blocking finding**, not any finding.

Why the scope matters: one of Anthropic's pull requests "went through more
than fifty rounds of review and fixes overnight", and "about 59%" of what the
reviewer kept flagging "was code that had been there since the reviewer's
first pass. The reviewer was rarely finding new bugs, it was finding a few
more old ones each round."

### What has been measured

| Measurement                                                     | Result                                                                                                                                                                                         | What it does not show                                                                  |
| --------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| GitHub, ReviewBench (2026-11-30)                                | Repeated independent runs of one reviewer show "diminishing returns after the third run". Mixing two vendors' models at \$3 a pull request finds 66.2% of critical bugs, against 61.3% for one | Runs over one state of the code, merged into one review; not rounds with fixes between |
| SWR-Bench, 1,000 pull requests (arXiv 2509.01494v2, 2026-06-05) | Merging ten runs of one model raises F1 by 43.67% and recall by 118.83%                                                                                                                        | The same; and F1 is still 21.91%, on Gemini 2.5 Flash                                  |
| "Is Three the Magic Number?" (arXiv 2607.05197, 2026-07-06)     | "the first three to four repair iterations account for most achievable gains"                                                                                                                  | Repair from compiler errors and test failures, on low-cost models; not from review     |
| SWE-Review (arXiv 2607.06065, 2026-07-07)                       | Up to four rounds of review and revision raise the share of issues resolved from 22.9% to 38.4%                                                                                                | Small open models, whose first attempts fail far more often                            |
| Adversarial Review (arXiv 2608.18167, 2026-08-16)               | A reviewer and a critic that must disagree on evidence beat a five-agent team                                                                                                                  | A workshop paper on benchmarks                                                         |
| "Unhobbling agent harnesses" (2026-12-08)                       | A reviewer of every tool call "raised cost per ticket by ~89% and didn't improve accuracy"                                                                                                     | A toy support-desk benchmark; says nothing of reviewing a finished pull request        |

No source found measures successive rounds of review and fixes on pull
requests at falling effort, or what a second kind of reviewer adds to a
first (UNVERIFIED absence).

Sources: <https://claude.dev/blog/solving-code-review-at-anthropic/>,
<https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/>,
<https://claude.dev/blog/our-prs-doubled-every-45-days/>,
<https://claude.dev/blog/unhobbling-agent-harnesses/>,
<https://code.claude.com/docs/en/code-review-pull-requests>,
<https://code.claude.com/docs/en/ship-command>,
<https://developers.openai.com/cookbook/examples/codex/build_iterative_repair_loops_with_codex>,
<https://learn.chatgpt.com/docs/third-party/github>,
<https://github.blog/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/>,
<https://docs.github.com/en/copilot/how-tos/use-copilot-agents/request-a-code-review/use-code-review>,
<https://kiro.dev/changelog/page/4/>, <https://arxiv.org/abs/2509.01494>,
<https://arxiv.org/abs/2607.05197>, <https://arxiv.org/abs/2607.06065>,
<https://arxiv.org/abs/2608.18167>.

## One reviewer or several

Anthropic argues against a second reviewer for the same job: "Adding a
second, more expensive, reviewer on top of the primary one is often a worse
approach than tuning the primary. Instead, we have a `REVIEW.md`". It does
separate jobs: before a pull request its team runs skills where "one hunts
for bugs, one simplifies the diff, and one checks the behavior end to end",
and "Security gets its own automated review too". Its best practices describe
a review "against your spec" as a different request from a hunt for bugs, and
warn that "A reviewer that's asked to find problems will always find
_something_. If you fix every finding, you end up with extra abstraction
layers and tests for cases that can't happen." GitHub's measurement favors
several independent reviewers, but merged into one review, and the gain it
reports is from mixing two vendors' models, which `AGENTS.md` leaves until
calibration shows a blind spot.

pulsar's three reviews have three jobs: the spec and the documented rules,
vulnerabilities, and bugs. They overlapped in one place, breaches of
`AGENTS.md`, but the bundled review grades those as nits and now hides them,
so step 1 is where they are found.

### What pulsar's own reviews found

From the "Reviews" sections of the pull requests from #66 (2026-11-09) to
#113 (2026-12-04), as their authors, agents, counted them:

| Review                          | Pull requests | Reported | Fixed | Note                                                                                 |
| ------------------------------- | ------------: | -------: | ----: | ------------------------------------------------------------------------------------ |
| `mattpocock-skills:code-review` |            22 |      309 |   209 | Both axes; a few findings are counted on both                                        |
| `/security-review`              |            21 |        0 |     0 | One run suggested an optional hardening, which was applied (#96)                     |
| `/code-review high`             |            21 |      154 |   126 | All before nits were hidden                                                          |
| `/code-review medium`           |             1 |        3 |     2 | #113, the only pull request reviewed since the loop was adopted; all three were Nits |
| `/code-review low`              |             0 |        — |     — | Never run                                                                            |

"Fixed" says that someone acted, not that the finding mattered. Three things
can still be read from it:

- **Both of the reviews that report anything earn their place.**
- **`/security-review` has found nothing in 21 runs.** That is what its
  prompt aims at, findings it is more than 80% confident are exploitable, and
  several of the diffs were documentation, which it excludes. It is not
  evidence that there was nothing to find: `/code-review high` found that a
  POSTed `id_token_hint` reached a URL (#80), where `/security-review` had
  reported nothing.
- **The loop beyond `high` is untested.** Its one second round found only
  nits, which the review no longer shows.

## `/security-review`

It reviews `git diff origin/HEAD...`, the commits on the branch: uncommitted
changes are not in it, so it runs after committing, and it stops with an
error if `origin/HEAD` is missing. Claude asks before running it (2.1.323).

**Verified for 2.1.356, as it was for 2.1.334:** the bundled prompt is the
`claude-code-security-review` repository's
`.claude/commands/security-review.md` with three changes: how the allowed
tools are written, `git diff origin/HEAD...` in place of `git diff
--merge-base origin/HEAD`, and a final line that is no longer in the text.
Every other line of the prompt is the same.

The repository's GitHub action is a different program. It builds its own
prompt in `claudecode/prompts.py`, filters findings by regular expression,
and sends each to a separate Claude call. Much of the wording is shared, but
the two catches Anthropic published (`docs/research/evals.md`) were the
action's, so they are evidence for a sibling of the command, not for it. The
action's default model became Opus 5.6 on 2026-12-22; the command uses the
session's.

The command also skips findings in documentation, denial of service and rate
limiting, so a clean run on a Markdown-only change says nothing.

Anthropic now offers two plugins as well: `security-guidance`, which reviews
each turn and each commit Claude makes, and `claude-security`, which scans a
whole codebase. Both add reviewers; nothing recorded in pulsar calls for one.

Sources: <https://code.claude.com/docs/en/commands>,
<https://code.claude.com/docs/en/errors>,
<https://github.com/anthropics/claude-code-security-review/blob/a0362462011c/.claude/commands/security-review.md>,
<https://github.com/anthropics/claude-code-security-review/tree/a0362462011c/claudecode>,
<https://code.claude.com/docs/en/security-guidance>,
<https://code.claude.com/docs/en/claude-security>.

## Where a mandatory per-change procedure goes

| Vendor    | Always-loaded file                                                                                                                                                                                              | Procedure on demand                                                                                        | Enforced                                                                                                                                                                                       |
| --------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anthropic | `CLAUDE.md` or `AGENTS.md`: "facts Claude should hold in every session". "If an entry is a multi-step procedure or only matters for one part of the codebase, move it to a skill or a path-scoped rule instead" | "You paste the same playbook or multi-step procedure into chat for the third time → Capture it as a skill" | "For a rule you don't want left to Claude's judgment, use a hook, a deny rule, or a managed setting. `CLAUDE.md` is for guidelines, and Claude is allowed to decide a guideline doesn't apply" |
| OpenAI    | `AGENTS.md` "is the best place to encode how you and your team want Codex to work in a repository", including "What done means and how to verify work"                                                          | "if you keep reusing the same prompt or correcting the same workflow, it should probably become a skill"   | Review rules "don't replace tests, branch protections, or required approvals"                                                                                                                  |
| agents.md | "Commit messages or pull request guidelines, security gotchas …: anything you'd tell a new teammate belongs here too"                                                                                           | —                                                                                                          | —                                                                                                                                                                                              |
| Google    | Antigravity: "Write a rule for constraints and invariants"                                                                                                                                                      | "Write a skill for multi-step workflows"                                                                   | Hooks "enforce rules, execute linters"                                                                                                                                                         |
| AWS       | Kiro steering, always included: "Workspace-wide standards, technology preferences, security policies, and coding conventions"                                                                                   | Manual steering files, which "also appear as slash commands"                                               | An Agent Stop hook                                                                                                                                                                             |

The vendors agree on a split: what must always hold goes in the always-loaded
file, a long procedure used now and then in a skill, and what must happen
without exception in a hook or a gate. This procedure is several steps, but
it is pulsar's definition of done for every change and it is short, so it
stays in `AGENTS.md`:

- **A skill** waits until "A recorded failure calls for one, and an eval …
  checks it" (`AGENTS.md`), and there is none.
- **A hook** cannot run the reviews. Anthropic's team has "a commit gate that
  can block a commit if the session did not contain `/code-review` or
  `/verify`", which checks that a review ran. If an agent skips or misorders
  the steps twice, that is the control to copy. The `main` ruleset already
  requires every thread resolved.
- **`docs/harness.md`** is not loaded into an agent's context, so it records
  why each review exists and points to its step. No vendor source found
  recommends writing one procedure in two files (UNVERIFIED absence);
  OpenAI's advice for a long `AGENTS.md` is to "keep the main file concise
  and reference task-specific markdown files".

Sources: <https://code.claude.com/docs/en/memory>,
<https://code.claude.com/docs/en/best-practices>,
<https://code.claude.com/docs/en/features-overview>,
<https://learn.chatgpt.com/guides/best-practices>, <https://agents.md/>,
<https://antigravity.google/docs/rules>,
<https://antigravity.google/docs/hooks>, <https://kiro.dev/docs/steering/>,
<https://kiro.dev/docs/hooks/types/>.

## What pulsar takes from this

**Decided on 2026-12-03** (#113): "Before a pull
request" repeats the bundled `/code-review` after fixes, at `high`, then
`medium`, then `low` up to three times, stopping at the first run that
reports no Important finding, and asks the maintainer if the third `low` run
still reports one. `/security-review` runs after committing. The procedure is
written in `AGENTS.md` alone. The falling levels were the maintainer's
choice; this survey found no source for them.

### The evidence for and against each step

| Step today                        | For                                                                                                            | Against                                                                                                                                                            | Judgment                                  |
| --------------------------------- | -------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------- |
| 1. Spec review, before committing | A different job from bug hunting, by a fresh context; the highest yield here                                   | The installed version reads only commits, so before the commit it sees nothing or part of the change (`docs/research/code-review-tools.md`)                        | Keep, after the commit                    |
| 2. `/security-review`             | Anthropic runs a separate security review and recommends the command; pulsar is an authorization server        | Nothing in 21 runs; cannot report on documentation                                                                                                                 | Keep for changes to code or configuration |
| 3. `/code-review high` on the PR  | Vendor practice; 126 of 154 findings acted on; `high` is `/ship`'s default                                     | —                                                                                                                                                                  | Keep                                      |
| 4. Again after fixes              | Anthropic, OpenAI and Kiro all describe checking again after a fix; a fix is new code that nobody has reviewed | "not on every PR"                                                                                                                                                  | Keep, only after an Important finding     |
| 4. At `medium`, then `low`        | Cheaper; fewer false positives at `low`                                                                        | No source lowers the level; GitHub raises it toward the merge; `low` skips tests and the code around a hunk, so it is less likely to catch a wrong fix (inference) | Replace: same level, only what is new     |
| 4. Up to four further rounds      | A cap exists, and then a person decides                                                                        | `high`, `medium` and three `low` runs are five rounds; the published cap is three, and measured gains fall off after about three                                   | Three rounds in all                       |
| 5. The "Reviews" section          | The only measurement pulsar has of what each review yields                                                     | —                                                                                                                                                                  | Keep                                      |

### Recommended procedure

For the maintainer to decide; it is a smaller procedure than today's:

```markdown
## Before a pull request

1. Commit.
2. Review the commits against their spec with
   `/mattpocock-skills:code-review`. If they change code or configuration,
   also run `/security-review`. Fix, and commit.
3. Open the pull request, then review it with the review bundled with
   Claude Code: `/code-review high --comment <number>`. Fix each finding or
   reply why not, push, and resolve its thread.
4. If it reported an Important finding (one not labeled Nit or
   Pre-existing), review only the commits made since:
   `/code-review high <last reviewed commit>..HEAD`. Do this at most twice.
   If the second still reports one, stop and ask the maintainer.
5. Keep a "Reviews" section in the pull request's description, as today.
```

#125 took it, but for step 4: its rounds run at `medium`, the maintainer's
choice, over the whole branch, `origin/main...HEAD`, and the fixes of every
round are pushed once.

- **Cost.** At most three bundled runs instead of five, the later ones over a
  few commits instead of the whole pull request.
- **What it gives up.** A range is not a pull request, so `--comment` is
  ignored and step 4's findings go in the "Reviews" section, not in threads
  the ruleset holds open. If the threads matter more, repeat step 3's command
  instead: it posts them, at the price of reading the whole change again.
- **Small changes.** The maintainer has skipped steps 2 and 3 for a
  documentation change (#71) and every review for version bumps (#114, #115).
  Matching the review to the risk is Anthropic's and GitHub's advice too;
  writing the exception into `AGENTS.md` would make the rule literally true.
- **`REVIEW.md`: not yet.** It is the vendors' answer to a reviewer that
  misses or wrongly raises the same thing. None is recorded. When one is,
  write the rule there before adding a reviewer or a round.
- **Measuring it.** `/eval-builder` now automates the replay that
  `docs/harness.md` calls too expensive, but asks for at least 20 pull
  requests that introduced a known bug, which pulsar does not have. The
  "Reviews" sections remain the measurement. After about ten more pull
  requests, drop step 4 if its runs have found nothing Important.

`docs/harness.md` would change with it: its control for the repeated review
cites vendor practice for a cap of three rounds, but three `low` runs after
`high` and `medium` make five.

## Rechecked 2026-12-23

Changed, old -> new:

- The falling levels, "the proposal does not depend on them" -> advised
  against, because no source supports them and later rounds should narrow in
  scope instead (Anthropic's posts of 2026-10-15, 2026-11-16 and 2026-12-08;
  GitHub, 2026-11-30).
- The round cap, no number from a vendor in this survey -> three, from two
  Anthropic posts that `docs/harness.md` already cites for it; pulsar's loop
  allows five bundled runs.
- What a run reports: Important, Nit and Pre-existing -> only important
  findings by default on Opus 5.5 or later (2.1.347, 2.1.348, 2.1.352).
- `/code-review` with no target compared with the upstream branch in the
  documentation -> the documentation now says `origin`'s default branch, as
  the binary already did; it also now says the review follows `REVIEW.md`.
- `claude-code-security-review` at `0c6a49f` -> `a0362462011c`, which changes
  the action's default model; the command's file is unchanged.
- Anthropic's "make it a hook, a deny rule, or a managed setting" -> "For a
  rule you don't want left to Claude's judgment, use a hook, a deny rule, or
  a managed setting" (best practices).
- New: published measurements, the yields recorded in pulsar's pull requests,
  and vendor guidance from GitHub and Kiro.
- Cut: the changelog table from 2.1.328 to 2.1.334, corrections since applied
  to other surveys, the proposed `docs/harness.md` rows, since adopted, and
  detail on prompts that no longer informs a decision. Git history has them.

Confirmed unchanged: the bundled `/security-review` prompt; the `low` and
`high` recipes, by their wording in 2.1.356; the three severities; OpenAI's
repair loop; and where the vendors put a per-change procedure.

Not checked: how `medium` differs from `high` in 2.1.356, and which recipe
Opus 5.6 is given. No review was run for this recheck.
