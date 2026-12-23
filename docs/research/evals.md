# Evals: which harness controls to measure, and how

Surveyed 2026-11-09 for #3, #4 and #5 and for the Evidence column of
`docs/harness.md`, which then marked most controls "Hypothesis" and the
three review controls "Pending ablation". It answers three questions.
Which kinds of harness component do Anthropic, OpenAI, Google, AWS and
credible practitioners evaluate with evals, and which do they justify by
other evidence? How do organizations measure whether an AI code reviewer, or
several stacked review passes, helps? When do sources judge evals not worth
their cost, and what do they recommend instead? Sources are the owners'
own posts, documentation, papers and code, all read on 2026-11-09 and
rechecked on 2026-12-23, when recent sources were added (see "Rechecked
2026-12-23" at the end). A publication date is given where the source prints
one. Anything not confirmed against a primary source is marked
**UNVERIFIED**, and an absence that could not be confirmed is marked
"(UNVERIFIED absence)".

## What gets evaluated, and what is justified otherwise

### The team's own skills, prompts and agents

| Source                                                                                                                            | What it evaluates                                                                         | How                                                                                                                    | Quote                                                                                                                           |
| --------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| Anthropic, Skill authoring best practices                                                                                         | Skills the reader writes                                                                  | Run Claude without the skill, build three scenarios from the gaps, measure a baseline, then write minimal instructions | "Create evaluations BEFORE writing extensive documentation."                                                                    |
| Anthropic, `claude plugin eval` documentation                                                                                     | Plugins and skills, with and without                                                      | Each case three times by default, a no-plugin baseline arm, deterministic or judge graders                             | "This page is for plugin and skill authors who have a working plugin and want to test its behavior"                             |
| OpenAI, "Testing Agent Skills Systematically with Evals" (dated Jan 22 in the blog index; no author printed)                      | Skills the reader iterates on                                                             | `codex exec --json` traces checked deterministically, plus rubric grading                                              | "For a single skill, a small set of 10–20 prompts is enough to surface regressions and confirm improvements early."             |
| Anthropic, "Demystifying evals for AI agents" (2026-01-09)                                                                        | The agent: harness and model together                                                     | 20–50 tasks from real failures; grade the outcome; read transcripts                                                    | "we're evaluating the harness _and_ the model working together"                                                                 |
| Google Cloud, "A methodical approach to agent evaluation" (Hugo Selbie, 2025-11-18)                                               | Final outcome, trajectory and tool use, trust and safety                                  | A suite that runs on every change and fails the build below a threshold; LLM judges aligned to human labels            | "Your evaluation suite should act as a **quality gate** that runs automatically with every proposed change to the agent."       |
| Google Cloud, "Five rules for evaluating agent skills before they bloat your context window" (Weinmeister and Blount, 2026-11-04) | Google's own plugin, and community skills beside it                                       | Paired runs with and without the skill, three repetitions, in clean containers; rerun on each new model                | "We re-run the paired WITH vs. W/OUT matrix against the new model and delete every skill whose Delta drops to zero."            |
| Google Cloud, "Behind the scenes: how we build, test, and scale Google Agent Skills" (2026-08-04)                                 | Every skill Google publishes                                                              | On submission and weekly, with and without each skill, several runs on several agents                                  | "With each evaluation suite, we compare the performance of agents with and without each skill."                                 |
| AWS, "Evaluate skill-equipped agents with Strands Evals and Amazon Bedrock AgentCore" (2026-09-22)                                | Whether the right skill was chosen, and whether it was followed                           | A deterministic "was it invoked" check beside two LLM judges                                                           | "An evaluation therefore cannot examine the final response alone."                                                              |
| Google Cloud, "Four eval engineering lessons" (Casey West, 2026-10-17)                                                            | The composite stack: harness, model, tools and plugins                                    | Golden sets; score the tool-call trajectory, not the final reply                                                       | "Build golden sets based on what the entire system should actually do in the wild, including your harness, model, and plugins." |
| AWS, "Evaluating AI agents: Real-world lessons from building agentic systems at Amazon" (Bai, Colin, Imran, Xiong, 2026-02-18)    | Three layers: the model, agent components such as tool use and memory, the final response | An evaluation library over agent traces, human audits, production monitoring with alerts                               | Traditional methods "treat agent systems as black boxes and evaluate only the final outcome"                                    |

Sources:
<https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>,
<https://code.claude.com/docs/en/plugin-evals>,
<https://developers.openai.com/blog/eval-skills>,
<https://www.anthropic.com/research/demystifying-evals-for-ai-agents>,
<https://cloud.google.com/blog/topics/developers-practitioners/a-methodical-approach-to-agent-evaluation>,
<https://cloud.google.com/blog/topics/developers-practitioners/four-eval-engineering-lessons>,
<https://cloud.google.com/blog/topics/developers-practitioners/evaluate-agent-skills-before-they-bloat-your-context-window>,
<https://cloud.google.com/blog/topics/developers-practitioners/behind-the-scenes-how-we-build-test-and-scale-google-agent-skills>,
<https://aws.amazon.com/blogs/machine-learning/evaluate-skill-equipped-agents-with-strands-evals-and-amazon-bedrock-agentcore/>,
<https://aws.amazon.com/blogs/machine-learning/evaluating-ai-agents-real-world-lessons-from-building-agentic-systems-at-amazon/>.

All ten address whoever builds the agent or the skill. They now agree on the
shape of a skill's eval: paired runs with and without the skill, several
repetitions, a check that the skill fired, prompts where it must not fire,
and a rerun when the model changes. Google's "Five rules" post also ran
community skills through its benchmark (see below).

### Context files

| Source                                                                                                                   | Evidence used                                                                                           | Quote                                                                                                                                                                                                                                                                                                                                                             |
| ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anthropic, Claude Code best practices, "Keep CLAUDE.md short"                                                            | Repeated corrections                                                                                    | What belongs in the file includes "Anything you've had to correct twice already"                                                                                                                                                                                                                                                                                  |
| OpenAI, Codex best practices                                                                                             | Repeated mistakes                                                                                       | "When Codex makes the same mistake twice, ask it for a retrospective and update `AGENTS.md`."                                                                                                                                                                                                                                                                     |
| Gloaguen et al., "Evaluating AGENTS.md", arXiv 2602.11988 (v1 2026-02-12, v2 2026-06-23, v3 2026-09-29)                  | A controlled eval: no file, an LLM-generated file, the developers' own file; four agent and model pairs | v3: providing context files "does not generally improve task success rates, while increasing inference cost by over 20% on average"; instructions in them "are well followed by coding agents"; "repository overviews, although popular and recommended by model providers, are not helpful"; the files "are useful for specifying non-standard coding practices" |
| Khatri, "Do Context Files Help Coding Agents?", arXiv 2607.27250 (2026-07-28)                                            | A controlled eval: no file, always loaded, or read on demand; Claude Code and Codex, 17 tasks, 288 runs | "Context strategy does not measurably move correctness on either agent"; agents fail on "implementation skill", "not missing repository knowledge that a context file could supply"                                                                                                                                                                               |
| Lulla et al., "On the Impact of AGENTS.md Files on the Efficiency of AI Coding Agents", arXiv 2601.20404 (v2 2026-03-30) | With and without, 124 pull requests in 10 repositories                                                  | A lower median runtime (28.64%) and fewer output tokens (16.58%), "while maintaining a comparable task completion behavior"                                                                                                                                                                                                                                       |
| Anthropic, "Rethinking Claude Code best practices" (2026-12-16)                                                          | What newer models no longer need                                                                        | Remove "Descriptions of your code, like the folder structure", capitalized IMPORTANT and MUST, step-by-step instructions, and "Fixes for a mistake from months ago"                                                                                                                                                                                               |
| Thoughtworks Radar Vol. 35 (2026-11-04), harness quality evaluation, _Assess_                                            | Evals of harness parts                                                                                  | Names AGENTS.md files among the parts of custom harnesses; see the next table                                                                                                                                                                                                                                                                                     |

Sources: <https://code.claude.com/docs/en/best-practices>,
<https://learn.chatgpt.com/guides/best-practices>,
<https://arxiv.org/abs/2602.11988>, <https://arxiv.org/abs/2607.27250>,
<https://arxiv.org/abs/2601.20404>,
<https://claude.dev/blog/rethinking-claude-code-best-practices/>,
<https://www.thoughtworks.com/radar/techniques/harness-quality-evaluation>.

Vendors justify a line in a context file by a mistake that recurred, and
Anthropic now adds that an old fix should be tested again, since it was
"probably a different model". The two controlled studies of correctness
evaluate context files as a whole, not line by line, and neither found a
general benefit. They disagree with Lulla et al. about cost: more than 20%
higher in one, lower in the other.

The averages hide a difference that matters here. In Gloaguen et al. (v3,
section 4), the developers' own files raised success by 2.4% on average,
which was not significant (p = 21%), and beat LLM-generated ones
significantly, by 7%; Claude Code was the one agent they did not help.
The models were older than those pulsar uses: Sonnet 4.5 and GPT-5.2 there,
Sonnet 4.6 and GPT-5.5 in Khatri. What the studies support is a short,
human-written file of non-standard practices without a tour of the
repository.

### Hooks and deterministic gates

| Source                                                                       | Evidence used                                   | Quote or finding                                                                                                                                                                                                                                                                                                                   |
| ---------------------------------------------------------------------------- | ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Thoughtworks Radar Vol. 35, harness quality evaluation                       | Plugins and skills by eval; guardrails by tests | For non-deterministic parts such as plugins or skills, its teams use PluginEval (`wshobson/agents`, not `claude plugin eval`); for deterministic guardrails, a test suite that gives evidence each guardrail is effective (paraphrase). "We recommend running evaluations on a scheduled basis (such as nightly or alongside CI)." |
| Birgitta Böckeler, "Harness engineering for coding agent users" (2026-04-02) | An open problem                                 | "We need a way to evaluate harness coverage and quality similar to what code coverage and mutation testing do for tests." "If sensors never fire, is that a sign of high quality or inadequate detection mechanisms?"                                                                                                              |
| Anthropic, Claude Code best practices                                        | Determinism itself                              | Its table puts "Tests, typecheck, a `Stop` hook, CI" in its "Deterministic (you configure)" column for "When it's done"; a rule that cannot bend becomes "a hook or a deny rule"                                                                                                                                                   |
| Anthropic, "Demystifying evals for AI agents"                                | Deterministic graders                           | "Deterministic graders are natural for coding agents because software is generally straightforward to evaluate."                                                                                                                                                                                                                   |

Sources: <https://www.thoughtworks.com/radar/techniques/harness-quality-evaluation>,
<https://martinfowler.com/articles/harness-engineering.html>,
<https://code.claude.com/docs/en/best-practices>.

No source found evaluates a linter, formatter or commit check by running an
agent with and without it (UNVERIFIED absence). Thoughtworks' evidence for
a deterministic guardrail is its own test suite; Böckeler's open question is
whether a sensor that never fires is working.

### Third-party skills and plugins

| Source                                          | Evidence used                   | Quote                                                                                                                                                                                                                                                                                                            |
| ----------------------------------------------- | ------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Anthropic, Agent Skills overview                | Trust in the source, and audit  | "Use Skills only from trusted sources: those you created yourself or obtained from Anthropic." Otherwise "Audit thoroughly", reviewing "all files bundled in the Skill"                                                                                                                                          |
| Anthropic, Plugin security and trust            | Trust in the source, and review | "A marketplace's name doesn't tell you what each plugin in it does, so review a plugin before you install it"; the install warning: "Anthropic does not control what MCP servers, files, or other software are included in plugins and cannot verify that they will work as intended or that they won't change." |
| Anthropic, `claude plugin eval` documentation   | Possible, not recommended       | A target can be "An installed plugin by name", so a user could evaluate a plugin they did not write; "only evaluate plugins you trust"                                                                                                                                                                           |
| Anthropic, `claude-code-security-review` source | The vendor's own eval tool      | Its `claudecode/evals` runs the reviewer "on any GitHub PR to analyze its security findings", for "Evaluating performance and accuracy" (last changed in `c19afa7`, 2025-08-06)                                                                                                                                  |

Sources: <https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview>,
<https://code.claude.com/docs/en/plugins/security>,
<https://code.claude.com/docs/en/plugin-evals>,
<https://github.com/anthropics/claude-code-security-review/tree/main/claudecode/evals>.

Anthropic's guidance for a skill or plugin someone else wrote is a trust
decision and an audit of what it runs, not an eval. Google's "Five rules"
post goes further: it benchmarked community skills beside its own, reports
that those copying public documentation "yield almost no lift", and advises
deleting a skill that shows no gain. No source found tells a single project
to re-evaluate each third-party skill it installs (UNVERIFIED absence). The
bundled `/security-review` is the open-source action's command with three
changes, as [review-loop.md](review-loop.md) found on 2026-12-03.

### The harness as a whole

- **Rajasekaran, "Harness design for long-running application development"
  (Anthropic, 2026-03-24):** "every component in a harness encodes an
  assumption about what the model can't do on its own". After a radical
  simplification lost performance, he removed one component at a time and
  reviewed its effect, and judged the evaluator agent by reading its logs
  against his own judgment. No run with versus without the evaluator alone
  is reported.
  <https://www.anthropic.com/research/harness-design-long-running-apps>
- **Naresh Jain, "Are Harnesses Worth the Cost?" (2026-10-13):** ten runs
  per model with and without a behavioral harness, scored by 178 acceptance
  tests the harness never saw. Guides and sensors were added together, so,
  as his caveats say, the contribution of each could not be isolated.
  <https://martinfowler.com/articles/are-harnesses-worth-the-cost.html>
- **Böckeler, "TDD inside the agent loop - theater or actual value?"
  (2026-08-10, the date in the series index):** five batches, two runs per
  arm each, compared by design and test quality and mutation score.
  <https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html>

### Removing controls

New since the first survey, and the clearest vendor guidance on when to take
a control out:

- **Lance Martin, "Unhobbling agent harnesses" (Anthropic, 2026-12-08).**
  Structure added for an earlier model can become a cost: "The patches below
  now often add cost without adding any performance gains." It names
  verification rituals, redundant review steps and reasoning scaffolds under
  that heading; fixed process guidance, narrow tools and mis-calibrated
  sub-agents as telling Claude how to solve problems; and undersized token
  budgets, no sense of time, and boosters (IMPORTANT, MUST, CRITICAL) as
  distorted resource signals. Its figures come from what it calls a "toy
  support-desk benchmark": a verification ritual raised cost about 23%, a
  reviewer model checking every tool call about 89%, and "be extra careful"
  about 11%, the first two without better results. The method it gives: "run
  evals before and after applying the audits' suggested changes, and compare
  score and cost". The audits are `/doctor prompt-audit` for `CLAUDE.md` and
  skills, and `/claude-api harness-audit` for harness code.
  <https://claude.dev/blog/unhobbling-agent-harnesses/>
- **Thariq Shihipar, "The new rules of context engineering for Claude 5
  generation models" (Anthropic, 2026-07-24).** Claude Code's team removed
  "over 80%" of its system prompt for Opus 5 and Fable 5 "with no measurable
  loss on our coding evaluations".
  <https://claude.dev/blog/the-new-rules-of-context-engineering-for-claude-5-generation-models/>
- **Google Cloud, "Five rules" (2026-11-04)** deletes a skill when a new
  model scores the same without it (above).
- **Thoughtworks Radar Vol. 35, feedback flywheel:** "The flywheel needs to
  remove as well as add", and "a sensor that produces only noise should go".
  <https://www.thoughtworks.com/radar/techniques/feedback-flywheel>

Martin's redundant reviews are checks of intermediate steps. He moved an
evaluator from each build stage to "a single work completion check", and
recommends checks "on finished work against clear completion criteria". A
review of a finished diff is not what he argues against; several reviews of
the same diff are covered below.

## How review agents are measured

### Production signals

| Organization | Metric                                                                           | How measured                                                                                                                                                               | Result                                                                                                                                                                                                                                                                                                                                | Source                                                                                          |
| ------------ | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| Anthropic    | Share of PRs with substantive comments; findings marked incorrect                | Internal use; the method is not described                                                                                                                                  | "Before, 16% of PRs got substantive review comments. Now 54% do."; "less than 1% of findings are marked incorrect"; 84% of PRs over 1,000 lines get findings, averaging 7.5; 31% under 50 lines, averaging 0.5; $15–25 and about 20 minutes a review                                                                                  | "Code Review" launch post, 2026-03-09                                                           |
| Anthropic    | Comments resolved because addressed; findings by severity; cost per repository   | The Code Review analytics page                                                                                                                                             | "Count of review comments that were auto-resolved because a developer addressed the issue"                                                                                                                                                                                                                                            | Code Review costs and usage documentation                                                       |
| Anthropic    | Incidents that review would have caught                                          | Retrospective over past claude.ai incidents; new reviewers start in shadow mode, are red-teamed, and a risk-weighted sample of automated approvals is checked by people    | About a third of the bugs behind past incidents would have been caught by the current automated processes (paraphrase); no false-positive or acted-on rate                                                                                                                                                                            | Jason Clinton, "How Anthropic secures its AI-native software development lifecycle", 2026-07-21 |
| Anthropic    | Catches                                                                          | Two anecdotes                                                                                                                                                              | The GitHub action found a remote code execution "exploitable through DNS rebinding" and a proxy "vulnerable to SSRF attacks"; no rates                                                                                                                                                                                                | "Automate security reviews with Claude Code", 2025-08-06                                        |
| Anthropic    | Recall on past incidents; how each comment was answered; rounds to pass; reverts | The Claude Code team's own pull requests: a daily eval on changes that caused incidents, clean pull requests as controls, a held-out test set                              | After capping rounds at three and re-reviewing only the new diff, pull requests passing after one round rose from 65% to 78% and mean reviews to pass fell from 2.08 to 1.32; about 59% of what the reviewer kept flagging was code present since its first pass; Code Review caught "close to 80% of the real incidents in our eval" | claude.dev, 2026-10-15, 2026-11-16 and 2026-12-08                                               |
| OpenAI       | Comments addressed with a code change; reactions                                 | Production                                                                                                                                                                 | "authors address it with a code change in 52.7% of cases"; comments on 36% of Codex-generated PRs, 46% of which lead to a change; "over 80% of comment reactions being positive"; "more than 100k external PRs per day"                                                                                                               | "A Practical Approach to Verifying Code at Scale", 2025-12-01                                   |
| GitHub       | Reviews with actionable feedback; positive feedback; latency                     | Internal testing against known issues, thumbs reactions, whether flagged issues are resolved before merge                                                                  | "In 71% of the reviews, Copilot code review surfaces actionable feedback."; "In the remaining 29%, the agent says nothing at all."; about 5.1 comments a review; a reasoning model raised positive feedback 6% and latency 16%                                                                                                        | "60 million Copilot code reviews and counting", 2026-03-05                                      |
| GitHub       | Addressed rate                                                                   | `total_comments_addressed` over `total_comments_evaluated`; acted on counts an applied suggestion, a fix asked of Copilot, an edit, or a reply that a later PR will handle | Also `total_merged_no_human_change_request_after_review`                                                                                                                                                                                                                                                                              | Changelog, 2026-11-05                                                                           |
| Google       | Useful ratio, resolution, A/B                                                    | Thumbs on about 10% of comments; 15 raters on about 370 comments; a randomized experiment over about half of developers                                                    | Useful ratio 54% rising to 66% after suppressing non-actionable rules; estimated resolution about 40%; no significant change in review duration; "Intrinsic evaluations and real-world performance can diverge significantly."                                                                                                        | AutoCommenter, arXiv 2405.13565 (May 2024)                                                      |
| Google       | Edits applied to reviewer comments                                               | Offline at a 50% target precision, then online                                                                                                                             | Offline the model "addresses 52% of comments with a target precision of 50%"; "40% to 50% of all previewed suggested edits are applied"; later, ">8%" of review comments "are now addressed with AI-based assistance"                                                                                                                 | Research blog, 2023-05-23 and 2024-06-06                                                        |
| Meta         | Fixes applied; review time                                                       | A safety trial before rollout, then production                                                                                                                             | With AI patches shown to reviewers, they took "over 5% longer"; shown to authors only, no regression; ActionableToApplied 19.7%                                                                                                                                                                                                       | MetaMateCR, arXiv 2507.13499, 2025-07-17                                                        |
| Meta         | Reverts and incidents of automatically approved low-risk diffs                   | Telemetry over more than 535K diffs; difference-in-differences                                                                                                             | Revert rate about a third, incident rate about a fiftieth, of other diffs                                                                                                                                                                                                                                                             | RADAR, arXiv 2605.30208, 2026-05-28                                                             |

Sources: <https://claude.com/resources/articles/code-review>,
<https://code.claude.com/docs/en/code-review-costs>,
<https://claude.com/resources/articles/how-anthropic-secures-its-ai-native-software-development-lifecycle>,
<https://claude.com/resources/articles/automate-security-reviews-with-claude-code>,
<https://claude.dev/blog/solving-code-review-at-anthropic/>,
<https://claude.dev/blog/how-the-claude-code-team-thinks-about-verification/>,
<https://claude.dev/blog/our-prs-doubled-every-45-days/>,
<https://openai.com/safety-alignment/scaling-code-verification/>,
<https://blog.github.com/ai-and-ml/github-copilot/60-million-copilot-code-reviews-and-counting/>,
<https://blog.github.com/changelog/2026-11-05-usage-metrics-api-adds-code-review-details-and-addressed-rate>,
<https://arxiv.org/html/2405.13565v1>,
<https://research.google/blog/resolving-code-review-comments-with-ml/>,
<https://research.google/blog/ai-in-software-engineering-at-google-progress-and-the-path-ahead/>,
<https://arxiv.org/abs/2507.13499>, <https://arxiv.org/abs/2605.30208>.

### Benchmarks and controlled comparisons

| Source                                                                          | Built from                                                                                                                                                                                               | Metrics                                                                                                     | Finding                                                                                                                                                                                                                                             |
| ------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| OpenAI, "A Practical Approach to Verifying Code at Scale"                       | "previously identified issues from the OpenAI codebase" for recall; human evaluation on "recent commits from popular open-source repositories"                                                           | Recall by inference budget; incorrect-comment rate, high-impact comment rate, comments per PR (charts only) | Repository access and code execution made "a stronger reviewer, catching more critical issues and raising fewer false alarms"; "modestly reduced recall in exchange for high signal quality and developer trust"                                    |
| GitHub, "ReviewBench: An open benchmark for AI code review" (2026-10-05)        | 219 PRs from 187 repositories; ground truth from human reviewers, authors' follow-up commits, deterministic tools and several models, judged by an LLM; senior engineers agreed with 96.6% of its labels | Grounded and augmented precision, recall and F1; adjustable Fβ                                              | Offline predicted a 227% rise in critical comments where production saw 262%; "Online experiments remain the ultimate measure of user impact"                                                                                                       |
| Nutanix, CR-Bench, arXiv 2603.11078 (2026-03-10)                                | SWE-bench bugs traced to the PRs that introduced them with `git blame`; not seeded                                                                                                                       | Precision, recall, usefulness rate, signal-to-noise ratio                                                   | A reflection loop raised recall from 27.01% to 32.76% while signal-to-noise fell from 5.11 to 1.95                                                                                                                                                  |
| "Towards Practical Defect-Focused Automated Code Review", arXiv 2505.17928 (v2) | Historical merge requests at one company, with known key bugs                                                                                                                                            | Key bug inclusion (recall) and false alarm rate, by number of reviewers                                     | From one reviewer to three, merged: key bugs found rose from 26.67% to 31.11% and false alarms from 83.26% to 87.81% (Left Flow slicing); every slicing showed the same direction. A validating step reduced the false alarms                       |
| SWRBench, arXiv 2509.01494 (v2 2026-06-05)                                      | 1,000 manually verified GitHub pull requests                                                                                                                                                             | Precision, recall and F1 against known issues                                                               | Merging several reviews of the same change raised F1 "by up to 43.67%"                                                                                                                                                                              |
| METR, "Many SWE-bench-Passing PRs Would Not Be Merged into Main" (2026-03-10)   | 296 agent PRs reviewed by four maintainers                                                                                                                                                               | Merge decisions against the automated grader                                                                | The grader's scores averaged about 24.2 points above maintainers' merge decisions, the grader's and the maintainers' scores each normalized to the original human-written patches, of which maintainers merged about 68%; unnormalized, 34.9 points |

Sources: <https://openai.com/safety-alignment/scaling-code-verification/>,
<https://blog.github.com/ai-and-ml/github-copilot/reviewbench-an-open-benchmark-for-ai-code-review/>,
<https://arxiv.org/html/2603.11078v1>,
<https://arxiv.org/html/2505.17928v2>, <https://arxiv.org/abs/2509.01494>,
<https://metr.org/notes/2026-03-10-many-swe-bench-passing-prs-would-not-be-merged-into-main/>.

### What this shows

- **Production signals carry most of the weight.** Each organization above
  reports at least one of: a share of comments acted on, a share of PRs
  commented on, reactions, or incorrect markings. Only Google and Meta
  report the results of randomized or difference-in-differences comparisons;
  the Claude Code team says it A/B tested its reviewer's filters, without
  figures.
- **Benchmarks are built from real bugs, not seeded ones.** OpenAI, GitHub
  and CR-Bench draw ground truth from real history: issues people had
  already found, authors' follow-up commits, and for GitHub also tools and
  models. No vendor source found measures a reviewer on seeded bugs
  (UNVERIFIED absence). GitHub's augmented metrics exist because a fixed
  gold set misses valid findings its makers did not anticipate.
- **Precision is often chosen over recall, deliberately.** OpenAI: "We optimize
  for signal-to-noise first, and only then push recall without compromising
  reliability", and "A system that is slow, noisy, or cumbersome will be
  bypassed." Google tuned AutoCommenter by suppressing rules whose comments
  were not useful. The Claude Code team orders it differently: "catching real
  bugs first and cutting review rounds second", with noise measured on clean
  pull requests and by how people answer each comment.
- **An acted-on rate is not a value measure on its own.** Anthropic: "A
  reviewer that's asked to find problems will always find _something_. If
  you fix every finding, you end up with extra abstraction layers and tests
  for cases that can't happen." OpenAI: stylistic comments "may even incur
  negative utility". AutoCommenter's authors called their offline precision
  and recall noisy, and estimated resolution only after checking 40 cases by
  hand.
- **Stacked reviewers.** The sources separate three things.
  - _Several reviews of the same kind_ find more; one of the two papers
    above also measured more false alarms. The Claude Code team decided
    against it: "We don't try to improve reviews by stacking on more
    reviewers. Adding a second, more expensive, reviewer on top of the
    primary one is often a worse approach than tuning the primary."
  - _Reviews with different scopes_ are normal practice. Anthropic runs a
    separate security review beside its bug review, and argues that
    reviewers that do not share blind spots catch each other's mistakes
    (paraphrase of Clinton); OpenAI describes its Security Review as a
    specialized assessment beside a broad Code Review
    (<https://developers.openai.com/blog/building-security-review-into-your-sdlc-with-codex-security>).
  - _Repeated rounds_ need a limit. The Claude Code team caps them at three,
    reviews only the new diff after the first few, and gives each pass the
    findings of earlier ones.

  No source found reports unique findings per reviewer in a stack like
  pulsar's, or removes one review from such a stack and measures the loss
  (UNVERIFIED absence).

- **A vendor tool now replays past pull requests.** `/eval-builder` (beta,
  Claude Code 2.1.346 or later) runs `/code-review` on past pull requests
  that introduced a bug and on healthy ones, three times each at `high` by
  default, and reports recall and noise. It advises at least 20 of each
  before comparing scores and tests no other reviewer.
  <https://code.claude.com/docs/en/eval-builder>
- **Cost and latency are reported beside quality.** Anthropic gives $15–25
  and about 20 minutes a review; GitHub trades 6% more positive feedback
  against 16% more latency; OpenAI gives no figures but says the verifier
  catches many issues "Even at a small fraction of the generator's token
  spend".

## When evals are judged not worth the cost

| Source                                                                                            | Where it holds back                                                                                                                                                                                 | What it recommends instead                                                                                                                                                                                                                                                        |
| ------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Hamel Husain and Shreya Shankar, LLM evals FAQ (page dated 2026-09-18, modified 2026-11-28)       | "Focus automated evaluators on failures that persist after fixing your prompts." On eval-driven development: "Generally no." LLM judges "require 100+ labeled examples, ongoing weekly maintenance" | Error analysis of traces first; "Use a code-based eval when a deterministic rule can identify the failure"; a small team names one domain expert as the quality decision-maker; an eval where "everything keeps passing" is "less useful and should be run less often or retired" |
| Naresh Jain, "Are Harnesses Worth the Cost?"                                                      | With the frontier model the harness "added overhead without a detected acceptance benefit", at about 7× the cost; his costs exclude the effort of writing the harness                               | For frontier models, an independent acceptance check run once as a final gate rather than continuously (paraphrase)                                                                                                                                                               |
| Böckeler, "TDD inside the agent loop"                                                             | "obviously a very small sample size"; "If anybody has time and tokens to run a larger experiment, that would be very interesting!"                                                                  | Mutation testing, outcome feedback, static analysis, modularity reviews                                                                                                                                                                                                           |
| Böckeler, "Harness engineering"                                                                   | Inferential sensors are "Slower and more expensive"; LLM checks run "expensively and probabilistically. Not on every commit."                                                                       | Computational sensors such as mutation and structural tests, "underused in the past"                                                                                                                                                                                              |
| OpenAI, "Testing Agent Skills Systematically with Evals"                                          | "add slower, heavier checks only when they reduce risk"                                                                                                                                             | Fast deterministic checks over traces first                                                                                                                                                                                                                                       |
| Anthropic, "Demystifying evals for AI agents"                                                     | Evals "may even seem like overhead that slows down shipping", but "Evals get harder to build the longer you wait"                                                                                   | Layers of the "Swiss Cheese Model": production monitoring, A/B tests, user feedback, manual transcript review, human studies                                                                                                                                                      |
| Anthropic, "Building effective agents" (2024-12-19)                                               | Add complexity "_only_ when it demonstrably improves outcomes"                                                                                                                                      | "finding the simplest solution possible"                                                                                                                                                                                                                                          |
| Anthropic, Claude Code best practices                                                             | "If any other advice on this page ever starts to feel like busywork, that's probably a sign it belongs in this table too."                                                                          | Add to CLAUDE.md what was corrected twice; make unbendable rules hooks or deny rules                                                                                                                                                                                              |
| OpenAI, Codex best practices                                                                      | A common mistake is "Scheduling a recurring task before it's reliable manually."                                                                                                                    | Run a workflow by hand until it is predictable                                                                                                                                                                                                                                    |
| Thoughtworks Radar Vol. 35, feedback flywheel (_Trial_) and human-in-the-loop theater (_Caution_) | The flywheel should also remove outdated rules and noisy sensors (paraphrase); a human approval step can become "an empty approval step rather than a real check"                                   | Retrospective harness edits each session; risk-tiered human review, with mutation testing and property-based testing elsewhere (paraphrase)                                                                                                                                       |
| METR, "uplift update" (2026-02-24)                                                                | Selection effects made its new experiment's data "an unreliable signal of the current productivity effect of AI tools"                                                                              | Observational data such as transcripts, questionnaires, fixed-task experiments                                                                                                                                                                                                    |

Sources: <https://hamel.dev/blog/posts/evals-faq/>,
<https://martinfowler.com/articles/are-harnesses-worth-the-cost.html>,
<https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html>,
<https://martinfowler.com/articles/harness-engineering.html>,
<https://developers.openai.com/blog/eval-skills>,
<https://www.anthropic.com/research/demystifying-evals-for-ai-agents>,
<https://www.anthropic.com/research/building-effective-agents>,
<https://code.claude.com/docs/en/best-practices>,
<https://learn.chatgpt.com/guides/best-practices>,
<https://www.thoughtworks.com/radar/techniques/feedback-flywheel>,
<https://www.thoughtworks.com/radar/techniques/human-in-the-loop-theater>,
<https://metr.org/blog/2026-02-24-uplift-update/>.

No source found gives a threshold of team size below which evals stop
paying, or addresses solo projects (UNVERIFIED absence). What the sources
share: evaluate failures that were observed, not imagined; prefer a
deterministic check when one can decide; size the effort to the risk; and
treat production observation, read transcripts and incident history as
evidence alongside evals.

## Corrections to ai-development.md

Applied to that file on 2026-11-09.

- **METR (2026-02-24).** `ai-development.md` says METR "now calls its own
  earlier slowdown data 'an unreliable signal'". The post says so of the
  data "from our new experiment", the one started in August 2025, not of the
  earlier study.
- **Gloaguen et al.** `ai-development.md` says LLM-generated context files
  "slightly lowered task success". The v1 abstract says "context files tend
  to reduce task success rates" for both LLM-generated and
  developer-committed files; v3, revised 2026-09-29, says they do "not
  generally improve task success rates", wording that v2 (2026-06-23)
  introduced. The cost of "over 20%" holds.
- **Böckeler on TDD.** The token multiples in her appendix are 8.50×, 2.96×
  and 4.89×, so "3–8.5×" slightly overstates the low end; her heading says
  "At least 3x". The article page prints no date; 2026-08-10 is the date in
  the series index.
- **Codex and AGENTS.md.** "add rules only after repeated mistakes" is cited
  to the Codex AGENTS.md page, which as read on 2026-11-09 says nothing about
  when to add rules. The Codex best-practices guide says it: "When Codex
  makes the same mistake twice, ask it for a retrospective and update
  `AGENTS.md`."
- **"Managed Code Review".** Anthropic's documentation names the product
  "Code Review" and describes it as "a managed service"; "Managed" is
  `ai-development.md`'s word, not the product's name.

## What pulsar takes from this

Everything below was written as a proposal for the maintainer to decide.

**Decided on 2026-11-09.** pulsar is a reference implementation that shows
current practice, so practices the sources already establish are cited and
used rather than measured again. In particular:

- **The review replay is not run.** Its cost, 180 reviews and the
  maintainer's labeling, is more than a reference implementation warrants.
  `docs/harness.md` cites the vendor practice behind the three reviews and
  records running all three, in order, as the maintainer's decision.
- **#3 closes without an ablation runner.** Skills and subagents written
  here are still evaluated, as `right-sizing` is; `AGENTS.md` is not
  ablated, and the study above is cited instead.
- **#4 becomes a "Reviews" section in each pull request's description**:
  what each review found, fixed and left unchanged, and the maintainer's
  review time. Cost and turns are not recorded, and the wrapper for
  unattended runs waits until there is one (#67).
- **#5 stays as planned**: a measurement, not a gate.
- **The Evidence column of `docs/harness.md`** names the kind of evidence
  for each control, as the last table below proposes, except that
  `AGENTS.md` and the three reviews are not evaluated either.

The proposals below are kept as written; where they differ, this list
decides.

### The three review controls

_Not adopted; see the decisions above._

`docs/harness.md` then kept them "only if the ablation shows each one finds
problems the others miss". That is a question about unique findings, and the
sources give no published method for it (above), so pulsar would have to
build one from the methods that exist: production dispositions, ground
truth drawn from several sources (ReviewBench), and replaying a reviewer on
a past PR (`claude-code-security-review`'s eval tool).

**What the repository's history holds.** Of the 21 merged PRs from #34 to
#65, 20 carry 151 top-level inline review comments between them, all under
the maintainer's account, so the account does not say which tool or person
wrote each. Most threads have a reply that begins "Fixed" or "Not changed",
which records a disposition. The two pre-PR reviews leave only commits,
titled "address the review of X" before #54 and "address the code review
of X" from #54 on. One of those commits has an empty body (`d162308`), and
only one body (`23e3681`) records the security review's result: "The
security review found nothing to change."

**What a retrospective tally of that history can show.** The reviews run in
order, and each later review sees code that the earlier ones already fixed.
So a tally can show:

- what the third review found that survived both earlier reviews, a lower
  bound on its value given the other two (the bundled `/code-review`, not
  the `code-review` plugin this survey named; see
  `docs/research/code-review-tools.md`);
- how often its findings were fixed rather than declined, an addressed rate
  comparable in form with OpenAI's 52.7% and GitHub's addressed rate.

It cannot show:

- whether anything the first review found would also have been found by the
  second or third, so it cannot show that the first review finds problems
  the others miss, nor that the later ones are redundant with it;
- which of the first two reviews found a given problem, since both feed one
  commit whose body is sometimes empty;
- whether a fixed finding mattered: the agent that wrote the code also
  resolved the threads, under a ruleset that requires every thread resolved,
  and Anthropic warns that fixing every finding adds code for cases that
  cannot happen.

So the tally alone is not an adequate method for the rule in
`docs/harness.md`. It is a cheap first look at the third review's marginal
value, and its labels are reusable below.

**A replay on past snapshots.** The history keeps the commit each PR had
before its first review commit, the code the first reviewer saw. Running
all three reviewers on that same code removes the ordering. A proposed
procedure:

1. For each of those 20 PRs, check out that commit and run each of the
   three reviewers on it independently, each in a fresh session, with
   `code-review@claude-plugins-official` run without `--comment` so nothing
   is posted. Three runs per reviewer, since one run of a non-deterministic
   agent "tells you little" (`claude plugin eval` documentation). Turn off
   Claude Code's updates and pin the model, as `make eval` does.
2. Pool every finding into one list per PR and merge duplicates, as
   ReviewBench pools reviewers, follow-up commits and tools into one ground
   truth. Findings that match a past "Fixed in" or "Not changed" reply, or a
   change in a review commit, start with that label.
3. The maintainer labels each remaining finding, pass or fail, as Husain and
   Shankar recommend: valid and worth fixing before merge (Code Review's
   "Important"), valid but minor ("Nit"), or wrong.
4. Report per reviewer: valid findings, valid findings no other reviewer
   raised in any run, precision (valid over reported), Important findings
   only it raised, its cost from `total_cost_usd` (#4) and its time. A finding
   raised in one run of three and one raised in all three are reported
   apart, as pass@k and pass^k are.
5. Read the transcripts of a sample, as Anthropic advises, before trusting
   the counts.

Twenty PRs is within the 20–50 tasks Anthropic calls "a great start". The
cost is not known in advance: 20 PRs, three reviewers and three runs is 180
reviews. Anthropic's advice for Code Review is to "run a small pilot to
estimate monthly spend"; the same applies here, on three PRs first.

**A decision rule to consider.** Keep a reviewer that raises valid
Important findings no other reviewer raises; drop or narrow one whose valid
findings are all raised by another. `/security-review` may find little on
most PRs and still be kept for a rare severe catch: Anthropic's published
evidence for its security review is two catches by the GitHub action and
an account of its own process, not a rate. If it is kept on those
grounds, the Evidence column can say so as the maintainer's decision.

### Issue #3

_Not adopted beyond what the decisions above keep._

#3 proposes running the real CLI against a copy of the repository with and
without each control. The sources suggest narrowing it:

- **First, the review replay above.** It needs no new feature work, which
  #3 says it waits for, and it answers the one rule in `docs/harness.md`
  that names an ablation.
- **Then `AGENTS.md`, with and without.** It is the one guide here whose
  value only an eval can show, and Gloaguen et al. found context files as a
  whole did not generally help while costing more. Tasks can be rebuilt from
  merged PRs: start at the PR's base, give the issue, and score with the
  PR's tests, `make verify` and `make conformance`, which the agent does not
  see. METR's 24-point gap between tests passing and maintainers merging
  says a maintainer's judgment of mergeability belongs beside the tests.
  Naresh Jain's lesson applies too: record the model and the cost with the
  pass rate.
- **No agent evals of hooks and gates.** No source evaluates them that way;
  their evidence is their own tests and what they catch (below).
- **When to rerun.** Thoughtworks recommends a schedule; the plugin-eval
  documentation names changing the plugin or "a new model is released" as
  reasons. For a project with no CI agents yet (#1), rerunning on a model or
  harness change would likely cost less than a nightly run.

### Issue #4

_Adopted in part; see the decisions above._

The ledger is pulsar's production monitoring in Anthropic's "Swiss cheese"
sense, the layer the review vendors above report most of their figures
from. Proposals:

- `claude -p --output-format json` reports `total_cost_usd`, a client-side
  estimate, and a session ID (headless documentation). The Agent SDK's
  result message, which `stream-json` output ends with, has `num_turns`;
  that `json` output carries it is still **UNVERIFIED**
  ([recheck](unverified-recheck.md)).
- Beside cost and turns, record per run what the vendors record per review:
  findings per review control, how many were fixed and how many declined,
  and whether the maintainer asked for changes after the reviews, as
  GitHub's `total_merged_no_human_change_request_after_review` does. Record
  the maintainer's review time, which #4's ExecPlan fields already name.
- All feature work so far has been interactive, so a ledger kept only for
  unattended runs would still be empty. One line per pull request,
  interactive or not, would start the record now.

### Issue #5

Mutation testing is in _Adopt_ on Radar Vol. 35 as a guardrail for
AI-written tests, with the advice to target specific packages or run
incrementally because full runs are slow. Böckeler used mutation score to
compare TDD with no TDD. `go-gremlins/gremlins` was at v0.6.0 (2025-12-06)
when this was written; its README said it is "still in its 0.x.x release"
and "doesn't work very well on very big Go modules, mainly because a run can
take hours". So the plan in #5 fits the sources: a measurement on the
security-critical packages, recorded per package, not a gate. It is also a
deterministic measure of what `repocheck` cannot see, and the strength of
the hidden checks #3's tasks would be scored with. #97 later chose another
tool; see [mutation-testing-tools.md](mutation-testing-tools.md).

### The `right-sizing` evals

_Written on 2026-12-23 as proposals; nothing here is decided or has been
run._ The recorded runs are from 2026-11-05, on Claude Code 2.1.318, with
Opus 5.5 and Sonnet 5.5. The maintainer now uses only Opus.

**Already right, by current guidance.** Paired runs with and without the
skill; three runs per arm, the evaluator's default and Google's number;
prompts where the skill must not fire, graded with `min: 0`, `max: 0` and
`arm: both`, as the documentation prescribes; free `tool_used` graders for
what the agent did and `llm` graders with PASS and FAIL conditions for the
short final reply; pinned agent and judge models with auto-updates off; a
cost ceiling; and a result that names commits, versions and models.

**Model.** Run on `claude-opus-5-6`, for the agent and the judge.
Anthropic's skill guide says to "Test your Skill with all the models you
plan to use it with", which is now one model; its general checklist still
says "Tested with Haiku, Sonnet, and Opus". `claude-opus-5-5` is still
served: the deprecations page lists it as active, with retirement "Not
sooner than September 22, 2027", and `claude-opus-5-6` as active, not before
December 21, 2027. Since Claude Code 2.1.354, Opus 5.6 is the default Opus
on most plans, so a result on 5.5 no longer describes the sessions the skill
runs in. An Opus judge is reasonable: Husain and Shankar allow "the same
model as your application", and OpenAI advises starting with a strong judge.
Changing the model and the skill in one run would confound them, so the
first run on 5.6 should use skill 0.2.0 unchanged.

**Rerun when** the skill changes or the model does, the two occasions the
plugin-eval documentation names ("when you change the plugin or a new model
is released"). It does not name a Claude Code release; rerunning after one
that changes how skills are listed or loaded is this document's inference.
A nightly or weekly schedule, as Thoughtworks and Google recommend, suits a
catalog of skills and several authors, not one skill in one repository.

**Cases.** Nine is near OpenAI's 10–20 prompts and above Anthropic's three.
The gap is not the number but that the description was tuned on these same
cases, as `results.md` says. Anthropic's code review team keeps its tuning
set apart from a fixed test set, and `/eval-builder` holds back about a third
of its cases. Three or four new prompts, written before the skill is next
edited and not used to tune it, would supply that: one or two decisions
phrased differently, one question the existing code already answers, and one
more that a specification settles.

**Repeats.** Keep three. They show large effects, such as 0/12 against
12/12, but not rates: by an exact binomial bound, 3 of 3 is compatible with a
true rate as low as 37%, and 0 misfires in 9 with one as high as 28% (this
document's calculation). When a trigger case fails once, rerun that case
alone, for example `--case no-trigger-spec --runs 10 --ablation none`.

**Graders.** Three limits to state rather than fix:

- `researched`, `research-saved`, `dated-sources` and `linked-sources` see
  one behavior four times, so the mean Δ is weighted toward it. Read the
  table per grader, as `results.md` does.
- `right-sized`, `decides` and `asks-before-deciding` pass in every run of
  both arms. They guard against regressions and show no contribution. In
  Anthropic's words an eval at 100% "tracks regressions but provides no
  signal for improvement".
- The judge has not been compared with a person. The full practice, 100 to
  200 labeled examples for each failure mode (Husain and Shankar), is for a
  product. At this size the maintainer can read the 27 judged replies of one
  arm, mark each pass or fail before seeing the verdict, and record the
  agreement.

**The skill's wording.** Its firm phrases were added after Haiku answered
from memory (`results.md`). Anthropic says emphasis now "mostly makes Claude
over-apply the rule" (Claude Code best practices), and its prompting guide
says of Opus 4.5 and 4.6 that prompts "designed to reduce undertriggering"
might "now overtrigger". No source tests this on Opus 5.6, but its prompting
guide adds a second reason to look: with search tools it "can read more than
Claude Opus 5.5 does, and sometimes more than the task needs". So, after the
unchanged run, soften one group of phrases, rerun, and compare score and
cost. The exclusions for questions a specification answers should stay in
some form: Opus 5.5 misfired without them in one run of three.

**If Δ falls to zero** because Opus 5.6 researches a plainly asked decision
unprompted, current guidance is to remove the skill.

**Cost.** One full run of 0.2.0 on Opus 5.5 was estimated at 8.89 USD, of
which the Sonnet judge was 0.45. Opus 5.6 has the same list price, 4 and 20
USD per million input and output tokens. An Opus judge at twice Sonnet's
price would add roughly 0.45, and four more cases about 4, so about 13 USD
is a fair first guess and the ceiling of 30 can stay. How many tokens 5.6
uses on these cases is not known until it runs.

Sources: <https://code.claude.com/docs/en/plugin-evals>,
<https://code.claude.com/docs/en/best-practices>,
<https://code.claude.com/docs/en/changelog>,
<https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices>,
<https://platform.claude.com/docs/en/about-claude/model-deprecations>,
<https://platform.claude.com/docs/en/models/overview>,
<https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices>,
<https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/prompting-claude-opus-5-6>,
<https://developers.openai.com/api/docs/guides/evaluation-best-practices>,
<https://hamel.dev/blog/posts/evals-faq/>,
<https://www.anthropic.com/research/demystifying-evals-for-ai-agents>.

### New evidence on the decisions of 2026-11-09

The decisions stand as recorded. Three sources published or found since bear
on them:

- **Three reviews.** Reviews of different scopes and a cap of three rounds
  match what Anthropic's own team does. Its advice against stacking
  reviewers applies to the overlap between the first review's standards axis
  and the bundled `/code-review`. The team narrows later rounds to the new
  diff; pulsar lowers the effort level instead. What each review adds here
  is still unmeasured.
- **The review replay.** Its cost was the reason not to run it.
  `/eval-builder` now automates it for `/code-review` alone, but advises at
  least 20 past pull requests that introduced a bug, which this repository
  may not have.
- **`AGENTS.md` not ablated.** Two controlled studies now support citing
  rather than measuring. They also argue against its repository map where a
  row says only what a directory name shows.

### Controls that need no eval, and what their Evidence column could say

_Adopted except for the `AGENTS.md` and review rows; see the decisions
above._

| Controls in `docs/harness.md`                                                                                                                          | Eval needed?             | Proposed evidence                                                                                                                                                 |
| ------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Prettier and markdownlint, `shellcheck` and `shfmt`, `zizmor`, `misspell`, `golangci-lint`, `sqlc diff`, `make dockerfile-check`, Conventional Commits | No                       | What justified each (incident, review finding, maintainer's decision), plus its first recorded catch, answering Böckeler's question whether a silent sensor works |
| PostToolUse `format.sh`, Stop `stop-check.sh`                                                                                                          | No                       | Their tests in `internal/harness` (both hooks have them; the format hook's were added on 2026-12-04, in `89df9b6`) and the incidents already recorded             |
| `make check` / `make verify`, `main` ruleset, `make conformance`                                                                                       | No                       | The maintainer's decision, as the definition of done and its enforcement; for conformance, the suite's exported results                                           |
| `repocheck`                                                                                                                                            | No                       | Its own tests; #5 measures the strength of the tests it counts                                                                                                    |
| Sandbox, permission rules, `make setup` / `make tools`                                                                                                 | No                       | Vendor practice with its source (`docs/research/ai-development.md`) and the observed behavior already recorded under Deliberate weakenings                        |
| `right-sizing`                                                                                                                                         | Done                     | Unchanged                                                                                                                                                         |
| `AGENTS.md`                                                                                                                                            | Yes, as a whole (#3)     | Until then, each line traceable to the mistake, review finding or authority behind it, the vendors' "same mistake twice" rule                                     |
| The three review controls                                                                                                                              | Yes, by the replay above | Until then, "Pending ablation"; for the two third-party ones, also the trust decision Anthropic asks for: source, the frozen marketplace, and what they run       |
| The maintainer merges every pull request                                                                                                               | No                       | The maintainer's decision; #4's review time shows whether it is a real check rather than what Thoughtworks calls "human-in-the-loop theater"                      |

"Hypothesis" in the Evidence column then covered both controls whose function
is verified but whose value to the agent is unmeasured and controls with no
check at all. Splitting it into the kinds of evidence the sources use
(tested, catches, incident, vendor practice, maintainer's decision, eval)
would say which is which.

## Rechecked 2026-12-23

**Changed, old -> new:**

- Skill evals: seven sources -> ten, adding Google's "Five rules"
  (2026-11-04) and "Behind the scenes" (2026-08-04) and AWS's skill
  evaluators (2026-09-22).
- "No source found tells a user to re-evaluate a third-party skill" ->
  Google benchmarked community skills and advises deleting any without gain.
- Gloaguen et al.: only the headline -> also that instructions are followed,
  that repository overviews do not help, that the files suit non-standard
  practices, and the result for developers' own files
  (<https://arxiv.org/abs/2602.11988>).
- "The only controlled study found" -> two on correctness and one on
  efficiency (arXiv 2607.27250 and 2601.20404).
- Removing controls: not covered -> its own section, from Martin's original
  post (<https://claude.dev/blog/unhobbling-agent-harnesses/>).
- Stacked reviewers: "No source found reports" any ablation -> two papers on
  the number of reviews, the Claude Code team's advice against stacking, and
  its figures for limiting rounds. An ablation of a stack like pulsar's is
  still not found.
- "Precision is chosen over recall" -> often, with the Claude Code team as
  the counterexample
  (<https://claude.dev/blog/solving-code-review-at-anthropic/>).
- "The format hook has none" -> both hooks have tests, since `89df9b6`.
- Quotations whose pages changed: the best-practices table's column is now
  "Deterministic (you configure)", and the plugin security page's sentence on
  marketplace names was reworded.
- `claudecode/evals` commit: `0c6a49f` -> `c19afa7`, its last change.
- Links that now redirect: Anthropic's engineering posts, claude.com's blog,
  the OpenAI verification post and GitHub's blog.
- Thoughtworks' PluginEval: now identified as `wshobson/agents`, not
  `claude plugin eval`.
- Current model IDs and the `right-sizing` proposals: added.

**`claude plugin eval` since 2.1.318.** The changelog has five entries, none
of which changes how a case is scored for this suite: 2.1.319 corrected a
warning that suggested `max: 0` alone for a tool that must not be called
(the cases here already set `min: 0` too); 2.1.325 rejects an empty
`--output-dir`; 2.1.327 keeps the evaluator's deny rules over a plugin's
hook; 2.1.336 concerns plugins that managed settings require; 2.1.346 stops
using an `ANTHROPIC_API_KEY` the user declined
(<https://code.claude.com/docs/en/changelog>).

**Unchanged.** Apart from those listed next, the other quotations were found
again in the pages read today, and the figures checked in the review tables
match their sources. The decisions of 2026-11-09 and the proposals under
them are kept as written.

**Not checked or not settled.** Whether `claude -p --output-format json`
reports `num_turns` is still **UNVERIFIED**: the headless page names only
`total_cost_usd` and a cost breakdown. No eval was run. The gremlins README
quotations (from 2026-11-09, before #97) were not read again, and this
repository's own pull requests were not recounted. The absences marked
"(UNVERIFIED absence)" rest on searches, not proof.
