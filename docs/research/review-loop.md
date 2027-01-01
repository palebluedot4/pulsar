---
checked: 2026-12-23
decides: []
watches: claude-code
---

# Review loop: how many reviews, at what level, and where the procedure lives

**Replaced in January 2027.** The procedure is no longer in `AGENTS.md`. The skill
`review-change`, from the template
[nebula](https://github.com/palebluedot4/nebula/tree/main/docs/research),
picks a level from the diff: no review, one, or up to three rounds of
`/code-review high`, so the later rounds no longer run at `medium`. Its `code-review.md`
is the survey behind it, and uses the counts below.

Surveyed 2026-12-03 for the procedure in "Before a pull request" in
`AGENTS.md`, and rechecked on 2026-12-23. It answers four questions. What
does each bundled review do? What do the vendors and published measurements
say about repeating a review, capping the rounds, lowering the level and
adding reviewers? Where does a mandatory per-change procedure go? And which
procedure is best supported for a repository with one maintainer?

Sources, read on 2026-12-23: Claude Code's documentation at
code.claude.com/docs, its changelog (latest entry 2.1.357, 2026-12-23) and
the prompts embedded in the 2.1.356 binary; Anthropic's posts at claude.dev;
`anthropics/claude-code-security-review` at `a0362462011c` (2026-12-22);
OpenAI's Codex documentation and cookbook; GitHub's Copilot documentation and
blog; Kiro's and Antigravity's documentation; agents.md; four arXiv papers;
and the "Reviews" sections of pulsar's own pull requests. Anything not
confirmed is marked **UNVERIFIED**, and an absence that could not be
confirmed is marked "(UNVERIFIED absence)".

## What was decided

The procedure is written in `AGENTS.md` alone. #113 first adopted a loop on
2026-12-03: `high`, then `medium`, then `low` up to three times. The recheck
advised against it, and #125 replaced it:

- **Commit first.** The spec review and `/security-review` read only commits.
- **Three reviews with three jobs:** the spec and the documented rules,
  vulnerabilities (only when code or configuration changes), and bugs, with
  `/code-review high` on the pull request.
- **Again only after an Important finding, at most twice**, so three rounds in
  all; then the maintainer decides.
- **The later rounds run at `medium`**, the maintainer's choice, over the
  whole branch, `origin/main...HEAD`, and the fixes of every round are pushed
  once. The survey recommended the same level over only the commits made
  since, and found no source that lowers the level.

## What the levels of `/code-review` do in 2.1.356

The documentation says only that `low` reports the findings the review is
"most confident in" and that "From `medium` through `max`, the review
broadens coverage". The binary says more:

- **`low`**: "1 diff pass (bugs) → no verify". Test and fixture hunks are
  skipped, and "No subagents, no full-file reads".
- **`medium`**: no recipe of its own was found in 2.1.356. In 2.1.334 it was
  `high`'s recipe at a lower model effort; that this still holds is
  **UNVERIFIED**.
- **`high`**: "4 inline angles (bugs + conventions) → dedup (no verify)":
  three angles for bugs and one for `CLAUDE.md`, in the reviewer's own
  context.

These are undocumented internals of one release, and that Opus 5.6 gets
these default recipes is inferred, not read. They are enough to reject `low`
for a later round: it is a narrower review, not a cheaper repeat of `high`.
It cannot tell whether a fix is right in the code around it, and it does not
read a changed test.

On Opus 5.5 or later, nits and pre-existing bugs are hidden below `max`
(2.1.348 in the terminal, 2.1.352 in VS Code), and a finding with no label
is an important one (2.1.347). So "a review reports no Important finding"
means, by default, that it lists nothing unlabeled, and usually that it lists
nothing.

Sources: <https://code.claude.com/docs/en/code-review-local>,
<https://code.claude.com/docs/en/changelog>.

## Repeating a review

### What the vendors say

- **Anthropic, "How the Claude Code team does code review"** (2026-10-15):
  "A round cap. After three rounds, the reviewer asks the author to step back
  and reconsider the approach." Several rounds by default "can be worthwhile
  on a risky change, but not on every PR". To others: "Cap review rounds;
  after the first few, re-review only the new diff".
  <https://claude.dev/blog/solving-code-review-at-anthropic/>
- **Anthropic, "How the Claude Code team thinks about verification"**
  (2026-11-16): "If a check is still failing after three rounds, Claude stops
  and brings in a human."
  <https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/>
- **Anthropic, "Our PRs doubled every 45 days"** (2026-12-08): "later rounds
  focus on the new changes, without reopening findings that were already
  closed"; Important findings "rather than nits or pre-existing issues".
  <https://claude.dev/blog/our-prs-doubled-every-45-days/>
- **OpenAI, "Build iterative repair loops with Codex"** (cookbook, undated):
  a loop stops when "validation passes, the loop reaches a maximum number of
  attempts, the remaining delta stops changing, or the next decision needs
  human review".
  <https://developers.openai.com/cookbook/examples/codex/build_iterative_repair_loops_with_codex>
- **GitHub, Copilot code review**: Lite "for frequent review while you're
  iterating", then Balanced and Max "as you get closer to final".
  <https://docs.github.com/en/copilot/how-tos/use-copilot-agents/request-a-code-review/use-code-review>
- **AWS, Kiro reviewer** (Preview, 2026-12-01): "Fix until clean: Kiro fixes
  the findings and reviews again until nothing blocks", up to 20 iterations a
  review. <https://kiro.dev/changelog/page/4/>
- **Google**: no guidance on repeated agent reviews found (UNVERIFIED
  absence).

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

- GitHub, ReviewBench (2026-11-30): repeated independent runs of one reviewer
  show "diminishing returns after the third run". These are runs over one
  state of the code, merged into one review, not rounds with fixes between.
  <https://github.blog/ai-and-ml/github-copilot/more-agents-fewer-blind-spots-inside-github-copilot-code-review/>
- "Is Three the Magic Number?" (arXiv 2607.05197, 2026-07-06): "the first
  three to four repair iterations account for most achievable gains". This is
  repair from compiler errors and test failures, on low-cost models, not from
  review. <https://arxiv.org/abs/2607.05197>
- SWE-Review (arXiv 2607.06065, 2026-07-07): up to four rounds of review and
  revision raise the share of issues resolved from 22.9% to 38.4%, on small
  open models, whose first attempts fail far more often.
  <https://arxiv.org/abs/2607.06065>

No source found measures successive rounds of review and fixes on pull
requests at falling effort, or what a second kind of reviewer adds to a
first (UNVERIFIED absence).

## One reviewer or several

Anthropic argues against a second reviewer for the same job: "Adding a
second, more expensive, reviewer on top of the primary one is often a worse
approach than tuning the primary. Instead, we have a `REVIEW.md`". It does
separate jobs: before a pull request its team runs skills where "one hunts
for bugs, one simplifies the diff, and one checks the behavior end to end",
and "Security gets its own automated review too". Its best practices describe
a review "against your spec" as a different request from a hunt for bugs
(<https://code.claude.com/docs/en/best-practices>). GitHub's measurement
favors several independent reviewers, but merged into one review, and the
gain it reports is from mixing two vendors' models, which `AGENTS.md` leaves
until calibration shows a blind spot.

pulsar's three reviews have three jobs. They overlapped in one place,
breaches of `AGENTS.md`, but the bundled review grades those as nits and now
hides them, so the spec review is where they are found.

### What pulsar's own reviews found

From the "Reviews" sections of the pull requests from #66 (2026-11-09) to
#113 (2026-12-04), as their authors, agents, counted them:

| Review                          | Pull requests | Reported | Fixed | Note                                                             |
| ------------------------------- | ------------: | -------: | ----: | ---------------------------------------------------------------- |
| `mattpocock-skills:code-review` |            22 |      309 |   209 | Both axes; a few findings are counted on both                    |
| `/security-review`              |            21 |        0 |     0 | One run suggested an optional hardening, which was applied (#96) |
| `/code-review high`             |            21 |      154 |   126 | All before nits were hidden                                      |
| `/code-review medium`           |             1 |        3 |     2 | #113; all three were Nits                                        |

"Fixed" says that someone acted, not that the finding mattered. Three things
can still be read from it:

- **Both of the reviews that report anything earn their place.**
- **`/security-review` has found nothing in 21 runs.** That is what its
  prompt aims at, findings it is more than 80% confident are exploitable, and
  several of the diffs were documentation, which it excludes. It is not
  evidence that there was nothing to find: `/code-review high` found that a
  POSTed `id_token_hint` reached a URL (#80), where `/security-review` had
  reported nothing.
- **The loop beyond `high` was untested** by #113. Its one second round found
  only nits, which the review no longer shows.

## `/security-review`

It reviews `git diff origin/HEAD...`, the commits on the branch: uncommitted
changes are not in it, so it runs after committing, and it stops with an
error if `origin/HEAD` is missing. It is kept because Anthropic runs a
separate security review and recommends the command, and pulsar is an
authorization server. It skips findings in documentation, denial of service
and rate limiting, so a clean run on a Markdown-only change says nothing.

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
action's, so they are evidence for a sibling of the command, not for it.

Sources: <https://code.claude.com/docs/en/commands>,
<https://code.claude.com/docs/en/errors>,
<https://github.com/anthropics/claude-code-security-review/blob/a0362462011c/.claude/commands/security-review.md>,
<https://github.com/anthropics/claude-code-security-review/tree/a0362462011c/claudecode>.

## Where a mandatory per-change procedure goes

The vendors agree on a split: what must always hold goes in the always-loaded
file, a long procedure used now and then in a skill, and what must happen
without exception in a hook or a gate. Anthropic: "If an entry is a
multi-step procedure or only matters for one part of the codebase, move it to
a skill or a path-scoped rule instead", and "For a rule you don't want left
to Claude's judgment, use a hook, a deny rule, or a managed setting."
OpenAI's `AGENTS.md` includes "What done means and how to verify work", and
agents.md's "Commit messages or pull request guidelines".

This procedure is several steps, but it is pulsar's definition of done for
every change and it is short, so it stays in `AGENTS.md`:

- **A skill** waits until "A recorded failure calls for one, and an eval …
  checks it" (`AGENTS.md`), and there is none.
- **A hook** cannot run the reviews. Anthropic's team has "a commit gate that
  can block a commit if the session did not contain `/code-review` or
  `/verify`", which checks that a review ran.
- **`docs/harness.md`** is not loaded into an agent's context, so it records
  why each review exists and points to its step. No vendor source found
  recommends writing one procedure in two files (UNVERIFIED absence).

Sources: <https://code.claude.com/docs/en/memory>,
<https://code.claude.com/docs/en/best-practices>,
<https://code.claude.com/docs/en/features-overview>,
<https://learn.chatgpt.com/guides/best-practices>, <https://agents.md/>.

## What was rejected

- **`low` for later rounds:** it skips tests and the code around a hunk, so it
  is less likely to catch a wrong fix (inference).
- **Five bundled runs**, as `high`, `medium` and three `low` runs made: the
  published cap is three, and measured gains fall off after about three.
- **Reviewing only the commits since the last round:** what Anthropic does,
  and what this survey recommended; #125 reads the whole branch instead.
- **More reviewers:** Anthropic's `security-guidance` plugin reviews each turn
  and each commit Claude makes, and `claude-security` scans a whole codebase.
  Nothing recorded in pulsar calls for one.
  <https://code.claude.com/docs/en/security-guidance>,
  <https://code.claude.com/docs/en/claude-security>
- **A `REVIEW.md`:** it is the vendors' answer to a reviewer that misses or
  wrongly raises the same thing, and none is recorded.

## What would change this

- The reviewer misses or wrongly raises the same thing: write the rule in
  `REVIEW.md` before adding a reviewer or a round.
- An agent skips or misorders the steps twice: copy Anthropic's commit gate.
- The rounds after `high` find nothing Important in about ten more pull
  requests: drop them. The "Reviews" sections are the measurement;
  `/eval-builder` automates a replay, but asks for at least 20 pull requests
  that introduced a known bug, which pulsar does not have.
