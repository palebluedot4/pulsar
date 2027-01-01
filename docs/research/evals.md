---
checked: 2026-12-23
look_by: 2027-04-01
decides:
  - evals/README.md
  - docs/harness.md
watches: claude-code
---

# Evals: which harness controls to measure, and how

**Changed in January 2027.** The judge is now another model than the one tested, and the
skill and its cases are in `.claude/skills/`. The pull request's "Reviews" section gave
way to the report that the skill `review-change` asks for. `docs/harness.md` now says
what proves each control instead of naming a kind of evidence.

Surveyed 2026-11-09 for #3, #4 and #5 and for the evidence `docs/harness.md`
names beside each control; rechecked 2026-12-23. It answers three questions.
Which kinds of harness component do Anthropic, OpenAI, Google, AWS and
credible practitioners evaluate with evals, and which do they justify by
other evidence? How do organizations measure whether an AI code reviewer, or
several stacked review passes, helps? When do sources judge evals not worth
their cost, and what do they recommend instead? Sources are the owners' own
posts, documentation, papers and code. A publication date is given where the
source prints one. Anything not confirmed against a primary source is marked
**UNVERIFIED**, and an absence that could not be confirmed is marked
"(UNVERIFIED absence)": it rests on searches, not proof.

## What was decided

The maintainer decided on 2026-11-09; the recheck found nothing that changes
it. pulsar is a reference implementation that shows current practice, so
practices the sources already establish are cited and used rather than
measured again. In particular:

- **Skills and subagents written here are evaluated**, as `right-sizing` is
  (`evals/README.md`). #3 closed without an ablation runner: `AGENTS.md`,
  hooks and gates are not ablated, and other evidence is cited for each.
- **Each control names what proves that it works** in `docs/harness.md`, or
  says that nothing does.
- **The three reviews are not replayed on past pull requests** to see what
  each adds. That would be 180 reviews and the maintainer's labeling, more
  than a reference implementation warrants.
- **The report of a review says what it found, fixed and left unchanged**
  instead (#4), as the skill `review-change` asks.
- **Mutation testing is a measurement, not a gate** (#5).

## What gets evaluated, and what is justified otherwise

### The team's own skills, prompts and agents

Ten posts and pages of Anthropic, OpenAI, Google and AWS were read, and all
address whoever builds the agent or the skill. They agree on the shape of a
skill's eval: paired runs with and without the skill, several repetitions, a
check that the skill fired, prompts where it must not fire, and a rerun when
the model changes. Among them:

- Anthropic, Skill authoring best practices: "Create evaluations BEFORE
  writing extensive documentation.", from three scenarios and a baseline
  without the skill.
  <https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>
- Anthropic, `claude plugin eval` documentation: each case three times by
  default, a no-plugin baseline arm, deterministic or judge graders.
  <https://code.claude.com/docs/en/plugin-evals>
- Anthropic, "Demystifying evals for AI agents" (2026-01-09): 20–50 tasks
  from real failures; grade the outcome; read transcripts.
  <https://www.anthropic.com/research/demystifying-evals-for-ai-agents>
- OpenAI, "Testing Agent Skills Systematically with Evals": "For a single
  skill, a small set of 10–20 prompts is enough to surface regressions and
  confirm improvements early."
  <https://developers.openai.com/blog/eval-skills>
- Google Cloud, "Five rules for evaluating agent skills before they bloat
  your context window" (2026-11-04): "We re-run the paired WITH vs. W/OUT
  matrix against the new model and delete every skill whose Delta drops to
  zero."
  <https://cloud.google.com/blog/topics/developers-practitioners/evaluate-agent-skills-before-they-bloat-your-context-window>

### Context files

Vendors justify a line in a context file by a mistake that recurred.
[Anthropic's best practices](https://code.claude.com/docs/en/best-practices)
put in the file "Anything you've had to correct twice already", and
[OpenAI's](https://learn.chatgpt.com/guides/best-practices) say "When Codex
makes the same mistake twice, ask it for a retrospective and update
`AGENTS.md`." Anthropic
[now adds](https://claude.dev/blog/rethinking-claude-code-best-practices/)
(2026-12-16) that an old fix should be tested again, since it was "probably a
different model".

Controlled studies evaluate context files as a whole, not line by line:

- **Gloaguen et al., "Evaluating AGENTS.md"** (arXiv 2602.11988, v3
  2026-09-29), no file, an LLM-generated file or the developers' own:
  context files do "not generally improve task success rates, while
  increasing inference cost by over 20% on average". Instructions in them
  "are well followed by coding agents"; "repository overviews, although
  popular and recommended by model providers, are not helpful"; the files
  "are useful for specifying non-standard coding practices". The developers'
  own files raised success by 2.4% on average, which was not significant
  (p = 21%), and beat LLM-generated ones significantly, by 7%; Claude Code
  was the one agent they did not help.
  <https://arxiv.org/abs/2602.11988>
- **Khatri, "Do Context Files Help Coding Agents?"** (arXiv 2607.27250,
  2026-07-28), 17 tasks, 288 runs: "Context strategy does not measurably move
  correctness on either agent". <https://arxiv.org/abs/2607.27250>
- **Lulla et al.** (arXiv 2601.20404, v2 2026-03-30), 124 pull requests in
  10 repositories: a lower median runtime (28.64%) and fewer output tokens
  (16.58%), "while maintaining a comparable task completion behavior".
  <https://arxiv.org/abs/2601.20404>

Neither of the two studies of correctness found a general benefit, and
Gloaguen et al. disagree with Lulla et al. about cost. The models in those
two were older than those pulsar uses: Sonnet 4.5 and GPT-5.2 in the first,
Sonnet 4.6 and GPT-5.5 in the second. What the studies support is a short,
human-written file of non-standard practices without a tour of the
repository.

### Hooks and deterministic gates

Thoughtworks Radar Vol. 35 (2026-11-04, _Assess_) separates the two kinds:
evals for non-deterministic parts such as plugins or skills, and for
deterministic guardrails a test suite that gives evidence each guardrail is
effective (paraphrase)
(<https://www.thoughtworks.com/radar/techniques/harness-quality-evaluation>).
Böckeler leaves a question open: "If sensors never fire, is that a sign of
high quality or inadequate detection mechanisms?"
(<https://martinfowler.com/articles/harness-engineering.html>, 2026-04-02).
No source found evaluates a linter, formatter or commit check by running an
agent with and without it (UNVERIFIED absence).

### Third-party skills and plugins

Anthropic's guidance for a skill or plugin someone else wrote is a trust
decision and an audit of what it runs, not an eval: "Use Skills only from
trusted sources: those you created yourself or obtained from Anthropic", and
otherwise "Audit thoroughly"
(<https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview>);
"review a plugin before you install it"
(<https://code.claude.com/docs/en/plugins/security>). Google's "Five rules"
post goes further: it benchmarked community skills beside its own, and
reports that those copying public documentation "yield almost no lift". No
source found tells a single project to re-evaluate each third-party skill it
installs (UNVERIFIED absence).

## How review agents are measured

### Production signals

- **Anthropic, Code Review.** "Before, 16% of PRs got substantive review
  comments. Now 54% do."; "less than 1% of findings are marked incorrect";
  $15–25 and about 20 minutes a review; how this was measured is not
  described (<https://claude.com/resources/articles/code-review>,
  2026-03-09). Its analytics page shows a "Count of review comments that were
  auto-resolved because a developer addressed the issue"
  (<https://code.claude.com/docs/en/code-review-costs>).
- **Anthropic, the security review.** Two catches by its GitHub action, a
  remote code execution "exploitable through DNS rebinding" and a proxy
  "vulnerable to SSRF attacks"; no rates
  (<https://claude.com/resources/articles/automate-security-reviews-with-claude-code>,
  2025-08-06).
- **Anthropic, the Claude Code team.** A daily eval on changes that caused
  incidents, with clean pull requests as controls. After capping rounds at
  three and re-reviewing only the new diff, pull requests passing after one
  round rose from 65% to 78%, and mean reviews to pass fell from 2.08 to 1.32
  (claude.dev, 2026-10-15 to 2026-12-08:
  <https://claude.dev/blog/solving-code-review-at-anthropic/>,
  <https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/>,
  <https://claude.dev/blog/our-prs-doubled-every-45-days/>).
- **OpenAI.** "authors address it with a code change in 52.7% of cases";
  "over 80% of comment reactions being positive"
  (<https://openai.com/safety-alignment/scaling-code-verification/>,
  2025-12-01).
- **GitHub** also reports an addressed rate
  (<https://blog.github.com/changelog/2026-11-05-usage-metrics-api-adds-code-review-details-and-addressed-rate>).

### Benchmarks and controlled comparisons

- **"Towards Practical Defect-Focused Automated Code Review"** (arXiv
  2505.17928, v2), historical merge requests at one company, with known key
  bugs. From one reviewer to three, merged: key bugs found rose from 26.67%
  to 31.11% and false alarms from 83.26% to 87.81% (Left Flow slicing); every
  slicing showed the same direction. <https://arxiv.org/html/2505.17928v2>
- **SWRBench** (arXiv 2509.01494, v2 2026-06-05), 1,000 manually verified
  GitHub pull requests: merging several reviews of the same change raised F1
  "by up to 43.67%". <https://arxiv.org/abs/2509.01494>

### What this shows

- **Production signals carry most of the weight**: a share of comments acted
  on, a share of PRs commented on, reactions, or incorrect markings. The
  report of `review-change` keeps the same kind of record.
- **Benchmarks are built from real bugs, not seeded ones.** No vendor source
  found measures a reviewer on seeded bugs (UNVERIFIED absence).
- **An acted-on rate is not a value measure on its own.** Anthropic: "A
  reviewer that's asked to find problems will always find _something_. If
  you fix every finding, you end up with extra abstraction layers and tests
  for cases that can't happen."
- **Several reviews of the same kind** find more; one of the two papers above
  also measured more false alarms. The Claude Code team decided against it:
  "Adding a second, more expensive, reviewer on top of the primary one is
  often a worse approach than tuning the primary."
- **Reviews with different scopes** are normal practice. Anthropic runs a
  separate security review beside its bug review, and argues that reviewers
  that do not share blind spots catch each other's mistakes (paraphrase of
  Jason Clinton,
  <https://claude.com/resources/articles/how-anthropic-secures-its-ai-native-software-development-lifecycle>,
  2026-07-21). OpenAI describes its Security Review as a specialized
  assessment beside a broad Code Review
  (<https://developers.openai.com/blog/building-security-review-into-your-sdlc-with-codex-security>).
- **Repeated rounds** need a limit; see [review-loop.md](review-loop.md).
- **No source found reports unique findings per reviewer** in a stack like
  pulsar's, or removes one review from such a stack and measures the loss
  (UNVERIFIED absence).

## When evals are judged not worth the cost

- Hamel Husain and Shreya Shankar, LLM evals FAQ (modified 2026-11-28):
  "Focus automated evaluators on failures that persist after fixing your
  prompts."; "Use a code-based eval when a deterministic rule can identify
  the failure". <https://hamel.dev/blog/posts/evals-faq/>
- Naresh Jain, "Are Harnesses Worth the Cost?" (2026-10-13), ten runs per
  model with and without a behavioral harness: with the frontier model it
  "added overhead without a detected acceptance benefit", at about 7× the
  cost. Guides and sensors were added together, so the contribution of each
  could not be isolated.
  <https://martinfowler.com/articles/are-harnesses-worth-the-cost.html>
- OpenAI, "Testing Agent Skills Systematically with Evals": "add slower,
  heavier checks only when they reduce risk".
- Anthropic, "Demystifying evals for AI agents": evals "may even seem like
  overhead that slows down shipping", but "Evals get harder to build the
  longer you wait". Beside them it lists production monitoring, user feedback
  and manual transcript review.

No source found gives a threshold of team size below which evals stop
paying, or addresses solo projects (UNVERIFIED absence). What the sources
share: evaluate failures that were observed, not imagined; prefer a
deterministic check when one can decide; size the effort to the risk; and
treat production observation, read transcripts and incident history as
evidence alongside evals.

## What was rejected, and what was taken

### The review replay

Rejected for its cost. The sources give no published method for unique
findings, so pulsar would have had to build one: 20 past pull requests, each
at the commit before its first review, three reviewers and three runs, 180
reviews, with the maintainer labeling the findings. A tally of the reviews
already done is cheaper but cannot answer the question: each later review
sees code the earlier ones already fixed, so it cannot show whether the first
finds problems the others miss.

`/eval-builder` (beta, Claude Code 2.1.346 or later) now automates a replay
for `/code-review` alone. It advises at least 20 past pull requests that
introduced a bug, which this repository may not have.
<https://code.claude.com/docs/en/eval-builder>

### Issue #4

A ledger of cost and turns for each run was not adopted; an ExecPlan's
Outcomes section records them for an unattended run
(`docs/exec-plans/PLANS.md`). `claude -p --output-format json` reports
`total_cost_usd`, a client-side estimate, and a session ID. The Agent SDK's
result message, which `stream-json` output ends with, has `num_turns`
(`SDKResultMessage`); that `json` output carries it is still **UNVERIFIED**.
<https://code.claude.com/docs/en/headless>,
<https://code.claude.com/docs/en/agent-sdk/typescript>

### Issue #5

Mutation testing is in _Adopt_ on Radar Vol. 35 as a guardrail for
AI-written tests, with the advice to target specific packages or run
incrementally because full runs are slow. Böckeler used mutation score to
compare TDD with no TDD
(<https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html>).
The README of `go-gremlins/gremlins`, as read on 2026-11-09 at v0.6.0, said
it "doesn't work very well on very big Go modules, mainly because a run can
take hours". So #5 is a measurement on the security-critical packages,
recorded per package, not a gate. It is also a deterministic measure of what
`repocheck` cannot see. #97 later chose another tool; see
[mutation-testing-tools.md](mutation-testing-tools.md).

### The `right-sizing` evals

The method follows current guidance: paired runs with and without the skill,
three runs per arm, prompts where the skill must not fire, pinned agent and
judge models, and a result that names hashes, versions and models. The
latest is in
[results.md](../../.claude/skills/right-sizing/evals/results.md), in the form that the
template's survey `eval-records.md` recommends. For reading and
repeating them:

- **Rerun when** the skill changes or the model does, the two occasions the
  plugin-eval documentation names ("when you change the plugin or a new model
  is released"). A nightly or weekly schedule, as Thoughtworks and Google
  recommend, suits a catalog of skills and several authors, not one skill in
  one repository.
- **Three runs show large effects**, such as 0/12 against 12/12, but not
  rates: by an exact binomial bound, 3 of 3 is compatible with a true rate as
  low as 37%, and 0 misfires in 9 with one as high as 28% (this document's
  calculation).
- **If the difference falls to zero**, current guidance is to remove the
  skill.

## What would change this

- A control's value is disputed and its named evidence cannot settle it
  (`docs/harness.md`, "Left out, until").
- A published method, or a tool, that measures what each review in a stack
  adds, at a cost a repository of this size can bear.
